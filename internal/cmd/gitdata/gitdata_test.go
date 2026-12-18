package gitdata

import (
	"net/http"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var gitDataTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Manage git data objects", "gitdata"),
}

func TestGitDataSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), gitDataTestGroups...)

	gitDataNode := cmdtest.FindSubcommand(t, root, "gitdata")
	if gitDataNode.Name() != "gitdata" {
		t.Errorf("expected name 'gitdata', got %s", gitDataNode.Name())
	}
	if len(gitDataNode.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(gitDataNode.Commands()))
	}

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gitdata", "blob"), "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gitdata", "tree"), "repo", "recursive")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gitdata", "metrics"), "repo")
}

func TestGitDataExecutionContracts(t *testing.T) {
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "get blob [tc-009-1]",
			Args:    []string{"gitdata", "blob", "abc123", "--repo", "gitee/demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/git/blobs/abc123", http.StatusOK, `{"sha":"abc123","size":5,"encoding":"utf-8","content":"hello"}`),
			WantOut: []string{"SHA: abc123", "Size: 5", "Encoding: utf-8", "hello"},
		},
		{
			Name: "get tree non-recursive [tc-009-1]",
			Args: []string{"gitdata", "tree", "main", "--repo", "gitee/demo"},
			Handler: func(t *testing.T, req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodGet, "/api/v5/repos/gitee/demo/git/trees/main")
				if req.URL.RawQuery != "" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"sha":"main","tree":[{"type":"blob","sha":"111","path":"README.md"}]}`), nil
			},
			WantOut: []string{"blob\t111\tREADME.md"},
		},
		{
			Name:    "get tree recursive maps query [tc-009-3]",
			Args:    []string{"gitdata", "tree", "main", "--repo", "gitee/demo", "--recursive"},
			Handler: cmdtest.QueryJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/git/trees/main", map[string]string{"recursive": "1"}, http.StatusOK, `{"sha":"main","tree":[{"type":"tree","sha":"222","path":"pkg"}]}`),
			WantOut: []string{"tree\t222\tpkg"},
		},
		{
			Name:    "get metrics [tc-009-1]",
			Args:    []string{"gitdata", "metrics", "--repo", "gitee/demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/git/gitee_metrics", http.StatusOK, `{"total_score":95,"created_at":"2026-01-01","data":"quality=A"}`),
			WantOut: []string{"Score: 95", "Created: 2026-01-01", "quality=A"},
		},
		{
			Name:        "gitdata API error propagates [tc-009-4]",
			Args:        []string{"gitdata", "blob", "missing", "--repo", "gitee/demo"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusNotFound, `{"message":"not found"}`),
			WantErrText: "404",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), gitDataTestGroups, cases)
}
