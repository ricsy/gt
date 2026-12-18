package webhook

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestWebhookCmd(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"webhook"}, Short: "Manage webhooks", RunHelp: true},
	)
	cmd := cmdtest.FindSubcommand(t, root, "webhook")
	if cmd.Use != "webhook" {
		t.Errorf("expected use 'webhook', got %s", cmd.Use)
	}
	if cmd.Short != "Manage webhooks" {
		t.Errorf("expected short 'Manage webhooks', got %q", cmd.Short)
	}
	if len(cmd.Commands()) != 6 {
		t.Errorf("expected 6 subcommands, got %d", len(cmd.Commands()))
	}
}

func TestWebhookSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"webhook"}, Short: "Manage webhooks", RunHelp: true},
	)

	listCmd := cmdtest.FindSubcommand(t, root, "webhook", "list")
	cmdtest.AssertFlagsExist(t, listCmd, "repo", "page", "per-page")

	viewCmd := cmdtest.FindSubcommand(t, root, "webhook", "view")
	cmdtest.AssertFlagsExist(t, viewCmd, "repo")

	mutationFlags := []string{
		"repo", "url", "title", "encryption-type", "password",
		"push-events", "tag-push-events", "issues-events", "note-events", "merge-requests-events",
	}
	createCmd := cmdtest.FindSubcommand(t, root, "webhook", "create")
	cmdtest.AssertFlagsExist(t, createCmd, mutationFlags...)

	updateCmd := cmdtest.FindSubcommand(t, root, "webhook", "update")
	cmdtest.AssertFlagsExist(t, updateCmd, mutationFlags...)

	deleteCmd := cmdtest.FindSubcommand(t, root, "webhook", "delete")
	cmdtest.AssertFlagsExist(t, deleteCmd, "repo")

	testCmd := cmdtest.FindSubcommand(t, root, "webhook", "test")
	cmdtest.AssertFlagsExist(t, testCmd, "repo")
}

func TestWebhookRequiresURLAtRuntime(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "create [tc-008-2]", args: []string{"webhook", "create"}},
		{name: "update [tc-008-2]", args: []string{"webhook", "update", "42"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
				cobraadapter.Group{Path: []string{"webhook"}, Short: "Manage webhooks", RunHelp: true},
			)
			root.SetOut(new(bytes.Buffer))
			root.SetErr(new(bytes.Buffer))
			root.SetArgs(tc.args)
			err := root.Execute()
			if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "url is required: use --url") {
				t.Fatalf("webhook %s without --url error = %q (raw: %v), want containing %q", tc.name, cmdtest.RenderCLIError(err), err, "url is required: use --url")
			}
		})
	}
}

