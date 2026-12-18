package repo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
	"github.com/ricsy/gt/pkg/config"
)

func stubRepoCreateGitDiagnostics(t *testing.T) {
	t.Helper()
	originalHelper := cmdruntime.GitCredentialHelperGet
	originalTargets := cmdruntime.GitCredentialTargetsList
	originalFill := cmdruntime.GitCredentialFill
	originalInside := cmdruntime.GitIsInsideWorkTree
	originalRemoteGetURL := cmdruntime.GitRemoteGetURL
	originalLsRemote := cmdruntime.GitLsRemote
	originalCurrentBranch := cmdruntime.GitCurrentBranch
	t.Cleanup(func() {
		cmdruntime.GitCredentialHelperGet = originalHelper
		cmdruntime.GitCredentialTargetsList = originalTargets
		cmdruntime.GitCredentialFill = originalFill
		cmdruntime.GitIsInsideWorkTree = originalInside
		cmdruntime.GitRemoteGetURL = originalRemoteGetURL
		cmdruntime.GitLsRemote = originalLsRemote
		cmdruntime.GitCurrentBranch = originalCurrentBranch
	})

	cmdruntime.GitCredentialHelperGet = func(context.Context) (string, error) { return "manager", nil }
	cmdruntime.GitCredentialTargetsList = func(context.Context, string) ([]cmdruntime.CredentialTarget, error) {
		return nil, nil
	}
	cmdruntime.GitCredentialFill = func(context.Context, string) (config.HostAuth, error) {
		return config.HostAuth{}, errors.New("not configured")
	}
	cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) { return false, nil }
	cmdruntime.GitRemoteGetURL = func(context.Context, string) (string, error) { return "", errors.New("no remote") }
	cmdruntime.GitLsRemote = func(context.Context, string) error { return nil }
	cmdruntime.GitCurrentBranch = func(context.Context) (string, error) { return "main", nil }
}

