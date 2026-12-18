package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
	pkgapi "github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

type cancelOnRoundTrip struct {
	called *bool
	cancel context.CancelFunc
}

func (t cancelOnRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	*t.called = true
	t.cancel()
	<-req.Context().Done()
	return nil, req.Context().Err()
}

func TestAPICommandAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
	apiNode := cmdtest.FindSubcommand(t, root, "api")
	cmdtest.AssertFlagsExist(t, apiNode, "body", "raw")

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"api", "GET", "/user", "--dry-run"})
	if err := root.Execute(); err != nil {
		t.Fatalf("api --dry-run error = %v", err)
	}
	if !strings.Contains(buf.String(), "Send GET request to /user") {
		t.Fatalf("unexpected api dry-run output: %s", buf.String())
	}
}

func TestAPIResolveEffectsDistinguishesReadAndMutatingMethods(t *testing.T) {
	cases := []struct {
		method string
		want   surface.Effect
	}{
		{method: "GET", want: surface.EffectExternalRead},
		{method: "head", want: surface.EffectExternalRead},
		{method: "OPTIONS", want: surface.EffectExternalRead},
		{method: "POST", want: surface.EffectExecute},
		{method: "DELETE", want: surface.EffectExecute},
	}
	for _, tc := range cases {
		effects, err := resolveAPIRequestEffects(apiRequestInput{Method: tc.method, Path: "/user"}, surface.ExecutionContext{})
		if err != nil {
			t.Fatalf("resolveAPIRequestEffects(%s) error = %v", tc.method, err)
		}
		if len(effects) != 1 || effects[0] != tc.want {
			t.Fatalf("resolveAPIRequestEffects(%s) = %v, want [%s]", tc.method, effects, tc.want)
		}
	}
}

func TestAPIExecutePropagatesContextCancellation(t *testing.T) {
	t.Setenv("GITEE_TOKEN", "test-token")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	originalHTTPClientFactory := cmdruntime.NewCommandHTTPClient
	t.Cleanup(func() {
		cmdruntime.NewCommandHTTPClient = originalHTTPClientFactory
	})

	roundTripCalled := false
	cmdruntime.NewCommandHTTPClient = func() *http.Client {
		return &http.Client{
			Transport: cancelOnRoundTrip{
				called: &roundTripCalled,
				cancel: cancel,
			},
		}
	}

	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
	root.SetOut(new(bytes.Buffer))
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"api", "GET", "/user"})

	err := root.ExecuteContext(ctx)
	if !roundTripCalled {
		t.Fatal("expected HTTP RoundTrip to be invoked before cancellation")
	}
	if err == nil {
		t.Fatal("api ExecuteContext() error = nil, want context.Canceled")
	}
	if !errors.Is(err, context.Canceled) && !strings.Contains(cmdtest.RenderCLIError(err), context.Canceled.Error()) {
		t.Fatalf("api ExecuteContext() error = %q, want context canceled", cmdtest.RenderCLIError(err))
	}
}

