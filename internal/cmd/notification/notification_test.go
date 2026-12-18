package notification

import (
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var notificationTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Manage notifications", "notification"),
	cmdtest.NewGroup("Manage repository notifications", "notification", "repo"),
	cmdtest.NewGroup("Manage notification threads", "notification", "thread"),
	cmdtest.NewGroup("Manage private messages", "notification", "message"),
}

func TestNotificationCommandFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)

	notificationNode := cmdtest.FindSubcommand(t, root, "notification")
	if len(notificationNode.Commands()) != 4 {
		t.Errorf("expected 4 notification subcommands, got %d", len(notificationNode.Commands()))
	}

	repoListCmd := cmdtest.FindSubcommand(t, root, "notification", "repo", "list")
	cmdtest.AssertFlagsExist(t, repoListCmd, "repo", "owner", "unread", "participating", "type", "since", "before", "ids", "page", "per-page", "fields")

	repoMarkReadCmd := cmdtest.FindSubcommand(t, root, "notification", "repo", "mark-read")
	cmdtest.AssertFlagsExist(t, repoMarkReadCmd, "repo", "owner", "ids")

	threadListCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "list")
	cmdtest.AssertFlagsExist(t, threadListCmd, "unread", "participating", "type", "since", "before", "ids", "page", "per-page", "fields")

	threadMarkAllCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "mark-all-read")
	cmdtest.AssertFlagsExist(t, threadMarkAllCmd, "ids")

	threadViewCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "view")
	cmdtest.AssertFlagsExist(t, threadViewCmd, "id")

	threadMarkReadCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "mark-read")
	cmdtest.AssertFlagsExist(t, threadMarkReadCmd, "id")

	countCmd := cmdtest.FindSubcommand(t, root, "notification", "count")
	cmdtest.AssertFlagsExist(t, countCmd, "unread")

	messageListCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "list")
	cmdtest.AssertFlagsExist(t, messageListCmd, "unread", "since", "before", "ids", "page", "per-page", "fields")

	messageCreateCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "create")
	cmdtest.AssertFlagsExist(t, messageCreateCmd, "username", "content")

	messageMarkAllCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "mark-all-read")
	cmdtest.AssertFlagsExist(t, messageMarkAllCmd, "ids")

	messageViewCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "view")
	cmdtest.AssertFlagsExist(t, messageViewCmd, "id")

	messageMarkReadCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "mark-read")
	cmdtest.AssertFlagsExist(t, messageMarkReadCmd, "id")
}

