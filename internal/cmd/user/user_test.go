package user

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func userGroups() []cobraadapter.Group {
	return []cobraadapter.Group{
		{Path: []string{"user"}, Short: "Manage users", RunHelp: true},
		{Path: []string{"user", "key"}, Short: "Manage SSH keys", RunHelp: true},
		{Path: []string{"user", "namespace"}, Short: "Manage namespaces", RunHelp: true},
	}
}

func TestUserSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), userGroups()...)

	userNode := cmdtest.FindSubcommand(t, root, "user")
	if userNode.Name() != "user" {
		t.Errorf("expected name 'user', got %s", userNode.Name())
	}
	if len(userNode.Commands()) != 9 {
		t.Errorf("expected 9 subcommands, got %d", len(userNode.Commands()))
	}

	keyNode := cmdtest.FindSubcommand(t, root, "user", "key")
	if keyNode.Name() != "key" {
		t.Errorf("expected name 'key', got %s", keyNode.Name())
	}
	if len(keyNode.Commands()) != 4 {
		t.Errorf("expected 4 subcommands, got %d", len(keyNode.Commands()))
	}

	nsNode := cmdtest.FindSubcommand(t, root, "user", "namespace")
	if len(nsNode.Commands()) != 2 {
		t.Errorf("expected 2 namespace subcommands, got %d", len(nsNode.Commands()))
	}

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "update"), "name", "blog", "weibo", "bio")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "followers"), "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "following"), "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "key", "list"), "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "key", "create"), "title", "key")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "namespace", "list"), "mode", "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "namespace", "view"), "path")
}

func TestUserExecutionContracts(t *testing.T) {
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantCalled  bool
		wantOut     []string
		wantErrText string
	}{
		{
			name:       "user me [tc-009-1]",
			args:       []string{"user", "me"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"login":"alice","name":"Alice","email":"alice@example.com","html_url":"https://gitee.com/alice"}`), nil
			},
			wantOut: []string{"alice (Alice)", "Email: alice@example.com", "URL: https://gitee.com/alice"},
		},
		{
			name:       "user view [tc-009-1]",
			args:       []string{"user", "view", "alice"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/users/alice" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"login":"alice","name":"Alice"}`), nil
			},
			wantOut: []string{"alice (Alice)"},
		},
		{
			name:       "user update [tc-009-1]",
			args:       []string{"user", "update", "--name", "Alice2", "--blog", "https://a.dev", "--weibo", "wb", "--bio", "dev"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/user" {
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
				if payload["name"] != "Alice2" || payload["blog"] != "https://a.dev" || payload["weibo"] != "wb" || payload["bio"] != "dev" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"login":"alice","name":"Alice2"}`), nil
			},
			wantOut: []string{"alice (Alice2)"},
		},
		{
			name:       "user followers self [tc-009-1]",
			args:       []string{"user", "followers", "--page", "1", "--per-page", "10"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/followers" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"login":"bob","name":"Bob"}]`), nil
			},
			wantOut: []string{"bob\tBob"},
		},
		{
			name:       "user followers by username [tc-009-1]",
			args:       []string{"user", "followers", "alice"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/users/alice/followers" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"login":"bob","name":"Bob"}]`), nil
			},
			wantOut: []string{"bob\tBob"},
		},
		{
			name:       "user following self [tc-009-1]",
			args:       []string{"user", "following"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/following" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"login":"bob","name":"Bob"}]`), nil
			},
			wantOut: []string{"bob\tBob"},
		},
		{
			name:       "user following by username [tc-009-1]",
			args:       []string{"user", "following", "alice"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/users/alice/following" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"login":"bob","name":"Bob"}]`), nil
			},
			wantOut: []string{"bob\tBob"},
		},
		{
			name:       "user follow [tc-009-1]",
			args:       []string{"user", "follow", "bob"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/user/following/bob" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Followed bob"},
		},
		{
			name:       "user unfollow [tc-009-1]",
			args:       []string{"user", "unfollow", "bob"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/user/following/bob" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Unfollowed bob"},
		},
		{
			name:       "user key list self [tc-009-1]",
			args:       []string{"user", "key", "list"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/keys" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":1,"key":"ssh-ed25519 AAA","title":"laptop"}]`), nil
			},
			wantOut: []string{"1\tssh-ed25519 AAA"},
		},
		{
			name:       "user key list by username [tc-009-1]",
			args:       []string{"user", "key", "list", "alice"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/users/alice/keys" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":2,"key":"ssh-rsa BBB"}]`), nil
			},
			wantOut: []string{"2\tssh-rsa BBB"},
		},
		{
			name:       "user key view [tc-009-1]",
			args:       []string{"user", "key", "view", "1"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/keys/1" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":1,"title":"laptop","key":"ssh-ed25519 AAA"}`), nil
			},
			wantOut: []string{"1\tlaptop", "ssh-ed25519 AAA"},
		},
		{
			name:        "user key view rejects non-numeric ID [tc-009-2]",
			args:        []string{"user", "key", "view", "abc"},
			wantCalled:  false,
			wantErrText: "key id",
		},
		{
			name:       "user key create [tc-009-1]",
			args:       []string{"user", "key", "create", "--title", "laptop", "--key", "ssh-ed25519 AAA"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/user/keys" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":3,"title":"laptop"}`), nil
			},
			wantOut: []string{"Created SSH key: 3 laptop"},
		},
		{
			name:       "user key delete [tc-009-1]",
			args:       []string{"user", "key", "delete", "3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/user/keys/3" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Deleted SSH key: 3"},
		},
		{
			name:        "user key delete rejects non-numeric ID [tc-009-2]",
			args:        []string{"user", "key", "delete", "bad"},
			wantCalled:  false,
			wantErrText: "key id",
		},
		{
			name:       "user namespace list [tc-009-1]",
			args:       []string{"user", "namespace", "list", "--mode", "project", "--page", "1", "--per-page", "10"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/namespaces" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if q := req.URL.Query(); q.Get("mode") != "project" || q.Get("page") != "1" || q.Get("per_page") != "10" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"path":"gitee","name":"Gitee"}]`), nil
			},
			wantOut: []string{"gitee\tGitee"},
		},
		{
			name:       "user namespace view [tc-009-1]",
			args:       []string{"user", "namespace", "view", "--path", "gitee"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/namespace" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if req.URL.Query().Get("path") != "gitee" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"path":"gitee","name":"Gitee","html_url":"https://gitee.com/gitee"}`), nil
			},
			wantOut: []string{"gitee\tGitee", "URL: https://gitee.com/gitee"},
		},
		{
			name:       "user API error propagates [tc-009-4]",
			args:       []string{"user", "me"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusUnauthorized, `{"message":"unauthorized"}`), nil
			},
			wantErrText: "401",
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
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), userGroups()...)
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
