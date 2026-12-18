package pr

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
	"github.com/ricsy/gt/pkg/util"
)

var prGroup = cobraadapter.Group{
	Path:    []string{"pr"},
	Short:   "Manage pull requests",
	Long:    "Commands for working with pull requests on Gitee.",
	RunHelp: true,
}

func TestPRCommandHelp(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"pr", "--help"})
	if err := root.Execute(); err != nil {
		t.Errorf("Execute() error = %v", err)
	}
	if buf.Len() == 0 {
		t.Error("expected non-empty help output for pr command")
	}
}

func TestPRSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
	prNode := cmdtest.FindSubcommand(t, root, "pr")
	if len(prNode.Commands()) != 9 {
		t.Fatalf("pr subcommand count = %d, want 9", len(prNode.Commands()))
	}

	listCmd := cmdtest.FindSubcommand(t, root, "pr", "list")
	cmdtest.AssertFlagsExist(t, listCmd, "repo", "state")

	viewCmd := cmdtest.FindSubcommand(t, root, "pr", "view")
	if viewCmd.Use != "view <number>" {
		t.Errorf("pr view Use = %q, want %q", viewCmd.Use, "view <number>")
	}
	if viewCmd.Args == nil {
		t.Error("pr view should have Args defined")
	}
	cmdtest.AssertFlagsExist(t, viewCmd, "repo")

	createCmd := cmdtest.FindSubcommand(t, root, "pr", "create")
	cmdtest.AssertFlagsExist(t, createCmd, "repo", "title", "body", "head", "base")

	mergeCmd := cmdtest.FindSubcommand(t, root, "pr", "merge")
	if mergeCmd.Use != "merge <number>" {
		t.Errorf("pr merge Use = %q, want %q", mergeCmd.Use, "merge <number>")
	}
	cmdtest.AssertFlagsExist(t, mergeCmd, "repo", "pass-gates", "force")

	reviewCmd := cmdtest.FindSubcommand(t, root, "pr", "review")
	if reviewCmd.Use != "review <number>" {
		t.Errorf("pr review Use = %q, want %q", reviewCmd.Use, "review <number>")
	}
	cmdtest.AssertFlagsExist(t, reviewCmd, "repo", "force")

	testCmd := cmdtest.FindSubcommand(t, root, "pr", "test")
	if testCmd.Use != "test <number>" {
		t.Errorf("pr test Use = %q, want %q", testCmd.Use, "test <number>")
	}
	cmdtest.AssertFlagsExist(t, testCmd, "repo", "force")

	closeCmd := cmdtest.FindSubcommand(t, root, "pr", "close")
	if closeCmd.Use != "close <number>" {
		t.Errorf("pr close Use = %q, want %q", closeCmd.Use, "close <number>")
	}
	cmdtest.AssertFlagsExist(t, closeCmd, "repo")

	commentCmd := cmdtest.FindSubcommand(t, root, "pr", "comment")
	if commentCmd.Use != "comment <number>" {
		t.Errorf("pr comment Use = %q, want %q", commentCmd.Use, "comment <number>")
	}
	cmdtest.AssertFlagsExist(t, commentCmd, "repo", "body")

	stateCmd := cmdtest.FindSubcommand(t, root, "pr", "state")
	if stateCmd.Use != "state <number>" {
		t.Errorf("pr state Use = %q, want %q", stateCmd.Use, "state <number>")
	}
	cmdtest.AssertFlagsExist(t, stateCmd, "repo", "state")
}

func TestSplitOwnerRepo(t *testing.T) {
	owner, repo := util.SplitOwnerRepo("owner/repo")
	if owner != "owner" || repo != "repo" {
		t.Errorf("SplitOwnerRepo = (%s, %s), want (owner, repo)", owner, repo)
	}

	owner, repo = util.SplitOwnerRepo("onlyname")
	if repo != "onlyname" || owner != "" {
		t.Errorf("SplitOwnerRepo single = (%s, %s), want (, onlyname)", owner, repo)
	}
}

