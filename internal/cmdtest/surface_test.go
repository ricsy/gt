package cmdtest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	surface "github.com/ricsy/command-surface-go"
	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdruntime"
)

func TestRunExecutionContractsPassesSubtestT(t *testing.T) {
	decl := surface.DefineCommand(surface.Command[struct{}, string]{
		CapabilityMetadata: surface.CapabilityMetadata{
			ID:          "probe.ping",
			Summary:     "Send a probe HTTP request",
			Description: "Send a probe HTTP request",
		},
		Effects:  []surface.Effect{surface.EffectExternalRead},
		CLIPath:  []string{"probe", "ping"},
		Exposure: surface.Exposure{Library: true, CLI: true},
		CLI: &surface.CLIContract[struct{}, string]{
			Decode: func(surface.CLIValues) (struct{}, error) { return struct{}{}, nil },
			RenderText: func(out string, ctx surface.CLITextContext) error {
				_, err := fmt.Fprintln(ctx.Writer, out)
				return err
			},
		},
		Handler: func(_ struct{}, execCtx surface.ExecutionContext) (string, error) {
			req, err := http.NewRequestWithContext(execCtx.ContextOrBackground(), http.MethodGet, "https://gitee.com/api/v5/probe?k=v", nil)
			if err != nil {
				return "", err
			}
			resp, err := cmdruntime.NewCommandHTTPClient().Do(req)
			if err != nil {
				return "", err
			}
			defer func() { _ = resp.Body.Close() }()
			return fmt.Sprintf("status=%d", resp.StatusCode), nil
		},
	})

	parentT := t
	var receivedT *testing.T
	var receivedName string

	cases := []ExecutionContractCase{
		{
			Name: "subtest_context_isolation",
			Args: []string{"probe", "ping"},
			Handler: func(subT *testing.T, req *http.Request) (*http.Response, error) {
				receivedT = subT
				receivedName = subT.Name()
				AssertRequest(subT, req, http.MethodGet, "/api/v5/probe")
				AssertQuery(subT, req, map[string]string{"k": "v"})
				return JSONResponse(http.StatusOK, `{"ok":true}`), nil
			},
			WantOut: []string{"status=200"},
		},
		{
			Name:    "static_json_handler",
			Args:    []string{"probe", "ping"},
			Handler: StaticJSONHandler(http.MethodGet, "/api/v5/probe", http.StatusOK, `{}`),
			WantOut: []string{"status=200"},
		},
		{
			Name:    "query_json_handler",
			Args:    []string{"probe", "ping"},
			Handler: QueryJSONHandler(http.MethodGet, "/api/v5/probe", map[string]string{"k": "v"}, http.StatusOK, `{}`),
			WantOut: []string{"status=200"},
		},
		{
			Name:    "status_json_handler",
			Args:    []string{"probe", "ping"},
			Handler: StatusJSONHandler(http.StatusAccepted, `{}`),
			WantOut: []string{"status=202"},
		},
	}

	RunExecutionContracts(t, []surface.Declaration{decl}, []cobraadapter.Group{NewGroup("Probe", "probe")}, cases)

	if receivedT == nil {
		t.Fatal("expected contract handler to receive non-nil *testing.T")
	}
	if receivedT == parentT {
		t.Fatal("expected contract handler to receive subtest *testing.T, not parent *testing.T")
	}
	if !strings.HasSuffix(receivedName, "/subtest_context_isolation") {
		t.Fatalf("subtest name = %q, want suffix %q", receivedName, "/subtest_context_isolation")
	}
}

func TestContractHandlerFuncBind(t *testing.T) {
	t.Run("binds_subtest_t", func(t *testing.T) {
		var gotT *testing.T
		handler := ContractHandlerFunc(func(subT *testing.T, req *http.Request) (*http.Response, error) {
			gotT = subT
			AssertRequest(subT, req, http.MethodGet, "/api/v5/ping")
			return JSONResponse(http.StatusOK, `{}`), nil
		})
		StubCommandHTTPClient(t, handler.Bind(t))
		resp, err := cmdruntime.NewCommandHTTPClient().Get("https://gitee.com/api/v5/ping")
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		_ = resp.Body.Close()
		if gotT != t {
			t.Fatalf("Bind passed *testing.T = %p, want subtest %p", gotT, t)
		}
	})
}
