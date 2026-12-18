package enterprise

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func enterpriseGroups() []cobraadapter.Group {
	return []cobraadapter.Group{
		{Path: []string{"enterprise"}, Short: "Manage enterprises", RunHelp: true},
		{Path: []string{"enterprise", "member"}, Short: "Manage enterprise members", RunHelp: true},
	}
}

func TestEnterpriseSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), enterpriseGroups()...)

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
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantOut     []string
		wantErrText string
	}{
		{
			name: "enterprise list with admin flag [tc-009-1]",
			args: []string{"enterprise", "list", "--admin", "--page", "1", "--per-page", "10"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/enterprises" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if q := req.URL.Query(); q.Get("admin") != "true" || q.Get("page") != "1" || q.Get("per_page") != "10" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"path":"gitee","name":"Gitee Enterprise"}]`), nil
			},
			wantOut: []string{"gitee\tGitee Enterprise"},
		},
		{
			name: "enterprise view [tc-009-1]",
			args: []string{"enterprise", "view", "gitee"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/enterprises/gitee" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"path":"gitee","name":"Gitee Enterprise"}`), nil
			},
			wantOut: []string{"gitee\tGitee Enterprise"},
		},
		{
			name: "enterprise repo list [tc-009-1]",
			args: []string{"enterprise", "repo", "gitee", "--search", "demo", "--type", "public", "--direct", "--page", "1", "--per-page", "10"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/enterprises/gitee/repos" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				q := req.URL.Query()
				if q.Get("search") != "demo" || q.Get("type") != "public" || q.Get("direct") != "true" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"full_name":"gitee/demo","description":"Demo repo"}]`), nil
			},
			wantOut: []string{"gitee/demo\tDemo repo"},
		},
		{
			name: "enterprise pr list [tc-009-1]",
			args: []string{"enterprise", "pr", "gitee", "--state", "open", "--repo", "demo", "--head", "dev", "--base", "master", "--labels", "bug", "--program-id", "1", "--milestone-number", "2", "--page", "1", "--per-page", "10"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/enterprise/gitee/pull_requests" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				q := req.URL.Query()
				if q.Get("state") != "open" || q.Get("repo") != "demo" || q.Get("program_id") != "1" || q.Get("milestone_number") != "2" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"number":42,"state":"open","title":"Fix bug"}]`), nil
			},
			wantOut: []string{"#42\topen\tFix bug"},
		},
		{
			name: "enterprise member list [tc-009-1]",
			args: []string{"enterprise", "member", "list", "gitee", "--role", "admin", "--page", "1", "--per-page", "10"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/enterprises/gitee/members" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if q := req.URL.Query(); q.Get("role") != "admin" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"user":{"login":"alice","name":"Alice"},"role":"admin","active":true}]`), nil
			},
			wantOut: []string{"alice\tAlice\tadmin\tactive=true"},
		},
		{
			name: "enterprise member search [tc-009-1]",
			args: []string{"enterprise", "member", "search", "gitee", "--query-type", "username", "--query-value", "alice"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/enterprises/gitee/members/search" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if q := req.URL.Query(); q.Get("query_type") != "username" || q.Get("query_value") != "alice" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"user":{"login":"alice","name":"Alice"},"role":"admin","active":true}`), nil
			},
			wantOut: []string{"alice\tAlice\tadmin\tactive=true"},
		},
		{
			name: "enterprise member view [tc-009-1]",
			args: []string{"enterprise", "member", "view", "gitee", "alice"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/enterprises/gitee/members/alice" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"user":{"login":"alice","name":"Alice"},"role":"member","active":true}`), nil
			},
			wantOut: []string{"alice\tAlice\tmember\tactive=true"},
		},
		{
			name: "enterprise member add [tc-009-1]",
			args: []string{"enterprise", "member", "add", "gitee", "--username", "alice", "--email", "alice@example.com", "--role", "member", "--name", "Alice"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/enterprises/gitee/members" {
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
				if payload["username"] != "alice" || payload["email"] != "alice@example.com" || payload["role"] != "member" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Enterprise member invitation submitted"},
		},
		{
			name: "enterprise member update [tc-009-1]",
			args: []string{"enterprise", "member", "update", "gitee", "alice", "--role", "admin", "--name", "AliceUpdated", "--active"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/enterprises/gitee/members/alice" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"user":{"login":"alice","name":"AliceUpdated"},"role":"admin","active":true}`), nil
			},
			wantOut: []string{"alice\tAliceUpdated\tadmin\tactive=true"},
		},
		{
			name: "enterprise member remove [tc-009-1]",
			args: []string{"enterprise", "member", "remove", "gitee", "alice"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/enterprises/gitee/members/alice" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Removed enterprise member: alice"},
		},
		{
			name: "enterprise API error propagates [tc-009-4]",
			args: []string{"enterprise", "view", "missing"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusNotFound, `{"message":"not found"}`), nil
			},
			wantErrText: "404",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, tc.handler)
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), enterpriseGroups()...)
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