func TestPRWorkflowContracts(t *testing.T) {
	t.Run("pr list view and create happy paths [tc-006-6]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("list_text", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/pulls" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if got := req.URL.Query().Get("state"); got != "open" {
					t.Fatalf("state query = %q, want open", got)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"number":12,"title":"Fix bug","state":"open"}]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "list", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("pr list error = %v", err)
			}
			if !strings.Contains(stdout, "#12\tFix bug\t[open]") {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("list_json", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if got := req.URL.Query().Get("state"); got != "all" {
					t.Fatalf("state query = %q, want all", got)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"number":13,"title":"Feature","state":"merged"}]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "list", "--repo", "gitee/demo", "--state", "all", "--json")
			if err != nil {
				t.Fatalf("pr list --json error = %v", err)
			}
			var parsed struct {
				PullRequests []struct {
					Number int    `json:"number"`
					State  string `json:"state"`
				} `json:"pull_requests"`
			}
			if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
				t.Fatalf("unmarshal json: %v\nraw: %s", err, stdout)
			}
			if len(parsed.PullRequests) != 1 || parsed.PullRequests[0].Number != 13 || parsed.PullRequests[0].State != "merged" {
				t.Fatalf("unexpected json payload: %+v", parsed)
			}
		})

		t.Run("list_empty", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "list", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("pr list empty error = %v", err)
			}
			if strings.TrimSpace(stdout) != "No pull requests found" {
				t.Fatalf("stdout = %q, want %q", strings.TrimSpace(stdout), "No pull requests found")
			}
		})

		t.Run("view", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/pulls/12" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"number":12,"title":"Fix bug","state":"open","html_url":"https://gitee.com/gitee/demo/pulls/12","body":"PR details","user":{"login":"alice"}}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "view", "12", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("pr view error = %v", err)
			}
			for _, want := range []string{"Title: Fix bug", "State: open", "Author: alice", "URL: https://gitee.com/gitee/demo/pulls/12", "PR details"} {
				if !strings.Contains(stdout, want) {
					t.Fatalf("stdout missing %q:\n%s", want, stdout)
				}
			}
		})

		t.Run("create", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/pulls" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				var payload map[string]any
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["title"] != "Add feature" || payload["body"] != "Body text" || payload["head"] != "feat" || payload["base"] != "main" {
					t.Fatalf("unexpected create payload: %+v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"number":15,"html_url":"https://gitee.com/gitee/demo/pulls/15"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "create", "--repo", "gitee/demo", "--title", "Add feature", "--body", "Body text", "--head", "feat", "--base", "main")
			if err != nil {
				t.Fatalf("pr create error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Created PR #15: https://gitee.com/gitee/demo/pulls/15" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})
	})

	t.Run("pr input validation rejects bad ID and missing fields [tc-006-7]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("view_invalid_id", func(t *testing.T) {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			_, _, err := cmdtest.ExecuteCommand(root, "pr", "view", "not-a-number", "--repo", "gitee/demo")
			if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "invalid PR number") {
				t.Fatalf("expected invalid PR number error, got %q (raw: %v)", rendered, err)
			}
			if called {
				t.Fatal("invalid PR number must fail before HTTP call")
			}
		})

		t.Run("create_missing_title", func(t *testing.T) {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			_, _, err := cmdtest.ExecuteCommand(root, "pr", "create", "--repo", "gitee/demo", "--head", "feat")
			if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "title is required") {
				t.Fatalf("expected title required error, got %q (raw: %v)", rendered, err)
			}
			if called {
				t.Fatal("missing title must fail before HTTP call")
			}
		})

		t.Run("comment_missing_body", func(t *testing.T) {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			_, _, err := cmdtest.ExecuteCommand(root, "pr", "comment", "12", "--repo", "gitee/demo")
			if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "body is required") {
				t.Fatalf("expected body required error, got %q (raw: %v)", rendered, err)
			}
			if called {
				t.Fatal("missing body must fail before HTTP call")
			}
		})
	})

	t.Run("pr merge direct and pass-gates chain [tc-006-8]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("direct_merge", func(t *testing.T) {
			var calls []string
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				calls = append(calls, req.Method+" "+req.URL.Path)
				return cmdtest.JSONResponse(http.StatusOK, `{}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "merge", "12", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("pr merge error = %v", err)
			}
			if len(calls) != 1 || calls[0] != "PUT /api/v5/repos/gitee/demo/pulls/12/merge" {
				t.Fatalf("calls = %v, want single PUT merge", calls)
			}
			if strings.TrimSpace(stdout) != "Merged PR #12" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("pass_gates_force_chain", func(t *testing.T) {
			var calls []string
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				calls = append(calls, req.Method+" "+req.URL.Path)
				raw, _ := io.ReadAll(req.Body)
				switch req.URL.Path {
				case "/api/v5/repos/gitee/demo/pulls/12/review", "/api/v5/repos/gitee/demo/pulls/12/test":
					var body map[string]bool
					if err := json.Unmarshal(raw, &body); err != nil || !body["force"] {
						t.Fatalf("expected force=true in %s body, got %s", req.URL.Path, string(raw))
					}
					return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
				case "/api/v5/repos/gitee/demo/pulls/12/merge":
					return cmdtest.JSONResponse(http.StatusOK, `{}`), nil
				default:
					t.Fatalf("unexpected path: %s", req.URL.Path)
					return nil, nil
				}
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "merge", "12", "--repo", "gitee/demo", "--pass-gates", "--force")
			if err != nil {
				t.Fatalf("pr merge --pass-gates error = %v", err)
			}
			wantCalls := []string{
				"POST /api/v5/repos/gitee/demo/pulls/12/review",
				"POST /api/v5/repos/gitee/demo/pulls/12/test",
				"PUT /api/v5/repos/gitee/demo/pulls/12/merge",
			}
			if len(calls) != len(wantCalls) {
				t.Fatalf("calls = %v, want %v", calls, wantCalls)
			}
			for i := range wantCalls {
				if calls[i] != wantCalls[i] {
					t.Fatalf("call[%d] = %s, want %s", i, calls[i], wantCalls[i])
				}
			}
			if strings.TrimSpace(stdout) != "Merged PR #12" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})
	})

	t.Run("pr merge pass-gates aborts on review gate failure [tc-006-9]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		var calls []string
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			calls = append(calls, req.Method+" "+req.URL.Path)
			return cmdtest.JSONResponse(http.StatusForbidden, `{"message":"review gate blocked"}`), nil
		})

		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
		stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "merge", "12", "--repo", "gitee/demo", "--pass-gates")
		if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "pass review gate") {
			t.Fatalf("expected pass review gate error, got %q (raw: %v)", rendered, err)
		}
		if len(calls) != 1 || calls[0] != "POST /api/v5/repos/gitee/demo/pulls/12/review" {
			t.Fatalf("expected short-circuit after review gate failure, got calls = %v", calls)
		}
		if stdout != "" {
			t.Fatalf("expected empty stdout on failure, got %q", stdout)
		}
	})

	t.Run("pr review test close comment and state [tc-006-10]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("review", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/pulls/12/review" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				if !strings.Contains(string(raw), `"force":true`) {
					t.Fatalf("expected force=true in body, got %s", string(raw))
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "review", "12", "--repo", "gitee/demo", "--force")
			if err != nil {
				t.Fatalf("pr review error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Passed review for PR #12" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("test", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/pulls/12/test" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "test", "12", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("pr test error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Passed test for PR #12" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("close", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/repos/gitee/demo/pulls/12" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				if !strings.Contains(string(raw), `"state":"closed"`) {
					t.Fatalf("expected closed state in body, got %s", string(raw))
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"number":12,"state":"closed"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "close", "12", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("pr close error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Closed PR #12" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("comment", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/pulls/12/comments" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				if !strings.Contains(string(raw), `"body":"Ship it"`) {
					t.Fatalf("expected comment body, got %s", string(raw))
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "comment", "12", "--repo", "gitee/demo", "--body", "Ship it")
			if err != nil {
				t.Fatalf("pr comment error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Comment added to PR #12" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("state", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/repos/gitee/demo/pulls/12" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				if !strings.Contains(string(raw), `"state":"open"`) {
					t.Fatalf("expected open state in body, got %s", string(raw))
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"number":12,"state":"open"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "pr", "state", "12", "--repo", "gitee/demo", "--state", "open")
			if err != nil {
				t.Fatalf("pr state error = %v", err)
			}
			if strings.TrimSpace(stdout) != "PR #12 state set to open" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})
	})

	t.Run("pr mutating --dry-run rejects invalid numbers states and missing fields", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})

		cases := []struct {
			name string
			args []string
			want string
		}{
			{name: "merge_bad_number", args: []string{"pr", "merge", "abc", "--repo", "gitee/demo", "--dry-run"}, want: "invalid PR number"},
			{name: "merge_zero_number", args: []string{"pr", "merge", "0", "--repo", "gitee/demo", "--dry-run"}, want: "invalid PR number"},
			{name: "state_bad_number", args: []string{"pr", "state", "abc", "--repo", "gitee/demo", "--state", "open", "--dry-run"}, want: "invalid PR number"},
			{name: "state_invalid_value", args: []string{"pr", "state", "12", "--repo", "gitee/demo", "--state", "merged", "--dry-run"}, want: "invalid PR state"},
			{name: "create_missing_title", args: []string{"pr", "create", "--repo", "gitee/demo", "--dry-run"}, want: "title is required"},
			{name: "comment_missing_body", args: []string{"pr", "comment", "12", "--repo", "gitee/demo", "--dry-run"}, want: "body is required"},
			{name: "close_bad_number", args: []string{"pr", "close", "bad", "--repo", "gitee/demo", "--dry-run"}, want: "invalid PR number"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
				_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
				rendered := cmdtest.RenderCLIError(err)
				if err == nil || !strings.Contains(rendered, tc.want) {
					t.Fatalf("%v error = %q (raw: %v), want substring %q", tc.args, rendered, err, tc.want)
				}
			})
		}
		if called {
			t.Fatal("dry-run validation failures must not issue HTTP calls")
		}
	})
}