func TestNotificationExecutionContracts(t *testing.T) {
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "repo notifications list with unread badge [tc-008-1]",
			Args:    []string{"notification", "repo", "list", "--owner", "gitee", "--repo", "demo", "--unread", "--participating", "--type", "event", "--ids", "5", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/repos/gitee/demo/notifications", map[string]string{"unread": "true", "participating": "true", "type": "event", "ids": "5"}, http.StatusOK, `{"total_count":1,"list":[{"id":5,"unread":true,"subject":{"title":"PR review"},"repository":{"full_name":"gitee/demo"}}]}`),
			WantOut: []string{"Total: 1 notifications", "#5 PR review [UNREAD] - gitee/demo"},
		},
		{
			Name:    "repo notifications mark-read [tc-008-1]",
			Args:    []string{"notification", "repo", "mark-read", "--owner", "gitee", "--repo", "demo", "--ids", "5,6"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPut, "/api/v5/repos/gitee/demo/notifications", http.StatusNoContent, ""),
			WantOut: []string{"Notifications marked as read"},
		},
		{
			Name:    "thread list empty renders fallback [tc-008-3]",
			Args:    []string{"notification", "thread", "list"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/notifications/threads", http.StatusOK, `{"total_count":0,"list":[]}`),
			WantOut: []string{"No notifications found"},
		},
		{
			Name:    "thread mark-all-read [tc-008-1]",
			Args:    []string{"notification", "thread", "mark-all-read", "--ids", "5"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPut, "/api/v5/notifications/threads", http.StatusNoContent, ""),
			WantOut: []string{"All notifications marked as read"},
		},
		{
			Name:    "thread view [tc-008-1]",
			Args:    []string{"notification", "thread", "view", "5"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/notifications/threads/5", http.StatusOK, `{"id":5,"type":"referer","unread":false,"updated_at":"2026-01-01T00:00:00Z","html_url":"https://gitee.com/n/5","actor":{"name":"alice"},"repository":{"full_name":"gitee/demo"},"subject":{"title":"Issue #1","url":"https://gitee.com/api/v5/issues/1"}}`),
			WantOut: []string{"ID: 5", "Type: referer", "Unread: false", "Subject: Issue #1", "Repository: gitee/demo", "Actor: alice"},
		},
		{
			Name:    "thread mark-read single [tc-008-1]",
			Args:    []string{"notification", "thread", "mark-read", "5"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPatch, "/api/v5/notifications/threads/5", http.StatusNoContent, ""),
			WantOut: []string{"Notification 5 marked as read"},
		},
		{
			Name:    "notification count with unread query [tc-008-1]",
			Args:    []string{"notification", "count", "--unread"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/notifications/count", map[string]string{"unread": "true"}, http.StatusOK, `{"total_count":3,"notification_count":2,"message_count":1}`),
			WantOut: []string{"Total: 3", "Notifications: 2", "Messages: 1"},
		},
		{
			Name:    "message list [tc-008-1]",
			Args:    []string{"notification", "message", "list", "--unread", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/notifications/messages", http.StatusOK, `{"total_count":1,"list":[{"id":9,"unread":true,"content":"hi","sender":{"name":"alice"}}]}`),
			WantOut: []string{"Total: 1 messages", "#9 alice [UNREAD] - hi"},
		},
		{
			Name: "message create [tc-008-1]",
			Args: []string{"notification", "message", "create", "--username", "alice", "--content", "hello"},
			Handler: func(req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPost, "/api/v5/notifications/messages")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["username"] != "alice" || payload["content"] != "hello" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":10,"content":"hello"}`), nil
			},
			WantOut: []string{"Message sent: #10"},
		},
		{
			Name:    "message mark-all-read [tc-008-1]",
			Args:    []string{"notification", "message", "mark-all-read", "--ids", "9"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPut, "/api/v5/notifications/messages", http.StatusNoContent, ""),
			WantOut: []string{"All messages marked as read"},
		},
		{
			Name:    "message view [tc-008-1]",
			Args:    []string{"notification", "message", "view", "9"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/notifications/messages/9", http.StatusOK, `{"id":9,"unread":true,"content":"hi","sender":{"name":"alice"},"url":"https://gitee.com/api/v5/m/9","html_url":"https://gitee.com/m/9","updated_at":"2026-01-01"}`),
			WantOut: []string{"ID: 9", "Unread: true", "Content: hi", "Sender: alice", "URL: https://gitee.com/api/v5/m/9"},
		},
		{
			Name:    "message mark-read [tc-008-1]",
			Args:    []string{"notification", "message", "mark-read", "9"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPatch, "/api/v5/notifications/messages/9", http.StatusNoContent, ""),
			WantOut: []string{"Message 9 marked as read"},
		},
		{
			Name:        "API error propagates on count [tc-008-4]",
			Args:        []string{"notification", "count"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusInternalServerError, `{"message":"server error"}`),
			WantErrText: "failed to get notification count",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), notificationTestGroups, cases)
}

func TestNotificationOwnerRepoResolutionScopeAndProjection(t *testing.T) {
	t.Run("repo owner/repo format without -o hits target API", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/notifications" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, `{"total_count":1,"list":[{"id":5,"unread":true,"subject":{"title":"PR review"},"repository":{"full_name":"gitee/demo"}}]}`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "notification", "repo", "list", "--repo", "gitee/demo")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "#5 PR review [UNREAD] - gitee/demo") {
			t.Fatalf("stdout = %q", stdout)
		}
	})

	t.Run("legacy -o owner -r repo remains compatible", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPut || req.URL.Path != "/api/v5/repos/gitee/demo/notifications" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "notification", "repo", "mark-read", "-o", "gitee", "-r", "demo")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "Notifications marked as read") {
			t.Fatalf("stdout = %q", stdout)
		}
	})

	t.Run("dry-run plan summary formats --repo owner/repo cleanly", func(t *testing.T) {
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "notification", "repo", "mark-read", "--repo", "gitee/demo", "--dry-run")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "Mark notifications as read for gitee/demo") {
			t.Fatalf("dry-run stdout = %q", stdout)
		}
	})

	t.Run("missing repo context fails with unified error and zero HTTP calls", func(t *testing.T) {
		cmdtest.StubNoGitWorkTree(t)
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
		_, _, err := cmdtest.ExecuteCommand(root, "notification", "repo", "list")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "repo is required") {
			t.Fatalf("expected repo is required error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if called {
			t.Fatal("expected zero HTTP requests when repo context is missing")
		}
	})

	t.Run("org repo scope blocks out-of-scope owner with zero HTTP calls", func(t *testing.T) {
		for _, args := range [][]string{
			{"notification", "repo", "list", "-o", "alice", "-r", "demo"},
			{"notification", "repo", "list", "--repo", "alice/demo"},
		} {
			t.Run(strings.Join(args, " "), func(t *testing.T) {
				called := false
				cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
					called = true
					return nil, nil
				})
				t.Setenv("GT_REPO_SCOPE_MODE", "org")
				t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
				_, _, err := cmdtest.ExecuteCommand(root, args...)
				if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "outside the active scope") {
					t.Fatalf("expected repo scope error, got %v (%s)", err, cmdtest.RenderCLIError(err))
				}
				if called {
					t.Fatal("expected zero HTTP requests when blocked by repo scope")
				}
			})
		}
	})

	t.Run("fields projects repo and thread notification lists and rejects unknown fields", func(t *testing.T) {
		body := `{"total_count":1,"list":[{"id":5,"unread":true,"html_url":"https://gitee.com/n/5","subject":{"title":"PR review"},"repository":{"full_name":"gitee/demo"}}]}`
		for _, baseArgs := range [][]string{
			{"notification", "repo", "list", "--repo", "gitee/demo"},
			{"notification", "thread", "list"},
		} {
			for _, formatArgs := range [][]string{{"--json"}, {"--format", "toon"}} {
				cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
					return cmdtest.JSONResponse(http.StatusOK, body), nil
				})
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
				args := append(append([]string{}, baseArgs...), "--fields", "id,unread")
				args = append(args, formatArgs...)
				stdout, _, err := cmdtest.ExecuteCommand(root, args...)
				if err != nil {
					t.Fatalf("Execute(%v) error: %v (%s)", args, err, cmdtest.RenderCLIError(err))
				}
				if !strings.Contains(stdout, "total_count") || strings.Contains(stdout, "html_url") || strings.Contains(stdout, "PR review") {
					t.Fatalf("unexpected projected stdout for %v: %s", args, stdout)
				}
			}
		}

		// 验证未知字段报错
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, body), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
		_, _, err := cmdtest.ExecuteCommand(root, "notification", "repo", "list", "--repo", "gitee/demo", "--fields", "no_such_field", "--json")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "available fields:") {
			t.Fatalf("expected unknown fields error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}

		// 验证空字段段零网络拒绝
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})
		_, root2 := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
		_, _, err = cmdtest.ExecuteCommand(root2, "notification", "thread", "list", "--fields", "id, ")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "empty field name") {
			t.Fatalf("expected empty field name error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if called {
			t.Fatal("expected zero HTTP requests for invalid --fields syntax")
		}
	})

	t.Run("dry-run repo mark-read rejects owner/repo conflicts orphan owner and out-of-scope with zero HTTP calls", func(t *testing.T) {
		dryRunCases := []struct {
			name        string
			args        []string
			scopeMode   string
			scopeNS     string
			wantErrText string
		}{
			{
				name:        "conflict",
				args:        []string{"notification", "repo", "mark-read", "-o", "alice", "-r", "gitee/demo", "--dry-run"},
				wantErrText: "conflicts with --repo",
			},
			{
				name:        "orphan owner",
				args:        []string{"notification", "repo", "mark-read", "-o", "alice", "--dry-run"},
				wantErrText: "--repo is required when --owner is specified",
			},
			{
				name:        "org scope violation",
				args:        []string{"notification", "repo", "mark-read", "--repo", "alice/demo", "--dry-run"},
				scopeMode:   "org",
				scopeNS:     "gitee",
				wantErrText: "outside the active scope",
			},
		}
		for _, tc := range dryRunCases {
			t.Run(tc.name, func(t *testing.T) {
				called := false
				cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
					called = true
					return nil, nil
				})
				if tc.scopeMode != "" {
					t.Setenv("GT_REPO_SCOPE_MODE", tc.scopeMode)
					t.Setenv("GT_REPO_SCOPE_NAMESPACE", tc.scopeNS)
				}
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
				_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
				if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), tc.wantErrText) {
					t.Fatalf("expected error containing %q, got %v (%s)", tc.wantErrText, err, cmdtest.RenderCLIError(err))
				}
				if called {
					t.Fatal("expected zero HTTP requests on dry-run validation failure")
				}
			})
		}
	})

	t.Run("pagination rejects negative page and per-page over 100 with zero HTTP calls", func(t *testing.T) {
		for _, tc := range []struct {
			args        []string
			wantErrText string
		}{
			{args: []string{"notification", "repo", "list", "--repo", "gitee/demo", "--page", "-1"}, wantErrText: "--page must be non-negative"},
			{args: []string{"notification", "repo", "list", "--repo", "gitee/demo", "--per-page", "101"}, wantErrText: "--per-page must not exceed 100"},
			{args: []string{"notification", "thread", "list", "--page", "-1"}, wantErrText: "--page must be non-negative"},
			{args: []string{"notification", "thread", "list", "--per-page", "101"}, wantErrText: "--per-page must not exceed 100"},
			{args: []string{"notification", "message", "list", "--page", "-1"}, wantErrText: "--page must be non-negative"},
			{args: []string{"notification", "message", "list", "--per-page", "101"}, wantErrText: "--per-page must not exceed 100"},
		} {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
			_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
			if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), tc.wantErrText) {
				t.Fatalf("args %v: expected error %q, got %v (%s)", tc.args, tc.wantErrText, err, cmdtest.RenderCLIError(err))
			}
			if called {
				t.Fatalf("args %v: expected zero HTTP calls", tc.args)
			}
		}
	})

	t.Run("empty list JSON normalizes nil list to empty array", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, `{"total_count":0,"list":null}`), nil
		})
		for _, args := range [][]string{
			{"notification", "repo", "list", "--repo", "gitee/demo", "--json"},
			{"notification", "thread", "list", "--json"},
			{"notification", "message", "list", "--json"},
		} {
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationTestGroups...)
			stdout, _, err := cmdtest.ExecuteCommand(root, args...)
			if err != nil {
				t.Fatalf("Execute(%v) error: %v (%s)", args, err, cmdtest.RenderCLIError(err))
			}
			if strings.TrimSpace(stdout) != `{"total_count":0,"list":[]}` {
				t.Fatalf("args %v: stdout = %q, want {\"total_count\":0,\"list\":[]}", args, stdout)
			}
		}
	})
}
