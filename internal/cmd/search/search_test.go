package search

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var searchTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Search Gitee resources", "search"),
}

func TestSearchCmd(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), searchTestGroups...)
	cmd := cmdtest.FindSubcommand(t, root, "search")
	if cmd.Use != "search" {
		t.Errorf("expected use 'search', got %s", cmd.Use)
	}
	if len(cmd.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(cmd.Commands()))
	}
}

func TestSearchSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), searchTestGroups...)
	expected := map[string][]string{
		"repos":  {"q", "owner", "language", "sort", "order", "fork", "page", "per-page"},
		"issues": {"q", "owner", "repo", "language", "label", "state", "author", "assignee", "sort", "order", "page", "per-page"},
		"users":  {"q", "sort", "order", "page", "per-page"},
	}
	for name, flags := range expected {
		cmd := cmdtest.FindSubcommand(t, root, "search", name)
		if cmd.Name() != name {
			t.Errorf("expected name %q, got %s", name, cmd.Name())
		}
		cmdtest.AssertFlagsExist(t, cmd, flags...)
	}
}

func TestSearchRequiresQueryAtRuntime(t *testing.T) {
	for _, sub := range []string{"repos", "issues", "users"} {
		t.Run(sub+" [tc-009-2]", func(t *testing.T) {
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), searchTestGroups...)
			root.SetOut(new(bytes.Buffer))
			root.SetErr(new(bytes.Buffer))
			root.SetArgs([]string{"search", sub})
			err := root.Execute()
			if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "q is required: use --q") {
				t.Fatalf("search %s without --q error = %q (raw: %v), want containing %q", sub, cmdtest.RenderCLIError(err), err, "q is required: use --q")
			}
		})
	}
}

func TestSearchExecutionContracts(t *testing.T) {
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "search repos maps filters and renders matches [tc-009-1]",
			Args:    []string{"search", "repos", "--q", "gt", "--owner", "gitee", "--language", "go", "--fork", "--sort", "stars_count", "--order", "desc", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/search/repositories", map[string]string{"q": "gt", "owner": "gitee", "language": "go", "fork": "true", "sort": "stars_count"}, http.StatusOK, `[{"full_name":"gitee/demo","description":"CLI tool"}]`),
			WantOut: []string{"gitee/demo - CLI tool"},
		},
		{
			Name:    "search repos empty result [tc-009-3]",
			Args:    []string{"search", "repos", "--q", "nonexistent"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `[]`),
			WantOut: []string{"No repositories found"},
		},
		{
			Name:    "search issues maps filters [tc-009-1]",
			Args:    []string{"search", "issues", "--q", "crash", "--repo", "gitee/demo", "--language", "go", "--label", "bug", "--state", "open", "--author", "alice", "--assignee", "bob", "--sort", "created_at", "--order", "desc", "--page", "1", "--per-page", "5"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/search/issues", map[string]string{"q": "crash", "repo": "gitee/demo", "label": "bug", "state": "open", "author": "alice", "assignee": "bob"}, http.StatusOK, `[{"number":"I1AB","title":"Fix crash","state":"open"}]`),
			WantOut: []string{"#I1AB Fix crash [open]"},
		},
		{
			Name:    "search issues empty result [tc-009-3]",
			Args:    []string{"search", "issues", "--q", "none"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `[]`),
			WantOut: []string{"No issues found"},
		},
		{
			Name:    "search users maps query [tc-009-1]",
			Args:    []string{"search", "users", "--q", "alice", "--sort", "joined_at", "--order", "asc", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/search/users", map[string]string{"q": "alice", "sort": "joined_at", "order": "asc"}, http.StatusOK, `[{"login":"alice","name":"Alice"}]`),
			WantOut: []string{"alice - Alice"},
		},
		{
			Name:    "search users empty result [tc-009-3]",
			Args:    []string{"search", "users", "--q", "nobody"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `[]`),
			WantOut: []string{"No users found"},
		},
		{
			Name:        "search API error propagates [tc-009-4]",
			Args:        []string{"search", "repos", "--q", "gt"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusTooManyRequests, `{"message":"rate limited"}`),
			WantErrText: "429",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), searchTestGroups, cases)
}