func TestAPIExecutionContract(t *testing.T) {
	t.Run("api sends GET and POST with auth header body formatting and --raw [tc-003-16]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		var gotMethod, gotPath, gotAuth, gotContentType, gotReqBody string
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			gotMethod = req.Method
			gotPath = req.URL.Path
			gotAuth = req.Header.Get("Authorization")
			gotContentType = req.Header.Get("Content-Type")
			if req.Body != nil {
				raw, _ := io.ReadAll(req.Body)
				gotReqBody = string(raw)
			}
			return cmdtest.JSONResponse(http.StatusOK, `{"login":"alice","id":1}`), nil
		})

		_, rootGet := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		outPretty, _, err := cmdtest.ExecuteCommand(rootGet, "api", "get", "/user")
		if err != nil {
			t.Fatalf("api get /user error = %v", err)
		}
		if gotMethod != http.MethodGet || gotPath != "/api/v5/user" || gotAuth != "token test-token" {
			t.Fatalf("unexpected GET request: method=%s path=%s auth=%q", gotMethod, gotPath, gotAuth)
		}
		if !strings.Contains(outPretty, "\n  \"login\": \"alice\"") {
			t.Fatalf("expected pretty-printed JSON output, got: %s", outPretty)
		}

		_, rootRaw := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		outRaw, _, err := cmdtest.ExecuteCommand(rootRaw, "api", "GET", "/user", "--raw")
		if err != nil {
			t.Fatalf("api GET /user --raw error = %v", err)
		}
		if strings.TrimSpace(outRaw) != `{"login":"alice","id":1}` {
			t.Fatalf("raw output = %q, want compact JSON", outRaw)
		}

		_, rootPost := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		if _, _, err := cmdtest.ExecuteCommand(rootPost, "api", "post", "/repos/gitee/demo/issues", "--body", `{"title":"Bug"}`); err != nil {
			t.Fatalf("api POST error = %v", err)
		}
		if gotMethod != http.MethodPost || gotPath != "/api/v5/repos/gitee/demo/issues" || !strings.HasPrefix(gotContentType, "application/json") || gotReqBody != `{"title":"Bug"}` {
			t.Fatalf("unexpected POST request: method=%s path=%s ct=%q body=%q", gotMethod, gotPath, gotContentType, gotReqBody)
		}
	})

	t.Run("api surfaces 4xx status and body and fails when unauthenticated [tc-003-17]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusNotFound, `{"message":"Not Found"}`), nil
		})
		_, root404 := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		err := func() error {
			_, _, e := cmdtest.ExecuteCommand(root404, "api", "GET", "/repos/gitee/missing")
			return e
		}()
		rendered := cmdtest.RenderCLIError(err)
		if err == nil || !strings.Contains(rendered, "unexpected status code: 404") || !strings.Contains(rendered, "Not Found") {
			t.Fatalf("api 404 error = %q, want status 404 and body", rendered)
		}

		t.Setenv("GITEE_TOKEN", "")
		_ = auth.Logout(config.DefaultHost)
		_, rootNoAuth := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		if _, _, err := cmdtest.ExecuteCommand(rootNoAuth, "api", "GET", "/user"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "authentication required") {
			t.Fatalf("api unauthenticated error = %v, want authentication required", err)
		}
	})

	t.Run("api --dry-run rejects invalid method path and body before HTTP", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})

		cases := []struct {
			name string
			args []string
			want string
		}{
			{name: "bad_method", args: []string{"api", "TRACE", "/user", "--dry-run"}, want: "unsupported HTTP method"},
			{name: "no_leading_slash", args: []string{"api", "GET", "user", "--dry-run"}, want: "must start with '/'"},
			{name: "path_traversal", args: []string{"api", "GET", "/repos/../user", "--dry-run"}, want: "path traversal"},
			{name: "embedded_scheme", args: []string{"api", "GET", "/http://evil.example/x", "--dry-run"}, want: "URL scheme"},
			{name: "whitespace_in_path", args: []string{"api", "GET", "/user name", "--dry-run"}, want: "must not contain whitespace"},
			{name: "control_char_in_path", args: []string{"api", "GET", "/user\nfoo", "--dry-run"}, want: "must not contain whitespace or control characters"},
			{name: "invalid_json_body", args: []string{"api", "POST", "/user", "--body", "{bad-json", "--dry-run"}, want: "invalid JSON request body"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
				_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
				rendered := cmdtest.RenderCLIError(err)
				if err == nil || !strings.Contains(rendered, tc.want) {
					t.Fatalf("%v error = %q (raw: %v), want substring %q", tc.args, rendered, err, tc.want)
				}
			})
		}
		// 放行合法 Git range compare 路径（含 "..."）。
		_, rootCompare := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		if _, _, err := cmdtest.ExecuteCommand(rootCompare, "api", "GET", "/repos/gitee/demo/compare/main...dev", "--dry-run"); err != nil {
			t.Fatalf("valid compare path rejected: %v", err)
		}
		if called {
			t.Fatal("invalid or dry-run api requests must not perform HTTP calls")
		}
	})

	t.Run("api truncates and redacts non-2xx error body and enforces 10MB response cap", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		t.Setenv("GITEE_TOKEN", "super-secret-api-token-99")

		longErrBody := "secret=super-secret-api-token-99 " + strings.Repeat("x", 2048)
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusInternalServerError, longErrBody), nil
		})
		t.Setenv("GITEE_TOKEN", "super-secret-api-token-99")
		_, rootErr := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		_, _, err := cmdtest.ExecuteCommand(rootErr, "api", "GET", "/user")
		rendered := cmdtest.RenderCLIError(err)
		if err == nil || !strings.Contains(rendered, "unexpected status code: 500") || len(rendered) >= len(longErrBody) {
			t.Fatalf("expected truncated 500 error, got len=%d: %q", len(rendered), rendered)
		}
		if strings.Contains(rendered, "super-secret-api-token-99") {
			t.Fatalf("error body must redact token, got: %q", rendered)
		}

		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(strings.Repeat("a", int(pkgapi.MaxResponseBytes)+16))),
			}, nil
		})
		_, rootBig := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		_, _, err = cmdtest.ExecuteCommand(rootBig, "api", "GET", "/user")
		if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "exceeds") {
			t.Fatalf("expected size limit error, got: %q (raw: %v)", rendered, err)
		}
	})
}
