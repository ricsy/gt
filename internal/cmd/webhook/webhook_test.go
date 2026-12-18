package webhook

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var webhookTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Manage webhooks", "webhook"),
}

func TestWebhookCmd(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), webhookTestGroups...)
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
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), webhookTestGroups...)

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
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), webhookTestGroups...)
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
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "list webhooks [tc-008-1]",
			Args:    []string{"webhook", "list", "--repo", "gitee/demo", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/hooks", map[string]string{"page": "1", "per_page": "10"}, http.StatusOK, `[{"id":7,"url":"https://example.com/hook","title":"CI Hook"}]`),
			WantOut: []string{"7 - https://example.com/hook (CI Hook)"},
		},
		{
			Name:    "view webhook [tc-008-1]",
			Args:    []string{"webhook", "view", "7", "--repo", "gitee/demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/hooks/7", http.StatusOK, `{"id":7,"url":"https://example.com/hook","title":"CI Hook"}`),
			WantOut: []string{"ID: 7", "URL: https://example.com/hook", "Title: CI Hook"},
		},
		{
			Name:        "view rejects non-numeric webhook ID [tc-008-2]",
			Args:        []string{"webhook", "view", "abc", "--repo", "gitee/demo"},
			WantErrText: "invalid syntax",
		},
		{
			Name: "create webhook [tc-008-1]",
			Args: []string{"webhook", "create", "--repo", "gitee/demo", "--url", "https://example.com/hook", "--title", "CI", "--encryption-type", "1", "--password", "secret", "--push-events", "--issues-events"},
			Handler: func(t *testing.T, req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPost, "/api/v5/repos/gitee/demo/hooks")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["url"] != "https://example.com/hook" || payload["title"] != "CI" || payload["push_events"] != true || payload["issues_events"] != true {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":8,"url":"https://example.com/hook","title":"CI"}`), nil
			},
			WantOut: []string{"Created webhook: 8 - https://example.com/hook"},
		},
		{
			Name: "update webhook [tc-008-1]",
			Args: []string{"webhook", "update", "8", "--repo", "gitee/demo", "--url", "https://example.com/v2", "--title", "CI2", "--tag-push-events", "--note-events", "--merge-requests-events"},
			Handler: func(t *testing.T, req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPatch, "/api/v5/repos/gitee/demo/hooks/8")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["url"] != "https://example.com/v2" || payload["merge_requests_events"] != true {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":8,"url":"https://example.com/v2","title":"CI2"}`), nil
			},
			WantOut: []string{"Updated webhook: 8 - https://example.com/v2"},
		},
		{
			Name:        "update rejects non-numeric webhook ID [tc-008-2]",
			Args:        []string{"webhook", "update", "bad", "--repo", "gitee/demo", "--url", "https://example.com/v2"},
			WantErrText: "invalid syntax",
		},
		{
			Name:    "delete webhook [tc-008-1]",
			Args:    []string{"webhook", "delete", "8", "--repo", "gitee/demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodDelete, "/api/v5/repos/gitee/demo/hooks/8", http.StatusNoContent, ""),
			WantOut: []string{"Deleted webhook: 8"},
		},
		{
			Name:    "test webhook [tc-008-1]",
			Args:    []string{"webhook", "test", "8", "--repo", "gitee/demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodPost, "/api/v5/repos/gitee/demo/hooks/8/tests", http.StatusNoContent, ""),
			WantOut: []string{"Test webhook: 8"},
		},
		{
			Name:        "delete rejects non-numeric webhook ID [tc-008-2]",
			Args:        []string{"webhook", "delete", "bad", "--repo", "gitee/demo"},
			WantErrText: "invalid syntax",
		},
		{
			Name:        "API error propagates on test [tc-008-4]",
			Args:        []string{"webhook", "test", "8", "--repo", "gitee/demo"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusBadGateway, `{"message":"bad gateway"}`),
			WantErrText: "502",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), webhookTestGroups, cases)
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
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), webhookTestGroups...)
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