func TestRepoSubcommandContracts(t *testing.T) {
	t.Run("repo list limit owner and org scope [tc-007-1]", func(t *testing.T) {
		t.Run("default_with_limit_truncation", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/repos" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[
					{"full_name":"gitee/one","private":false,"description":"first"},
					{"full_name":"gitee/two","private":true,"description":"second"},
					{"full_name":"gitee/three","private":false,"description":"third"}
				]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "list", "--limit", "2")
			if err != nil {
				t.Fatalf("repo list error = %v", err)
			}
			if !strings.Contains(stdout, "gitee/one [public]") || !strings.Contains(stdout, "gitee/two [private]") {
				t.Fatalf("missing expected repos in stdout:\n%s", stdout)
			}
			if strings.Contains(stdout, "gitee/three") {
				t.Fatalf("expected --limit 2 to truncate third repo:\n%s", stdout)
			}
		})

		t.Run("explicit_owner_user_repos", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/users/alice/repos" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"full_name":"alice/demo","private":false}]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "list", "--owner", "alice")
			if err != nil {
				t.Fatalf("repo list --owner alice error = %v", err)
			}
			if strings.TrimSpace(stdout) != "alice/demo [public]" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("org_scope_uses_org_repos_endpoint", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/orgs/gitee/repos" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"full_name":"gitee/org-app","private":true}]`), nil
			})
			t.Setenv("GT_REPO_SCOPE_MODE", cmdruntime.RepoScopeModeOrg)
			t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "list", "--owner", "gitee")
			if err != nil {
				t.Fatalf("repo list org scope error = %v", err)
			}
			if strings.TrimSpace(stdout) != "gitee/org-app [private]" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})
	})

	t.Run("repo view and create [tc-007-2]", func(t *testing.T) {
		t.Run("view", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{
					"full_name":"gitee/demo",
					"description":"Sample repository",
					"html_url":"https://gitee.com/gitee/demo",
					"clone_url":"https://gitee.com/gitee/demo.git",
					"stargazers_count":5,
					"forks_count":2
				}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "view", "gitee/demo")
			if err != nil {
				t.Fatalf("repo view error = %v", err)
			}
			for _, want := range []string{
				"Name: gitee/demo",
				"Description: Sample repository",
				"URL: https://gitee.com/gitee/demo",
				"Clone: https://gitee.com/gitee/demo.git",
				"Stars: 5 | Forks: 2",
			} {
				if !strings.Contains(stdout, want) {
					t.Fatalf("stdout missing %q:\n%s", want, stdout)
				}
			}
		})

		t.Run("create", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			stubRepoCreateGitDiagnostics(t)
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/user/repos" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				var payload map[string]any
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["name"] != "demo" || payload["description"] != "Demo repo" || payload["private"] != true || payload["auto_init"] != true {
					t.Fatalf("unexpected create payload: %+v", payload)
				}
				if payload["gitignore_template"] != "Go" || payload["license_template"] != "MIT" {
					t.Fatalf("unexpected template fields in payload: %+v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{
					"name":"demo",
					"full_name":"gitee/demo",
					"html_url":"https://gitee.com/gitee/demo",
					"clone_url":"https://gitee.com/gitee/demo.git",
					"owner":{"login":"gitee"}
				}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root,
				"repo", "create",
				"--name", "demo",
				"--description", "Demo repo",
				"--auto-init",
				"--gitignore-template", "Go",
				"--license-template", "MIT",
			)
			if err != nil {
				t.Fatalf("repo create error = %v", err)
			}
			for _, want := range []string{
				"Repository created: https://gitee.com/gitee/demo",
				"Push diagnostics:",
				"Suggested remote URL: https://gitee.com/gitee/demo.git",
			} {
				if !strings.Contains(stdout, want) {
					t.Fatalf("stdout missing %q:\n%s", want, stdout)
				}
			}
		})
	})

	t.Run("repo delete empty repo succeeds with yes [tc-007-3]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		var calls []string
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			calls = append(calls, req.Method+" "+req.URL.Path)
			switch req.Method + " " + req.URL.Path {
			case "GET /api/v5/repos/gitee/empty-repo":
				return cmdtest.JSONResponse(http.StatusOK, `{"full_name":"gitee/empty-repo","name":"empty-repo","owner":{"login":"gitee"},"default_branch":"","pushed_at":""}`), nil
			case "DELETE /api/v5/repos/gitee/empty-repo":
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			default:
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				return nil, nil
			}
		})

		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
		stdout, stderr, err := cmdtest.ExecuteCommand(root, "repo", "delete", "gitee/empty-repo", "--yes")
		if err != nil {
			t.Fatalf("repo delete empty repo error = %v", err)
		}
		if len(calls) != 2 || calls[0] != "GET /api/v5/repos/gitee/empty-repo" || calls[1] != "DELETE /api/v5/repos/gitee/empty-repo" {
			t.Fatalf("calls = %v, want GET then DELETE", calls)
		}
		if strings.TrimSpace(stdout) != "Deleted repository: gitee/empty-repo" {
			t.Fatalf("unexpected stdout: %q", stdout)
		}
		if !strings.Contains(stderr, "No commit history detected") {
			t.Fatalf("expected no-history notice on stderr, got %q", stderr)
		}
	})

	t.Run("repo delete committed repo and out-of-scope owner blocked [tc-007-4]", func(t *testing.T) {
		t.Run("delete_committed_repo_blocked_before_delete", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			deleteCalled := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				switch req.Method + " " + req.URL.Path {
				case "GET /api/v5/repos/gitee/busy-repo":
					return cmdtest.JSONResponse(http.StatusOK, `{"full_name":"gitee/busy-repo","name":"busy-repo","owner":{"login":"gitee"},"default_branch":"main","pushed_at":"2026-06-15T00:00:00Z"}`), nil
				case "GET /api/v5/repos/gitee/busy-repo/commits":
					return cmdtest.JSONResponse(http.StatusOK, `[{"sha":"abc123","commit":{"committer":{"date":"2026-06-15T00:00:00Z"},"message":"feat: initial commit"}}]`), nil
				case "DELETE /api/v5/repos/gitee/busy-repo":
					deleteCalled = true
					return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
				default:
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
					return nil, nil
				}
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "delete", "gitee/busy-repo", "--yes")
			if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "has commit history") {
				t.Fatalf("expected commit history guard error, got %q (raw: %v)", rendered, err)
			}
			if deleteCalled {
				t.Fatal("DELETE must never be sent for non-interactive repo with commit history")
			}
			if stdout != "" {
				t.Fatalf("expected empty stdout on blocked delete, got %q", stdout)
			}
		})

		t.Run("list_out_of_scope_owner_blocked_before_http", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})
			t.Setenv("GT_REPO_SCOPE_MODE", cmdruntime.RepoScopeModeOrg)
			t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			_, _, err := cmdtest.ExecuteCommand(root, "repo", "list", "--owner", "alice")
			if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "outside the active scope") {
				t.Fatalf("expected scope violation error, got %q (raw: %v)", rendered, err)
			}
			if called {
				t.Fatal("out-of-scope owner must fail before HTTP call")
			}
		})
	})

	t.Run("repo branch lifecycle [tc-007-5]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("list", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/branches" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				q := req.URL.Query()
				if q.Get("sort") != "name" || q.Get("direction") != "asc" || q.Get("page") != "1" || q.Get("per_page") != "20" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[
					{"name":"main","commit":{"sha":"abc123"},"protected":true},
					{"name":"dev","commit":{"sha":"def456"},"protected":false}
				]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "branch", "list", "--repo", "gitee/demo", "--sort", "name", "--direction", "asc", "--page", "1", "--per-page", "20")
			if err != nil {
				t.Fatalf("repo branch list error = %v", err)
			}
			if !strings.Contains(stdout, "main\tabc123\tprotected") || !strings.Contains(stdout, "dev\tdef456\tunprotected") {
				t.Fatalf("unexpected stdout:\n%s", stdout)
			}
		})

		t.Run("view", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/branches/main" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"name":"main","commit":{"sha":"abc123"},"protected":true}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "branch", "view", "main", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("repo branch view error = %v", err)
			}
			if strings.TrimSpace(stdout) != "main\tabc123\tprotected" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("create", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/branches" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				var payload map[string]string
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["refs"] != "main" || payload["branch_name"] != "feat" {
					t.Fatalf("unexpected branch create payload: %+v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"name":"feat","commit":{"sha":"fed789"},"protected":false}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "branch", "create", "feat", "--repo", "gitee/demo", "--refs", "main")
			if err != nil {
				t.Fatalf("repo branch create error = %v", err)
			}
			if strings.TrimSpace(stdout) != "feat\tfed789\tunprotected" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("protect", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/repos/gitee/demo/branches/feat/protection" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"name":"feat","commit":{"sha":"fed789"},"protected":true}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "branch", "protect", "feat", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("repo branch protect error = %v", err)
			}
			if strings.TrimSpace(stdout) != "feat\tfed789\tprotected" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("unprotect", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/repos/gitee/demo/branches/feat/protection" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "branch", "unprotect", "feat", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("repo branch unprotect error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Unprotected branch: feat" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})
	})

	t.Run("repo collaborator management [tc-007-6]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("list", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/collaborators" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"login":"alice","name":"Alice"}]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "collaborator", "list", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("repo collaborator list error = %v", err)
			}
			if strings.TrimSpace(stdout) != "alice (Alice)" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("view", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/collaborators/alice" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "collaborator", "view", "alice", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("repo collaborator view error = %v", err)
			}
			if strings.TrimSpace(stdout) != "alice is a collaborator" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("perm", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/collaborators/alice/permission" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"permission":"admin"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "collaborator", "perm", "alice", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("repo collaborator perm error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Permission: admin" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("add", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/repos/gitee/demo/collaborators/alice" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				if !strings.Contains(string(raw), `"permission":"push"`) {
					t.Fatalf("expected permission push in body, got %s", string(raw))
				}
				return cmdtest.JSONResponse(http.StatusOK, `{}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "collaborator", "add", "alice", "--repo", "gitee/demo", "--permission", "push")
			if err != nil {
				t.Fatalf("repo collaborator add error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Added collaborator: alice" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("remove", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/repos/gitee/demo/collaborators/alice" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "collaborator", "remove", "alice", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("repo collaborator remove error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Removed collaborator: alice" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})
	})

	t.Run("repo fork list and create [tc-007-7]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("list", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/forks" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				q := req.URL.Query()
				if q.Get("sort") != "newest" || q.Get("page") != "1" || q.Get("per_page") != "5" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"full_name":"alice/demo"}]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "fork", "list", "--repo", "gitee/demo", "--sort", "newest", "--page", "1", "--per-page", "5")
			if err != nil {
				t.Fatalf("repo fork list error = %v", err)
			}
			if strings.TrimSpace(stdout) != "alice/demo" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("create", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/forks" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"full_name":"alice/demo","html_url":"https://gitee.com/alice/demo"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "fork", "create", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("repo fork create error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Forked: https://gitee.com/alice/demo" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})
	})
}
