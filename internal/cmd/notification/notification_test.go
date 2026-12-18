package notification

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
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
	cmdtest.AssertFlagsExist(t, repoListCmd, "repo", "owner", "unread", "participating", "type", "since", "before", "ids", "page", "per-page")

	repoMarkReadCmd := cmdtest.FindSubcommand(t, root, "notification", "repo", "mark-read")
	cmdtest.AssertFlagsExist(t, repoMarkReadCmd, "repo", "owner", "ids")

	threadListCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "list")
	cmdtest.AssertFlagsExist(t, threadListCmd, "unread", "participating", "type", "since", "before", "ids", "page", "per-page")

	threadMarkAllCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "mark-all-read")
	cmdtest.AssertFlagsExist(t, threadMarkAllCmd, "ids")

	threadViewCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "view")
	cmdtest.AssertFlagsExist(t, threadViewCmd, "id")

	threadMarkReadCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "mark-read")
	cmdtest.AssertFlagsExist(t, threadMarkReadCmd, "id")

	countCmd := cmdtest.FindSubcommand(t, root, "notification", "count")
	cmdtest.AssertFlagsExist(t, countCmd, "unread")

	messageListCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "list")
	cmdtest.AssertFlagsExist(t, messageListCmd, "unread", "since", "before", "ids", "page", "per-page")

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