func TestWebhookExecutionContracts(t *testing.T) {
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantCalled  bool
		wantOut     []string
		wantErrText string
	}{
		{
			name:       "list webhooks [tc-008-1]",
			args:       []string{"webhook", "list", "--repo", "gitee/demo", "--page", "1", "--per-page", "10"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/hooks" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if q := req.URL.Query(); q.Get("page") != "1" || q.Get("per_page") != "10" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":7,"url":"https://example.com/hook","title":"CI Hook"}]`), nil
			},
			wantOut: []string{"7 - https://example.com/hook (CI Hook)"},
		},
		{
			name:       "view webhook [tc-008-1]",
			args:       []string{"webhook", "view", "7", "--repo", "gitee/demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/hooks/7" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":7,"url":"https://example.com/hook","title":"CI Hook"}`), nil
			},
			wantOut: []string{"ID: 7", "URL: https://example.com/hook", "Title: CI Hook"},
		},
		{
			name:        "view rejects non-numeric webhook ID [tc-008-2]",
			args:        []string{"webhook", "view", "abc", "--repo", "gitee/demo"},
			wantCalled:  false,
			wantErrText: "invalid syntax",
		},
		{
			name:       "create webhook [tc-008-1]",
			args:       []string{"webhook", "create", "--repo", "gitee/demo", "--url", "https://example.com/hook", "--title", "CI", "--encryption-type", "1", "--password", "secret", "--push-events", "--issues-events"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/hooks" {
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
				if payload["url"] != "https://example.com/hook" || payload["title"] != "CI" || payload["push_events"] != true || payload["issues_events"] != true {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":8,"url":"https://example.com/hook","title":"CI"}`), nil
			},
			wantOut: []string{"Created webhook: 8 - https://example.com/hook"},
		},
		{
			name:       "update webhook [tc-008-1]",
			args:       []string{"webhook", "update", "8", "--repo", "gitee/demo", "--url", "https://example.com/v2", "--title", "CI2", "--tag-push-events", "--note-events", "--merge-requests-events"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/repos/gitee/demo/hooks/8" {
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
				if payload["url"] != "https://example.com/v2" || payload["merge_requests_events"] != true {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":8,"url":"https://example.com/v2","title":"CI2"}`), nil
			},
			wantOut: []string{"Updated webhook: 8 - https://example.com/v2"},
		},
		{
			name:        "update rejects non-numeric webhook ID [tc-008-2]",
			args:        []string{"webhook", "update", "bad", "--repo", "gitee/demo", "--url", "https://example.com/v2"},
			wantCalled:  false,
			wantErrText: "invalid syntax",
		},
		{
			name:       "delete webhook [tc-008-1]",
			args:       []string{"webhook", "delete", "8", "--repo", "gitee/demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/repos/gitee/demo/hooks/8" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Deleted webhook: 8"},
		},
		{
			name:       "test webhook [tc-008-1]",
			args:       []string{"webhook", "test", "8", "--repo", "gitee/demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/hooks/8/tests" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Test webhook: 8"},
		},
		{
			name:        "delete rejects non-numeric webhook ID [tc-008-2]",
			args:        []string{"webhook", "delete", "bad", "--repo", "gitee/demo"},
			wantCalled:  false,
			wantErrText: "invalid syntax",
		},
		{
			name:       "API error propagates on test [tc-008-4]",
			args:       []string{"webhook", "test", "8", "--repo", "gitee/demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusBadGateway, `{"message":"bad gateway"}`), nil
			},
			wantErrText: "502",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				if tc.handler == nil {
					t.Fatalf("unexpected HTTP call: %s %s", req.Method, req.URL.Path)
				}
				return tc.handler(req)
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
				cobraadapter.Group{Path: []string{"webhook"}, Short: "Manage webhooks", RunHelp: true},
			)
			stdout, _, err := cmdtest.ExecuteCommand(root, tc.args...)

			if called != tc.wantCalled {
				t.Fatalf("http called = %v, want %v", called, tc.wantCalled)
			}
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

func TestWebhookDryRunRejectsInvalidID(t *testing.T) {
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
		{name: "delete_non_numeric", args: []string{"webhook", "delete", "bad", "--repo", "gitee/demo", "--dry-run"}, want: "invalid syntax"},
		{name: "delete_non_positive", args: []string{"webhook", "delete", "0", "--repo", "gitee/demo", "--dry-run"}, want: "must be positive"},
		{name: "update_non_numeric", args: []string{"webhook", "update", "bad", "--repo", "gitee/demo", "--url", "https://example.com", "--dry-run"}, want: "invalid syntax"},
		{name: "test_non_numeric", args: []string{"webhook", "test", "bad", "--repo", "gitee/demo", "--dry-run"}, want: "invalid syntax"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
				cobraadapter.Group{Path: []string{"webhook"}, Short: "Manage webhooks", RunHelp: true},
			)
			_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
			rendered := cmdtest.RenderCLIError(err)
			if err == nil || !strings.Contains(rendered, tc.want) {
				t.Fatalf("%v error = %q (raw: %v), want substring %q", tc.args, rendered, err, tc.want)
			}
		})
	}
	if called {
		t.Fatal("webhook dry-run validation failures must not perform HTTP calls")
	}
}
