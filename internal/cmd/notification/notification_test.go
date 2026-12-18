package notification

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
)

func notificationGroups() []cobraadapter.Group {
	return []cobraadapter.Group{
		{Path: []string{"notification"}, Short: "Manage notifications", RunHelp: true},
		{Path: []string{"notification", "repo"}, Short: "Manage repository notifications", RunHelp: true},
		{Path: []string{"notification", "thread"}, Short: "Manage notification threads", RunHelp: true},
		{Path: []string{"notification", "message"}, Short: "Manage private messages", RunHelp: true},
	}
}

func TestNotificationCommandFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)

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
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantOut     []string
		wantErrText string
	}{
		{
			name: "repo notifications list with unread badge [tc-008-1]",
			args: []string{"notification", "repo", "list", "--owner", "gitee", "--repo", "demo", "--unread", "--participating", "--type", "event", "--ids", "5", "--page", "1", "--per-page", "10"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/notifications" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				q := req.URL.Query()
				if q.Get("unread") != "true" || q.Get("participating") != "true" || q.Get("type") != "event" || q.Get("ids") != "5" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"total_count":1,"list":[{"id":5,"unread":true,"subject":{"title":"PR review"},"repository":{"full_name":"gitee/demo"}}]}`), nil
			},
			wantOut: []string{"Total: 1 notifications", "#5 PR review [UNREAD] - gitee/demo"},
		},
		{
			name: "repo notifications mark-read [tc-008-1]",
			args: []string{"notification", "repo", "mark-read", "--owner", "gitee", "--repo", "demo", "--ids", "5,6"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/repos/gitee/demo/notifications" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Notifications marked as read"},
		},
		{
			name: "thread list empty renders fallback [tc-008-3]",
			args: []string{"notification", "thread", "list"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/notifications/threads" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"total_count":0,"list":[]}`), nil
			},
			wantOut: []string{"No notifications found"},
		},
		{
			name: "thread mark-all-read [tc-008-1]",
			args: []string{"notification", "thread", "mark-all-read", "--ids", "5"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/notifications/threads" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"All notifications marked as read"},
		},
		{
			name: "thread view [tc-008-1]",
			args: []string{"notification", "thread", "view", "5"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/notifications/threads/5" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":5,"type":"referer","unread":false,"updated_at":"2026-01-01T00:00:00Z","html_url":"https://gitee.com/n/5","actor":{"name":"alice"},"repository":{"full_name":"gitee/demo"},"subject":{"title":"Issue #1","url":"https://gitee.com/api/v5/issues/1"}}`), nil
			},
			wantOut: []string{"ID: 5", "Type: referer", "Unread: false", "Subject: Issue #1", "Repository: gitee/demo", "Actor: alice"},
		},
		{
			name: "thread mark-read single [tc-008-1]",
			args: []string{"notification", "thread", "mark-read", "5"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/notifications/threads/5" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Notification 5 marked as read"},
		},
		{
			name: "notification count with unread query [tc-008-1]",
			args: []string{"notification", "count", "--unread"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/notifications/count" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if req.URL.Query().Get("unread") != "true" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"total_count":3,"notification_count":2,"message_count":1}`), nil
			},
			wantOut: []string{"Total: 3", "Notifications: 2", "Messages: 1"},
		},
		{
			name: "message list [tc-008-1]",
			args: []string{"notification", "message", "list", "--unread", "--page", "1", "--per-page", "10"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/notifications/messages" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"total_count":1,"list":[{"id":9,"unread":true,"content":"hi","sender":{"name":"alice"}}]}`), nil
			},
			wantOut: []string{"Total: 1 messages", "#9 alice [UNREAD] - hi"},
		},
		{
			name: "message create [tc-008-1]",
			args: []string{"notification", "message", "create", "--username", "alice", "--content", "hello"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/notifications/messages" {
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
				if payload["username"] != "alice" || payload["content"] != "hello" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":10,"content":"hello"}`), nil
			},
			wantOut: []string{"Message sent: #10"},
		},
		{
			name: "message mark-all-read [tc-008-1]",
			args: []string{"notification", "message", "mark-all-read", "--ids", "9"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/notifications/messages" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"All messages marked as read"},
		},
		{
			name: "message view [tc-008-1]",
			args: []string{"notification", "message", "view", "9"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/notifications/messages/9" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":9,"unread":true,"content":"hi","sender":{"name":"alice"},"url":"https://gitee.com/api/v5/m/9","html_url":"https://gitee.com/m/9","updated_at":"2026-01-01"}`), nil
			},
			wantOut: []string{"ID: 9", "Unread: true", "Content: hi", "Sender: alice", "URL: https://gitee.com/api/v5/m/9"},
		},
		{
			name: "message mark-read [tc-008-1]",
			args: []string{"notification", "message", "mark-read", "9"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/notifications/messages/9" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Message 9 marked as read"},
		},
		{
			name: "API error propagates on count [tc-008-4]",
			args: []string{"notification", "count"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusInternalServerError, `{"message":"server error"}`), nil
			},
			wantErrText: "failed to get notification count",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, tc.handler)
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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

func stubNoGitWorkTree(t *testing.T) {
	t.Helper()
	orig := cmdruntime.GitIsInsideWorkTree
	cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) { return false, nil }
	t.Cleanup(func() {
		cmdruntime.GitIsInsideWorkTree = orig
	})
}

func TestNotificationOwnerRepoResolutionScopeAndProjection(t *testing.T) {
	t.Run("repo owner/repo format without -o hits target API", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/notifications" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, `{"total_count":1,"list":[{"id":5,"unread":true,"subject":{"title":"PR review"},"repository":{"full_name":"gitee/demo"}}]}`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "notification", "repo", "mark-read", "-o", "gitee", "-r", "demo")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "Notifications marked as read") {
			t.Fatalf("stdout = %q", stdout)
		}
	})

	t.Run("dry-run plan summary formats --repo owner/repo cleanly", func(t *testing.T) {
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "notification", "repo", "mark-read", "--repo", "gitee/demo", "--dry-run")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "Mark notifications as read for gitee/demo") {
			t.Fatalf("dry-run stdout = %q", stdout)
		}
	})

	t.Run("missing repo context fails with unified error and zero HTTP calls", func(t *testing.T) {
		stubNoGitWorkTree(t)
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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
		_, root2 := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), notificationGroups()...)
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
