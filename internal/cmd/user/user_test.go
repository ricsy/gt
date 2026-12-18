package user

import (
	"net/http"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var userTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Manage users", "user"),
	cmdtest.NewGroup("Manage SSH keys", "user", "key"),
	cmdtest.NewGroup("Manage namespaces", "user", "namespace"),
}

func TestUserSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), userTestGroups...)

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
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "user me [tc-009-1]",
			Args:    []string{"user", "me"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/user", http.StatusOK, `{"login":"alice","name":"Alice","email":"alice@example.com","html_url":"https://gitee.com/alice"}`),
			WantOut: []string{"alice (Alice)", "Email: alice@example.com", "URL: https://gitee.com/alice"},
		},
		{
			Name:    "user view [tc-009-1]",
			Args:    []string{"user", "view", "alice"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/users/alice", http.StatusOK, `{"login":"alice","name":"Alice"}`),
			WantOut: []string{"alice (Alice)"},
		},
		{
			Name: "user update [tc-009-1]",
			Args: []string{"user", "update", "--name", "Alice2", "--blog", "https://a.dev", "--weibo", "wb", "--bio", "dev"},
			Handler: func(req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPatch, "/api/v5/user")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["name"] != "Alice2" || payload["blog"] != "https://a.dev" || payload["weibo"] != "wb" || payload["bio"] != "dev" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"login":"alice","name":"Alice2"}`), nil
			},
			WantOut: []string{"alice (Alice2)"},
		},
		{
			Name:    "user followers self [tc-009-1]",
			Args:    []string{"user", "followers", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/user/followers", http.StatusOK, `[{"login":"bob","name":"Bob"}]`),
			WantOut: []string{"bob\tBob"},
		},
		{
			Name:    "user followers by username [tc-009-1]",
			Args:    []string{"user", "followers", "alice"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/users/alice/followers", http.StatusOK, `[{"login":"bob","name":"Bob"}]`),
			WantOut: []string{"bob\tBob"},
		},
		{
			Name:    "user following self [tc-009-1]",
			Args:    []string{"user", "following"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/user/following", http.StatusOK, `[{"login":"bob","name":"Bob"}]`),
			WantOut: []string{"bob\tBob"},
		},
		{
			Name:    "user following by username [tc-009-1]",
			Args:    []string{"user", "following", "alice"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/users/alice/following", http.StatusOK, `[{"login":"bob","name":"Bob"}]`),
			WantOut: []string{"bob\tBob"},
		},
		{
			Name:    "user follow [tc-009-1]",
			Args:    []string{"user", "follow", "bob"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPut, "/api/v5/user/following/bob", http.StatusNoContent, ""),
			WantOut: []string{"Followed bob"},
		},
		{
			Name:    "user unfollow [tc-009-1]",
			Args:    []string{"user", "unfollow", "bob"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodDelete, "/api/v5/user/following/bob", http.StatusNoContent, ""),
			WantOut: []string{"Unfollowed bob"},
		},
		{
			Name:    "user key list self [tc-009-1]",
			Args:    []string{"user", "key", "list"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/user/keys", http.StatusOK, `[{"id":1,"key":"ssh-ed25519 AAA","title":"laptop"}]`),
			WantOut: []string{"1\tssh-ed25519 AAA"},
		},
		{
			Name:    "user key list by username [tc-009-1]",
			Args:    []string{"user", "key", "list", "alice"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/users/alice/keys", http.StatusOK, `[{"id":2,"key":"ssh-rsa BBB"}]`),
			WantOut: []string{"2\tssh-rsa BBB"},
		},
		{
			Name:    "user key view [tc-009-1]",
			Args:    []string{"user", "key", "view", "1"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/user/keys/1", http.StatusOK, `{"id":1,"title":"laptop","key":"ssh-ed25519 AAA"}`),
			WantOut: []string{"1\tlaptop", "ssh-ed25519 AAA"},
		},
		{
			Name:        "user key view rejects non-numeric ID [tc-009-2]",
			Args:        []string{"user", "key", "view", "abc"},
			WantErrText: "key id",
		},
		{
			Name:    "user key create [tc-009-1]",
			Args:    []string{"user", "key", "create", "--title", "laptop", "--key", "ssh-ed25519 AAA"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPost, "/api/v5/user/keys", http.StatusCreated, `{"id":3,"title":"laptop"}`),
			WantOut: []string{"Created SSH key: 3 laptop"},
		},
		{
			Name:    "user key delete [tc-009-1]",
			Args:    []string{"user", "key", "delete", "3"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodDelete, "/api/v5/user/keys/3", http.StatusNoContent, ""),
			WantOut: []string{"Deleted SSH key: 3"},
		},
		{
			Name:        "user key delete rejects non-numeric ID [tc-009-2]",
			Args:        []string{"user", "key", "delete", "bad"},
			WantErrText: "key id",
		},
		{
			Name:    "user namespace list [tc-009-1]",
			Args:    []string{"user", "namespace", "list", "--mode", "project", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/user/namespaces", map[string]string{"mode": "project", "page": "1", "per_page": "10"}, http.StatusOK, `[{"path":"gitee","name":"Gitee"}]`),
			WantOut: []string{"gitee\tGitee"},
		},
		{
			Name:    "user namespace view [tc-009-1]",
			Args:    []string{"user", "namespace", "view", "--path", "gitee"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/user/namespace", map[string]string{"path": "gitee"}, http.StatusOK, `{"path":"gitee","name":"Gitee","html_url":"https://gitee.com/gitee"}`),
			WantOut: []string{"gitee\tGitee", "URL: https://gitee.com/gitee"},
		},
		{
			Name:        "user API error propagates [tc-009-4]",
			Args:        []string{"user", "me"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusUnauthorized, `{"message":"unauthorized"}`),
			WantErrText: "401",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), userTestGroups, cases)
}
