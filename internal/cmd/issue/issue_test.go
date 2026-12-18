package issue

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var issueGroup = cobraadapter.Group{
	Path:    []string{"issue"},
	Short:   "Manage issues",
	Long:    "Commands for managing Gitee issues",
	RunHelp: true,
}

func TestIssueCommandHelp(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"issue", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("issue --help error = %v", err)
	}
	if buf.Len() == 0 {
		t.Fatal("expected non-empty help output for issue command")
	}
}

func TestIssueSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
	issueNode := cmdtest.FindSubcommand(t, root, "issue")
	if len(issueNode.Commands()) != 6 {
		t.Fatalf("issue subcommand count = %d, want 6", len(issueNode.Commands()))
	}

	listCmd := cmdtest.FindSubcommand(t, root, "issue", "list")
	if listCmd.Use != "list" {
		t.Errorf("issue list Use = %q, want %q", listCmd.Use, "list")
	}
	cmdtest.AssertFlagsExist(t, listCmd, "repo", "owner", "state", "labels", "sort", "direction", "milestone", "assignee", "creator", "search", "limit")

	viewCmd := cmdtest.FindSubcommand(t, root, "issue", "view")
	if viewCmd.Use != "view <number>" {
		t.Errorf("issue view Use = %q, want %q", viewCmd.Use, "view <number>")
	}
	cmdtest.AssertFlagsExist(t, viewCmd, "repo", "owner")

	createCmd := cmdtest.FindSubcommand(t, root, "issue", "create")
	if createCmd.Use != "create" {
		t.Errorf("issue create Use = %q, want %q", createCmd.Use, "create")
	}
	cmdtest.AssertFlagsExist(t, createCmd, "repo", "owner", "title", "body")

	updateCmd := cmdtest.FindSubcommand(t, root, "issue", "update")
	if updateCmd.Use != "update <number>" {
		t.Fatalf("issue update Use = %q, want %q", updateCmd.Use, "update <number>")
	}
	cmdtest.AssertFlagsExist(t, updateCmd, "repo", "title", "body", "body-file")
	if flag := updateCmd.Flags().ShorthandLookup("F"); flag == nil || flag.Name != "body-file" {
		t.Errorf("expected -F shorthand to map to --body-file, got %v", flag)
	}

	stateCmd := cmdtest.FindSubcommand(t, root, "issue", "state")
	if stateCmd.Use != "state <number>" {
		t.Errorf("issue state Use = %q, want %q", stateCmd.Use, "state <number>")
	}
	cmdtest.AssertFlagsExist(t, stateCmd, "repo", "owner", "state")

	commentCmd := cmdtest.FindSubcommand(t, root, "issue", "comment")
	if commentCmd.Use != "comment <number>" {
		t.Errorf("issue comment Use = %q, want %q", commentCmd.Use, "comment <number>")
	}
	cmdtest.AssertFlagsExist(t, commentCmd, "repo", "owner", "body")
}

