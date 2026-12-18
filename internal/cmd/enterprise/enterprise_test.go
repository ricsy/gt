package enterprise

import (
	"net/http"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var enterpriseTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Manage enterprises", "enterprise"),
	cmdtest.NewGroup("Manage enterprise members", "enterprise", "member"),
}

func TestEnterpriseSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), enterpriseTestGroups...)

	entNode := cmdtest.FindSubcommand(t, root, "enterprise")
	if entNode.Name() != "enterprise" {
		t.Errorf("expected name 'enterprise', got %s", entNode.Name())
	}
	if len(entNode.Commands()) != 5 {
		t.Errorf("expected 5 subcommands, got %d", len(entNode.Commands()))
	}

	memberNode := cmdtest.FindSubcommand(t, root, "enterprise", "member")
	if memberNode.Name() != "member" {
		t.Errorf("expected name 'member', got %s", memberNode.Name())
	}
	if len(memberNode.Commands()) != 6 {
		t.Errorf("expected 6 subcommands, got %d", len(memberNode.Commands()))
	}

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "list"), "admin", "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "member", "list"), "role", "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "member", "search"), "query-type", "query-value")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "member", "add"), "email", "username", "role", "name")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "member", "update"), "active", "role", "name")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "repo"), "search", "type", "direct", "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "pr"),
		"state", "repo", "issue-number", "head", "base", "since",
		"labels", "sort", "direction", "program-id", "milestone-number", "page", "per-page",
	)
}

func TestEnterpriseExecutionContracts(t *testing.T) {
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "enterprise list with admin flag [tc-009-1]",
			Args:    []string{"enterprise", "list", "--admin", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/user/enterprises", map[string]string{"admin": "true", "page": "1", "per_page": "10"}, http.StatusOK, `[{"path":"gitee","name":"Gitee Enterprise"}]`),
			WantOut: []string{"gitee\tGitee Enterprise"},
		},
		{
			Name:    "enterprise view [tc-009-1]",
			Args:    []string{"enterprise", "view", "gitee"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/enterprises/gitee", http.StatusOK, `{"path":"gitee","name":"Gitee Enterprise"}`),
			WantOut: []string{"gitee\tGitee Enterprise"},
		},
		{
			Name:    "enterprise repo list [tc-009-1]",
			Args:    []string{"enterprise", "repo", "gitee", "--search", "demo", "--type", "public", "--direct", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/enterprises/gitee/repos", map[string]string{"search": "demo", "type": "public", "direct": "true"}, http.StatusOK, `[{"full_name":"gitee/demo","description":"Demo repo"}]`),
			WantOut: []string{"gitee/demo\tDemo repo"},
		},
		{
			Name:    "enterprise pr list [tc-009-1]",
			Args:    []string{"enterprise", "pr", "gitee", "--state", "open", "--repo", "demo", "--head", "dev", "--base", "master", "--labels", "bug", "--program-id", "1", "--milestone-number", "2", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/enterprise/gitee/pull_requests", map[string]string{"state": "open", "repo": "demo", "program_id": "1", "milestone_number": "2"}, http.StatusOK, `[{"number":42,"state":"open","title":"Fix bug"}]`),
			WantOut: []string{"#42\topen\tFix bug"},
		},
		{
			Name:    "enterprise member list [tc-009-1]",
			Args:    []string{"enterprise", "member", "list", "gitee", "--role", "admin", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/enterprises/gitee/members", map[string]string{"role": "admin"}, http.StatusOK, `[{"user":{"login":"alice","name":"Alice"},"role":"admin","active":true}]`),
			WantOut: []string{"alice\tAlice\tadmin\tactive=true"},
		},
		{
			Name:    "enterprise member search [tc-009-1]",
			Args:    []string{"enterprise", "member", "search", "gitee", "--query-type", "username", "--query-value", "alice"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/enterprises/gitee/members/search", map[string]string{"query_type": "username", "query_value": "alice"}, http.StatusOK, `{"user":{"login":"alice","name":"Alice"},"role":"admin","active":true}`),
			WantOut: []string{"alice\tAlice\tadmin\tactive=true"},
		},
		{
			Name:    "enterprise member view [tc-009-1]",
			Args:    []string{"enterprise", "member", "view", "gitee", "alice"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/enterprises/gitee/members/alice", http.StatusOK, `{"user":{"login":"alice","name":"Alice"},"role":"member","active":true}`),
			WantOut: []string{"alice\tAlice\tmember\tactive=true"},
		},
		{
			Name: "enterprise member add [tc-009-1]",
			Args: []string{"enterprise", "member", "add", "gitee", "--username", "alice", "--email", "alice@example.com", "--role", "member", "--name", "Alice"},
			Handler: func(req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPost, "/api/v5/enterprises/gitee/members")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["username"] != "alice" || payload["email"] != "alice@example.com" || payload["role"] != "member" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			WantOut: []string{"Enterprise member invitation submitted"},
		},
		{
			Name:    "enterprise member update [tc-009-1]",
			Args:    []string{"enterprise", "member", "update", "gitee", "alice", "--role", "admin", "--name", "AliceUpdated", "--active"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPut, "/api/v5/enterprises/gitee/members/alice", http.StatusOK, `{"user":{"login":"alice","name":"AliceUpdated"},"role":"admin","active":true}`),
			WantOut: []string{"alice\tAliceUpdated\tadmin\tactive=true"},
		},
		{
			Name:    "enterprise member remove [tc-009-1]",
			Args:    []string{"enterprise", "member", "remove", "gitee", "alice"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodDelete, "/api/v5/enterprises/gitee/members/alice", http.StatusNoContent, ""),
			WantOut: []string{"Removed enterprise member: alice"},
		},
		{
			Name:        "enterprise API error propagates [tc-009-4]",
			Args:        []string{"enterprise", "view", "missing"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusNotFound, `{"message":"not found"}`),
			WantErrText: "404",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), enterpriseTestGroups, cases)
}
