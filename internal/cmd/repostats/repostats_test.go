package repostats

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func repostatsGroup() cobraadapter.Group {
	return cobraadapter.Group{
		Path:    []string{"repostats"},
		Short:   "View repository statistics",
		RunHelp: true,
	}
}

func TestRepoStatsCommandAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsGroup())

	statsNode := cmdtest.FindSubcommand(t, root, "repostats")
	if statsNode.Use != "repostats" {
		t.Errorf("expected use 'repostats', got %s", statsNode.Use)
	}
	if len(statsNode.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(statsNode.Commands()))
	}

	trafficCmd := cmdtest.FindSubcommand(t, root, "repostats", "traffic")
	cmdtest.AssertFlagsExist(t, trafficCmd, "owner", "repo", "start-day", "end-day")

	languagesCmd := cmdtest.FindSubcommand(t, root, "repostats", "languages")
	cmdtest.AssertFlagsExist(t, languagesCmd, "owner", "repo")

	contributorsCmd := cmdtest.FindSubcommand(t, root, "repostats", "contributors")
	cmdtest.AssertFlagsExist(t, contributorsCmd, "owner", "repo")
}

func TestRepoStatsExecutionContracts(t *testing.T) {
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantOut     []string
		wantErrText string
	}{
		{
			name: "traffic data [tc-009-1]",
			args: []string{"repostats", "traffic", "--owner", "gitee", "--repo", "demo", "--start-day", "2026-01-01", "--end-day", "2026-01-07"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/traffic-data" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("read body: %v", err)
				}
				var payload map[string]any
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["start_day"] != "2026-01-01" || payload["end_day"] != "2026-01-07" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"summary":{"ip":10,"pull":5,"push":2,"download_zip":1},"counts":[{"bucket":"2026-01-01","ip":10,"pull":5,"push":2,"download_zip":1}]}`), nil
			},
			wantOut: []string{"Traffic Data for gitee/demo", "Total - Views: 10, Pulls: 5, Pushes: 2, Downloads: 1", "Daily breakdown:", "Bucket 2026-01-01: Views: 10, Pulls: 5, Pushes: 2, Downloads: 1"},
		},
		{
			name: "languages map [tc-009-1]",
			args: []string{"repostats", "languages", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/languages" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"languages":{"Go":1234}}`), nil
			},
			wantOut: []string{"Languages for gitee/demo", "Go: 1234 bytes"},
		},
		{
			name: "languages empty array fallback [tc-009-3]",
			args: []string{"repostats", "languages", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `{"languages":[]}`), nil
			},
			wantOut: []string{"Languages for gitee/demo"},
		},
		{
			name: "contributors list [tc-009-1]",
			args: []string{"repostats", "contributors", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/contributors" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"name":"alice","email":"alice@example.com","contributions":12}]`), nil
			},
			wantOut: []string{"Contributors for gitee/demo", "alice (alice@example.com): 12 contributions"},
		},
		{
			name: "contributors empty [tc-009-3]",
			args: []string{"repostats", "contributors", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No contributors found"},
		},
		{
			name: "repostats API error propagates [tc-009-4]",
			args: []string{"repostats", "traffic", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusInternalServerError, `{"message":"error"}`), nil
			},
			wantErrText: "failed to get traffic data",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, tc.handler)
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsGroup())
			stdout, _, err := cmdtest.ExecuteCommand(root, tc.args...)

			if tc.wantErrText != "" {
				if err == nil {
					t.Fatalf("Execute() error = nil, want %q", tc.wantErrText)
				}
				if rendered := cmdtest.RenderCLIError(err); !strings.Contains(rendered, tc.wantErrText) {
					t.Fatalf("Execute() error = %q, want substring %q", rendered, tc.wantErrText)
				}
				return
			}
			if err != nil {
				t.Fatalf("Execute() unexpected error: %v (%s)", err, cmdtest.RenderCLIError(err))
			}
			for _, sub := range tc.wantOut {
				if !strings.Contains(stdout, sub) {
					t.Fatalf("stdout = %q, want substring %q", stdout, sub)
				}
			}
		})
	}
}
