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
	"github.com/ricsy/gt/internal/cmdruntime"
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
	cmdtest.AssertFlagsExist(t, listCmd, "repo", "owner", "state", "labels", "sort", "direction", "milestone", "assignee", "creator", "search", "limit", "page", "per-page", "fields", "full", "compact")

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
				if q.Get("state") != "all" || q.Get("page") != "1" || q.Get("per_page") != "5" {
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
				Items []struct {
					Number string `json:"number"`
					State  string `json:"state"`
					User   string `json:"user"`
				} `json:"items"`
				Count   int  `json:"count"`
				Page    int  `json:"page"`
				PerPage int  `json:"per_page"`
				HasMore bool `json:"has_more"`
			}
			if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
				t.Fatalf("unmarshal json output: %v\nraw: %s", err, stdout)
			}
			if parsed.Count != 1 || parsed.Page != 1 || parsed.PerPage != 5 || parsed.HasMore || len(parsed.Items) != 1 || parsed.Items[0].Number != "I101" || parsed.Items[0].State != "closed" || parsed.Items[0].User != "alice" {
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

	t.Run("issue workflow supports unified --repo owner/repo across list view create state comment", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		var calls []string
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			calls = append(calls, req.Method+" "+req.URL.Path)
			switch req.Method + " " + req.URL.Path {
			case "GET /api/v5/repos/gitee/demo/issues":
				return cmdtest.JSONResponse(http.StatusOK, `[{"number":"I200","state":"open","title":"Unified repo","user":{"login":"alice"}}]`), nil
			case "GET /api/v5/repos/gitee/demo/issues/I200":
				return cmdtest.JSONResponse(http.StatusOK, `{"number":"I200","state":"open","title":"Unified repo","body":"Details","comments":0,"created_at":"2026-01-01T00:00:00Z","user":{"login":"alice"}}`), nil
			case "POST /api/v5/repos/gitee/issues":
				return cmdtest.JSONResponse(http.StatusCreated, `{"number":"I201","title":"Created via unified repo","html_url":"https://gitee.com/gitee/demo/issues/I201"}`), nil
			case "PATCH /api/v5/repos/gitee/issues/I201":
				return cmdtest.JSONResponse(http.StatusOK, `{"number":"I201","state":"closed"}`), nil
			case "POST /api/v5/repos/gitee/demo/issues/I201/comments":
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":99,"body":"Done"}`), nil
			default:
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				return nil, nil
			}
		})

		run := func(args ...string) string {
			t.Helper()
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, args...)
			if err != nil {
				t.Fatalf("%v error = %v", args, err)
			}
			return stdout
		}

		if out := run("issue", "list", "--repo", "gitee/demo"); !strings.Contains(out, "#I200 [open] Unified repo (by alice)") {
			t.Fatalf("unexpected list stdout: %q", out)
		}
		if out := run("issue", "view", "I200", "--repo", "gitee/demo"); !strings.Contains(out, "#I200 Unified repo") {
			t.Fatalf("unexpected view stdout: %q", out)
		}
		if out := run("issue", "create", "--repo", "gitee/demo", "--title", "Created via unified repo"); !strings.Contains(out, "#I201") {
			t.Fatalf("unexpected create stdout: %q", out)
		}
		if out := run("issue", "state", "I201", "--repo", "gitee/demo", "--state", "closed"); !strings.Contains(out, "Issue #I201 state set to closed") {
			t.Fatalf("unexpected state stdout: %q", out)
		}
		if out := run("issue", "comment", "I201", "--repo", "gitee/demo", "--body", "Done"); !strings.Contains(out, "ID: 99") {
			t.Fatalf("unexpected comment stdout: %q", out)
		}
		if len(calls) != 5 {
			t.Fatalf("expected 5 API calls, got %v", calls)
		}
	})

	t.Run("issue list pagination summary projection and output control validation", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		const fullIssuePayload = `[{
			"id": 1001,
			"number": "I300",
			"state": "open",
			"title": "Large issue payload",
			"body": "Very long markdown body that should be omitted from default summary output to save tokens across agent workflows.",
			"html_url": "https://gitee.com/gitee/demo/issues/I300",
			"url": "https://gitee.com/api/v5/repos/gitee/demo/issues/I300",
			"repository_url": "https://gitee.com/api/v5/repos/gitee/demo",
			"labels_url": "https://gitee.com/api/v5/repos/gitee/demo/issues/I300/labels{/name}",
			"comments_url": "https://gitee.com/api/v5/repos/gitee/demo/issues/I300/comments",
			"comments": 3,
			"created_at": "2026-01-01T00:00:00Z",
			"updated_at": "2026-01-02T00:00:00Z",
			"user": {"id": 1, "login": "alice", "name": "Alice", "avatar_url": "https://gitee.com/assets/avatar.png", "html_url": "https://gitee.com/alice"},
			"assignee": {"id": 2, "login": "bob", "name": "Bob"},
			"labels": [{"id": 10, "name": "bug", "color": "ff0000"}],
			"milestone": {"id": 20, "number": 1, "title": "v1.0"}
		}]`

		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("page") != "2" || req.URL.Query().Get("per_page") != "1" {
				t.Fatalf("unexpected pagination query: %s", req.URL.RawQuery)
			}
			return cmdtest.JSONResponse(http.StatusOK, fullIssuePayload), nil
		})

		_, rootSummary := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		summaryOut, _, err := cmdtest.ExecuteCommand(rootSummary, "issue", "list", "--repo", "gitee/demo", "--page", "2", "--per-page", "1", "--json")
		if err != nil {
			t.Fatalf("summary error = %v", err)
		}

		_, rootFull := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		fullOut, _, err := cmdtest.ExecuteCommand(rootFull, "issue", "list", "--repo", "gitee/demo", "--page", "2", "--per-page", "1", "--full", "--json")
		if err != nil {
			t.Fatalf("full error = %v", err)
		}

		if len(summaryOut) >= len(fullOut) {
			t.Fatalf("expected summary JSON (%d bytes) to be smaller than --full (%d bytes)", len(summaryOut), len(fullOut))
		}
		var summaryEnv struct {
			Items    []map[string]any `json:"items"`
			Count    int              `json:"count"`
			Page     int              `json:"page"`
			PerPage  int              `json:"per_page"`
			HasMore  bool             `json:"has_more"`
			NextPage int              `json:"next_page"`
		}
		if err := json.Unmarshal([]byte(summaryOut), &summaryEnv); err != nil {
			t.Fatalf("unmarshal summary output: %v\nraw: %s", err, summaryOut)
		}
		if summaryEnv.Count != 1 || summaryEnv.Page != 2 || summaryEnv.PerPage != 1 || !summaryEnv.HasMore || summaryEnv.NextPage != 3 {
			t.Fatalf("expected pagination metadata in summary output: %+v", summaryEnv)
		}

		_, rootCompact := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		compactOut, _, err := cmdtest.ExecuteCommand(rootCompact, "issue", "list", "--repo", "gitee/demo", "--page", "2", "--per-page", "1", "--compact", "--json")
		if err != nil {
			t.Fatalf("compact error = %v", err)
		}
		if strings.Contains(compactOut, "html_url") {
			t.Fatalf("expected --compact to omit html_url: %s", compactOut)
		}

		_, rootFields := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		fieldsOut, _, err := cmdtest.ExecuteCommand(rootFields, "issue", "list", "--repo", "gitee/demo", "--page", "2", "--per-page", "1", "--fields", "number,title", "--json")
		if err != nil {
			t.Fatalf("--fields error = %v", err)
		}
		var projected struct {
			Items    []map[string]any `json:"items"`
			NextPage int              `json:"next_page"`
		}
		if err := json.Unmarshal([]byte(fieldsOut), &projected); err != nil {
			t.Fatalf("unmarshal projected: %v\nraw: %s", err, fieldsOut)
		}
		if projected.NextPage != 3 || len(projected.Items) != 1 || len(projected.Items[0]) != 2 || projected.Items[0]["number"] != "I300" || projected.Items[0]["title"] != "Large issue payload" {
			t.Fatalf("unexpected projected payload: %+v", projected)
		}

		_, rootUnknownField := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		if _, _, err := cmdtest.ExecuteCommand(rootUnknownField, "issue", "list", "--repo", "gitee/demo", "--page", "2", "--per-page", "1", "--fields", "no_such_field", "--json"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "available fields:") {
			t.Fatalf("expected unknown --fields error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
		}

		_, rootConflict := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		if _, _, err := cmdtest.ExecuteCommand(rootConflict, "issue", "list", "--repo", "gitee/demo", "--full", "--compact"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "--full conflicts with --compact") {
			t.Fatalf("expected --full/--compact conflict error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
		}

		_, rootPerPageConflict := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		if _, _, err := cmdtest.ExecuteCommand(rootPerPageConflict, "issue", "list", "--repo", "gitee/demo", "--per-page", "20", "--limit", "5"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "conflicts with --limit") {
			t.Fatalf("expected --per-page/--limit conflict error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
		}
	})

	t.Run("issue list preserves text output with --fields handles omitempty toon and large int64", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		const payload = `[
			{"id":9007199254740993,"number":"I501","state":"open","title":"With assignee","user":{"login":"alice"},"assignee":{"login":"bob"}},
			{"id":9007199254740994,"number":"I502","state":"open","title":"No assignee","user":{"login":"carol"}}
		]`
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, payload), nil
		})

		_, rootText := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		textOut, _, err := cmdtest.ExecuteCommand(rootText, "issue", "list", "--repo", "gitee/demo", "--fields", "id")
		if err != nil {
			t.Fatalf("text with --fields id error = %v", err)
		}
		if !strings.Contains(textOut, "#I501 [open] With assignee (by alice)") || !strings.Contains(textOut, "#I502 [open] No assignee (by carol)") {
			t.Fatalf("expected complete human-readable rows even with --fields id, got:\n%s", textOut)
		}

		_, rootBigInt := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		bigIntJSON, _, err := cmdtest.ExecuteCommand(rootBigInt, "issue", "list", "--repo", "gitee/demo", "--fields", "id", "--json")
		if err != nil {
			t.Fatalf("big int --fields id --json error = %v", err)
		}
		if !strings.Contains(bigIntJSON, "9007199254740993") || !strings.Contains(bigIntJSON, "9007199254740994") {
			t.Fatalf("expected exact int64 > 2^53 without float precision loss, got:\n%s", bigIntJSON)
		}

		_, rootToon := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
		toonOut, _, err := cmdtest.ExecuteCommand(rootToon, "issue", "list", "--repo", "gitee/demo", "--fields", "number,assignee", "--format", "toon")
		if err != nil {
			t.Fatalf("--fields number,assignee --format toon error = %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(toonOut, "items[2]{number,assignee}:") {
			t.Fatalf("expected TOON tabular header items[2]{number,assignee}:, got:\n%s", toonOut)
		}
		if !strings.Contains(toonOut, "I501") || !strings.Contains(toonOut, "bob") || !strings.Contains(toonOut, "I502") || !strings.Contains(toonOut, "null") {
			t.Fatalf("expected aligned TOON table output with omitempty null fill, got:\n%s", toonOut)
		}
	})

	t.Run("issue list rejects negative page and out-of-bounds per-page with zero network", func(t *testing.T) {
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
			{name: "negative_page", args: []string{"issue", "list", "--repo", "gitee/demo", "--page", "-1"}, want: "--page must be non-negative"},
			{name: "per_page_over_100", args: []string{"issue", "list", "--repo", "gitee/demo", "--per-page", "101"}, want: "--per-page must not exceed 100"},
			{name: "limit_over_100", args: []string{"issue", "list", "--repo", "gitee/demo", "--limit", "101"}, want: "--limit must not exceed 100"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
				_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
				if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, tc.want) {
					t.Fatalf("%v error = %q (raw: %v), want substring %q", tc.args, rendered, err, tc.want)
				}
			})
		}
		if called {
			t.Fatal("pagination validation errors must not issue HTTP calls")
		}
	})

	t.Run("issue mutating dry-run validates explicit owner/repo conflicts org scope and plan summary", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})

		t.Run("rejects_conflicts_and_lone_owner", func(t *testing.T) {
			cases := []struct {
				name string
				args []string
				want string
			}{
				{name: "create_conflict", args: []string{"issue", "create", "-o", "alice", "-r", "gitee/demo", "--title", "Bug", "--dry-run"}, want: "conflicts with --repo"},
				{name: "create_lone_owner", args: []string{"issue", "create", "-o", "alice", "--title", "Bug", "--dry-run"}, want: "--repo is required when --owner is specified"},
				{name: "state_conflict", args: []string{"issue", "state", "I100", "-o", "alice", "-r", "gitee/demo", "--state", "closed", "--dry-run"}, want: "conflicts with --repo"},
				{name: "state_lone_owner", args: []string{"issue", "state", "I100", "-o", "alice", "--state", "closed", "--dry-run"}, want: "--repo is required when --owner is specified"},
				{name: "comment_conflict", args: []string{"issue", "comment", "I100", "-o", "alice", "-r", "gitee/demo", "--body", "hi", "--dry-run"}, want: "conflicts with --repo"},
				{name: "comment_lone_owner", args: []string{"issue", "comment", "I100", "-o", "alice", "--body", "hi", "--dry-run"}, want: "--repo is required when --owner is specified"},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
					_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
					if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, tc.want) {
						t.Fatalf("%v error = %q (raw: %v), want substring %q", tc.args, rendered, err, tc.want)
					}
				})
			}
		})

		t.Run("rejects_org_scope_violation_on_dry_run", func(t *testing.T) {
			t.Setenv("GT_REPO_SCOPE_MODE", cmdruntime.RepoScopeModeOrg)
			t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")

			for _, args := range [][]string{
				{"issue", "create", "--repo", "other/demo", "--title", "Bug", "--dry-run"},
				{"issue", "state", "I100", "-o", "other", "-r", "demo", "--state", "closed", "--dry-run"},
				{"issue", "comment", "I100", "--repo", "other/demo", "--body", "hi", "--dry-run"},
			} {
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
				_, _, err := cmdtest.ExecuteCommand(root, args...)
				if err == nil {
					t.Fatalf("%v expected org scope error on --dry-run, got nil", args)
				}
			}
		})

		t.Run("plan_summary_avoids_duplicate_owner_prefix", func(t *testing.T) {
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "issue", "create", "-o", "gitee", "-r", "gitee/demo", "--title", "Check", "--dry-run")
			if err != nil {
				t.Fatalf("issue create dry-run error = %v", err)
			}
			if !strings.Contains(stdout, `Create issue "Check" in gitee/demo`) || strings.Contains(stdout, "gitee/gitee/demo") {
				t.Fatalf("unexpected plan summary: %q", stdout)
			}
		})

		if called {
			t.Fatal("dry-run validation checks must not issue HTTP calls")
		}
	})
}