func TestBuildIssueUpdateRequestRequiresChangedField(t *testing.T) {
	_, err := buildIssueUpdateRequest(issueUpdateInput{}, nil)
	if err == nil {
		t.Fatal("expected an error when no update field is provided")
	}
	if !strings.Contains(err.Error(), "at least one of --title, --body, or --body-file must be provided") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuildIssueUpdateRequestRejectsMutuallyExclusiveBodyFlags(t *testing.T) {
	_, err := buildIssueUpdateRequest(issueUpdateInput{
		Body:             "inline",
		BodyFile:         "body.md",
		BodyProvided:     true,
		BodyFileProvided: true,
	}, nil)
	if err == nil {
		t.Fatal("expected an error when both --body and --body-file are provided")
	}
}

func TestIssueUpdateCLIMutualExclusionAndRequiredFields(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
	root.SetOut(new(bytes.Buffer))
	root.SetErr(new(bytes.Buffer))

	root.SetArgs([]string{"issue", "update", "I123"})
	if err := root.Execute(); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "at least one of --title, --body, or --body-file must be provided") {
		t.Fatalf("expected missing fields error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
	}

	root.SetArgs([]string{"issue", "update", "I123", "--body", "text", "-F", "file.md"})
	if err := root.Execute(); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "mutually exclusive") {
		t.Fatalf("expected mutual exclusion error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
	}
}

func TestBuildIssueUpdateRequestReadsBodyFile(t *testing.T) {
	bodyPath := filepath.Join(t.TempDir(), "issue.md")
	const body = "# Updated issue\n\nDetails.\n"
	if err := os.WriteFile(bodyPath, []byte(body), 0o600); err != nil {
		t.Fatalf("failed to write body fixture: %v", err)
	}

	req, err := buildIssueUpdateRequest(issueUpdateInput{
		BodyFile:         bodyPath,
		BodyFileProvided: true,
	}, nil)
	if err != nil {
		t.Fatalf("buildIssueUpdateRequest() error = %v", err)
	}
	if req.Body == nil || *req.Body != body {
		t.Fatalf("request body = %v, want %q", req.Body, body)
	}
}

func TestBuildIssueUpdateRequestReadsBodyFromStdin(t *testing.T) {
	req, err := buildIssueUpdateRequest(issueUpdateInput{
		BodyFile:         "-",
		BodyFileProvided: true,
	}, bytes.NewBufferString("updated from stdin"))
	if err != nil {
		t.Fatalf("buildIssueUpdateRequest() error = %v", err)
	}
	if req.Body == nil || *req.Body != "updated from stdin" {
		t.Fatalf("request body = %v", req.Body)
	}
}

func TestIssueWorkflowContracts(t *testing.T) {
	t.Run("issue list text json and empty [tc-006-1]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("text", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/issues" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.String())
				}
				if got := req.Header.Get("Authorization"); got != "token test-token" {
					t.Fatalf("Authorization = %q, want %q", got, "token test-token")
				}
				q := req.URL.Query()
				if q.Get("state") != "open" || q.Get("per_page") != "10" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"number":"I100","state":"open","title":"Bug title","user":{"login":"alice"}}]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "list", "--owner", "gitee", "--repo", "demo")
			if err != nil {
				t.Fatalf("issue list error = %v", err)
			}
			if !strings.Contains(stdout, "#I100 [open] Bug title (by alice)") {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("json", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				q := req.URL.Query()
				if q.Get("state") != "all" || q.Get("per_page") != "5" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"number":"I101","state":"closed","title":"Done","user":{"login":"alice"}}]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "list", "--owner", "gitee", "--repo", "demo", "--state", "all", "--limit", "5", "--json")
			if err != nil {
				t.Fatalf("issue list --json error = %v", err)
			}
			var parsed struct {
				Issues []struct {
					Number string `json:"number"`
					State  string `json:"state"`
				} `json:"issues"`
			}
			if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
				t.Fatalf("unmarshal json output: %v\nraw: %s", err, stdout)
			}
			if len(parsed.Issues) != 1 || parsed.Issues[0].Number != "I101" || parsed.Issues[0].State != "closed" {
				t.Fatalf("unexpected json payload: %+v", parsed)
			}
		})

		t.Run("empty", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "list", "--owner", "gitee", "--repo", "demo")
			if err != nil {
				t.Fatalf("issue list empty error = %v", err)
			}
			if strings.TrimSpace(stdout) != "No issues found" {
				t.Fatalf("stdout = %q, want %q", strings.TrimSpace(stdout), "No issues found")
			}
		})
	})

	t.Run("issue view with comments [tc-006-2]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		var paths []string
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			paths = append(paths, req.Method+" "+req.URL.Path)
			switch req.URL.Path {
			case "/api/v5/repos/gitee/demo/issues/I100":
				return cmdtest.JSONResponse(http.StatusOK, `{"number":"I100","title":"Crash on start","state":"open","comments":1,"body":"Details","created_at":"2026-01-01T00:00:00Z","user":{"login":"alice"}}`), nil
			case "/api/v5/repos/gitee/demo/issues/I100/comments":
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":42,"body":"Confirmed\n","created_at":"2026-01-02T00:00:00Z","user":{"login":"alice"}}]`), nil
			default:
				t.Fatalf("unexpected path: %s", req.URL.Path)
				return nil, nil
			}
		})

		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "view", "I100", "--owner", "gitee", "--repo", "demo")
		if err != nil {
			t.Fatalf("issue view error = %v", err)
		}
		if len(paths) != 2 {
			t.Fatalf("HTTP calls = %v, want 2 calls", paths)
		}
		for _, want := range []string{"#I100 Crash on start", "State: open | Comments: 1", "--- Comments ---", "[2026-01-02T00:00:00Z] alice: Confirmed"} {
			if !strings.Contains(stdout, want) {
				t.Fatalf("stdout missing %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("issue view separates multiple comments by newline and warns on comment load failure", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("multiple_comments_newline_separated", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				switch req.URL.Path {
				case "/api/v5/repos/gitee/demo/issues/I100":
					return cmdtest.JSONResponse(http.StatusOK, `{"number":"I100","title":"Multi","state":"open","comments":2,"body":"Details","created_at":"2026-01-01T00:00:00Z","user":{"login":"alice"}}`), nil
				case "/api/v5/repos/gitee/demo/issues/I100/comments":
					return cmdtest.JSONResponse(http.StatusOK, `[{"id":1,"body":"First","created_at":"2026-01-02T00:00:00Z","user":{"login":"alice"}},{"id":2,"body":"Second","created_at":"2026-01-03T00:00:00Z","user":{"login":"bob"}}]`), nil
				default:
					t.Fatalf("unexpected path: %s", req.URL.Path)
					return nil, nil
				}
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, stderr, err := cmdtest.ExecuteCommand(root, "issue", "view", "I100", "--owner", "gitee", "--repo", "demo")
			if err != nil {
				t.Fatalf("issue view error = %v", err)
			}
			wantBlock := "[2026-01-02T00:00:00Z] alice: First\n[2026-01-03T00:00:00Z] bob: Second\n"
			if !strings.Contains(stdout, wantBlock) {
				t.Fatalf("expected newline-separated comments %q, got:\n%s", wantBlock, stdout)
			}
			if stderr != "" {
				t.Fatalf("expected empty stderr when comments succeed, got %q", stderr)
			}
		})

		t.Run("comment_fetch_failure_warns_to_stderr", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				switch req.URL.Path {
				case "/api/v5/repos/gitee/demo/issues/I100":
					return cmdtest.JSONResponse(http.StatusOK, `{"number":"I100","title":"Partial","state":"open","comments":2,"body":"Details","created_at":"2026-01-01T00:00:00Z","user":{"login":"alice"}}`), nil
				case "/api/v5/repos/gitee/demo/issues/I100/comments":
					return cmdtest.JSONResponse(http.StatusInternalServerError, `{"message":"comments unavailable"}`), nil
				default:
					t.Fatalf("unexpected path: %s", req.URL.Path)
					return nil, nil
				}
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, stderr, err := cmdtest.ExecuteCommand(root, "issue", "view", "I100", "--owner", "gitee", "--repo", "demo")
			if err != nil {
				t.Fatalf("issue view error = %v", err)
			}
			if !strings.Contains(stdout, "#I100 Partial") {
				t.Fatalf("expected issue body even if comments fail, got:\n%s", stdout)
			}
			if !strings.Contains(stderr, "Warning: failed to load issue comments:") {
				t.Fatalf("expected stderr warning when comments fetch fails, got %q", stderr)
			}
		})
	})

	t.Run("issue create normal and dry-run [tc-006-3]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("create", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/issues" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				var payload map[string]any
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["title"] != "New bug" || payload["body"] != "Steps" || payload["repo"] != "demo" {
					t.Fatalf("unexpected create payload: %+v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"number":"I102","title":"New bug","html_url":"https://gitee.com/gitee/demo/issues/I102"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "create", "--owner", "gitee", "--repo", "demo", "--title", "New bug", "--body", "Steps")
			if err != nil {
				t.Fatalf("issue create error = %v", err)
			}
			if !strings.Contains(stdout, "Issue created successfully: #I102 New bug") || !strings.Contains(stdout, "https://gitee.com/gitee/demo/issues/I102") {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("dry_run", func(t *testing.T) {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "create", "--owner", "gitee", "--repo", "demo", "--title", "Preview bug", "--dry-run")
			if err != nil {
				t.Fatalf("issue create --dry-run error = %v", err)
			}
			if called {
				t.Fatal("dry-run must not send HTTP requests")
			}
			if !strings.Contains(stdout, `Create issue "Preview bug" in gitee/demo`) {
				t.Fatalf("unexpected dry-run stdout: %q", stdout)
			}
		})
	})

	t.Run("issue validation and remote 4xx errors [tc-006-4]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("create_missing_title", func(t *testing.T) {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			_, _, err := cmdtest.ExecuteCommand(root, "issue", "create", "--owner", "gitee", "--repo", "demo")
			if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "required flag --title was not set") {
				t.Fatalf("expected missing --title error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
			}
			if called {
				t.Fatal("missing required flag must fail before HTTP call")
			}
		})

		t.Run("state_missing_flag_and_remote_reject", func(t *testing.T) {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return cmdtest.JSONResponse(http.StatusBadRequest, `{"message":"invalid state"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			_, _, err := cmdtest.ExecuteCommand(root, "issue", "state", "I100", "--owner", "gitee", "--repo", "demo")
			if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "required flag --state was not set") {
				t.Fatalf("expected missing --state error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
			}
			if called {
				t.Fatal("missing --state must fail before HTTP call")
			}

			_, root2 := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root2, "issue", "state", "I100", "--owner", "gitee", "--repo", "demo", "--state", "invalid", "--dry-run")
			if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "invalid issue state") {
				t.Fatalf("expected local invalid issue state error on dry-run, got %q (raw: %v)", rendered, err)
			}
			if called {
				t.Fatal("invalid --state must fail in Validate before HTTP call")
			}
			if stdout != "" {
				t.Fatalf("expected empty stdout on error, got %q", stdout)
			}

			_, root3 := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err = cmdtest.ExecuteCommand(root3, "issue", "state", "I100", "--owner", "gitee", "--repo", "demo", "--state", "closed")
			if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "400") || !strings.Contains(rendered, "invalid state") {
				t.Fatalf("expected remote 400 error, got %q (raw: %v)", rendered, err)
			}
			if stdout != "" {
				t.Fatalf("expected empty stdout on error, got %q", stdout)
			}
		})

		t.Run("comment_4xx_passthrough", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusNotFound, `{"message":"404 Issue Not Found"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "comment", "I404", "--owner", "gitee", "--repo", "demo", "--body", "ping")
			if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "failed to add comment") || !strings.Contains(rendered, "404 Issue Not Found") {
				t.Fatalf("expected 404 passthrough error, got %q (raw: %v)", rendered, err)
			}
			if stdout != "" {
				t.Fatalf("expected empty stdout on error, got %q", stdout)
			}
		})
	})

	t.Run("issue update state and comment mutations [tc-006-5]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("update", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/repos/gitee/issues/I100" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				var payload map[string]any
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["repo"] != "demo" || payload["title"] != "Updated title" || payload["body"] != "Updated body" {
					t.Fatalf("unexpected update payload: %+v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"number":"I100","title":"Updated title","html_url":"https://gitee.com/gitee/demo/issues/I100"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "update", "I100", "--repo", "gitee/demo", "--title", "Updated title", "--body", "Updated body")
			if err != nil {
				t.Fatalf("issue update error = %v", err)
			}
			if !strings.Contains(stdout, "Issue updated successfully: #I100 Updated title") {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("state", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/repos/gitee/issues/I100" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				var payload map[string]string
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["state"] != "closed" || payload["repo"] != "demo" {
					t.Fatalf("unexpected state payload: %+v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"number":"I100","state":"closed"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "state", "I100", "--owner", "gitee", "--repo", "demo", "--state", "closed")
			if err != nil {
				t.Fatalf("issue state error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Issue #I100 state set to closed" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("comment", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/issues/I100/comments" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				var payload map[string]string
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["body"] != "LGTM" {
					t.Fatalf("unexpected comment payload: %+v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":42,"body":"LGTM"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "comment", "I100", "--owner", "gitee", "--repo", "demo", "--body", "LGTM")
			if err != nil {
				t.Fatalf("issue comment error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Comment added successfully (ID: 42)" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})
	})
}
