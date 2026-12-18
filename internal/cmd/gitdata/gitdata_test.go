package gitdata

import (
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func gitDataGroup() cobraadapter.Group {
	return cobraadapter.Group{
		Path:    []string{"gitdata"},
		Short:   "Manage git data objects",
		RunHelp: true,
	}
}

func TestGitDataSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), gitDataGroup())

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
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantOut     []string
		wantErrText string
	}{
		{
			name: "get blob [tc-009-1]",
			args: []string{"gitdata", "blob", "abc123", "--repo", "gitee/demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/git/blobs/abc123" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"sha":"abc123","size":5,"encoding":"utf-8","content":"hello"}`), nil
			},
			wantOut: []string{"SHA: abc123", "Size: 5", "Encoding: utf-8", "hello"},
		},
		{
			name: "get tree non-recursive [tc-009-1]",
			args: []string{"gitdata", "tree", "main", "--repo", "gitee/demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/git/trees/main" || req.URL.RawQuery != "" {
					t.Fatalf("unexpected request: %s %s?%s", req.Method, req.URL.Path, req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"sha":"main","tree":[{"type":"blob","sha":"111","path":"README.md"}]}`), nil
			},
			wantOut: []string{"blob\t111\tREADME.md"},
		},
		{
			name: "get tree recursive maps query [tc-009-3]",
			args: []string{"gitdata", "tree", "main", "--repo", "gitee/demo", "--recursive"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/git/trees/main" || req.URL.Query().Get("recursive") != "1" {
					t.Fatalf("unexpected request: %s %s?%s", req.Method, req.URL.Path, req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"sha":"main","tree":[{"type":"tree","sha":"222","path":"pkg"}]}`), nil
			},
			wantOut: []string{"tree\t222\tpkg"},
		},
		{
			name: "get metrics [tc-009-1]",
			args: []string{"gitdata", "metrics", "--repo", "gitee/demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/git/gitee_metrics" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"total_score":95,"created_at":"2026-01-01","data":"quality=A"}`), nil
			},
			wantOut: []string{"Score: 95", "Created: 2026-01-01", "quality=A"},
		},
		{
			name: "gitdata API error propagates [tc-009-4]",
			args: []string{"gitdata", "blob", "missing", "--repo", "gitee/demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusNotFound, `{"message":"not found"}`), nil
			},
			wantErrText: "404",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, tc.handler)
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), gitDataGroup())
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
