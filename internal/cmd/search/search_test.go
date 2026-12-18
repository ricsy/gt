package search

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func searchGroup() cobraadapter.Group {
	return cobraadapter.Group{Path: []string{"search"}, Short: "Search Gitee resources", RunHelp: true}
}

func TestSearchCmd(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), searchGroup())
	cmd := cmdtest.FindSubcommand(t, root, "search")
	if cmd.Use != "search" {
		t.Errorf("expected use 'search', got %s", cmd.Use)
	}
	if len(cmd.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(cmd.Commands()))
	}
}

func TestSearchSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), searchGroup())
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
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), searchGroup())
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
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantOut     []string
		wantErrText string
	}{
		{
			name: "search repos maps filters and renders matches [tc-009-1]",
			args: []string{"search", "repos", "--q", "gt", "--owner", "gitee", "--language", "go", "--fork", "--sort", "stars_count", "--order", "desc", "--page", "1", "--per-page", "10"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/search/repositories" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				q := req.URL.Query()
				if q.Get("q") != "gt" || q.Get("owner") != "gitee" || q.Get("language") != "go" || q.Get("fork") != "true" || q.Get("sort") != "stars_count" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"full_name":"gitee/demo","description":"CLI tool"}]`), nil
			},
			wantOut: []string{"gitee/demo - CLI tool"},
		},
		{
			name: "search repos empty result [tc-009-3]",
			args: []string{"search", "repos", "--q", "nonexistent"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No repositories found"},
		},
		{
			name: "search issues maps filters [tc-009-1]",
			args: []string{"search", "issues", "--q", "crash", "--repo", "gitee/demo", "--language", "go", "--label", "bug", "--state", "open", "--author", "alice", "--assignee", "bob", "--sort", "created_at", "--order", "desc", "--page", "1", "--per-page", "5"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/search/issues" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				q := req.URL.Query()
				if q.Get("q") != "crash" || q.Get("repo") != "gitee/demo" || q.Get("label") != "bug" || q.Get("state") != "open" || q.Get("author") != "alice" || q.Get("assignee") != "bob" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"number":"I1AB","title":"Fix crash","state":"open"}]`), nil
			},
			wantOut: []string{"#I1AB Fix crash [open]"},
		},
		{
			name: "search issues empty result [tc-009-3]",
			args: []string{"search", "issues", "--q", "none"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No issues found"},
		},
		{
			name: "search users maps query [tc-009-1]",
			args: []string{"search", "users", "--q", "alice", "--sort", "joined_at", "--order", "asc", "--page", "1", "--per-page", "10"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/search/users" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if q := req.URL.Query(); q.Get("q") != "alice" || q.Get("sort") != "joined_at" || q.Get("order") != "asc" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"login":"alice","name":"Alice"}]`), nil
			},
			wantOut: []string{"alice - Alice"},
		},
		{
			name: "search users empty result [tc-009-3]",
			args: []string{"search", "users", "--q", "nobody"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No users found"},
		},
		{
			name: "search API error propagates [tc-009-4]",
			args: []string{"search", "repos", "--q", "gt"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusTooManyRequests, `{"message":"rate limited"}`), nil
			},
			wantErrText: "429",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, tc.handler)
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), searchGroup())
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
