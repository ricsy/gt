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
		t.Run("forwards_pagination_without_client_truncation", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/repos" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				q := req.URL.Query()
				if q.Get("page") != "2" || q.Get("per_page") != "2" {
					t.Fatalf("unexpected pagination query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[
					{"id":1,"full_name":"gitee/one","private":false,"description":"first"},
					{"id":2,"full_name":"gitee/two","private":true,"description":"second"},
					{"id":3,"full_name":"gitee/three","private":false,"description":"third"}
				]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "list", "--page", "2", "--limit", "2")
			if err != nil {
				t.Fatalf("repo list error = %v", err)
			}
			for _, want := range []string{"gitee/one [public]", "gitee/two [private]", "gitee/three [public]"} {
				if !strings.Contains(stdout, want) {
					t.Fatalf("expected server response without silent client truncation, missing %q:\n%s", want, stdout)
				}
			}
		})

		t.Run("explicit_owner_user_repos", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/users/alice/repos" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				q := req.URL.Query()
				if q.Get("page") != "1" || q.Get("per_page") != "30" {
					t.Fatalf("unexpected pagination query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":10,"full_name":"alice/demo","private":false}]`), nil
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
				q := req.URL.Query()
				if q.Get("page") != "3" || q.Get("per_page") != "15" {
					t.Fatalf("unexpected pagination query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":20,"full_name":"gitee/org-app","private":true}]`), nil
			})
			t.Setenv("GT_REPO_SCOPE_MODE", cmdruntime.RepoScopeModeOrg)
			t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "repo", "list", "--owner", "gitee", "--page", "3", "--per-page", "15")
			if err != nil {
				t.Fatalf("repo list org scope error = %v", err)
			}
			if strings.TrimSpace(stdout) != "gitee/org-app [private]" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("json_summary_projection_and_validation", func(t *testing.T) {
			cmdtest.IsolateConfigDir(t)
			const fullRepoPayload = `[{
				"id": 77,
				"full_name": "gitee/demo",
				"name": "demo",
				"private": false,
				"default_branch": "main",
				"description": "Demo repo",
				"html_url": "https://gitee.com/gitee/demo",
				"url": "https://gitee.com/api/v5/repos/gitee/demo",
				"clone_url": "https://gitee.com/gitee/demo.git",
				"ssh_url": "git@gitee.com:gitee/demo.git",
				"forks_url": "https://gitee.com/api/v5/repos/gitee/demo/forks",
				"keys_url": "https://gitee.com/api/v5/repos/gitee/demo/keys{/key_id}",
				"collaborators_url": "https://gitee.com/api/v5/repos/gitee/demo/collaborators{/collaborator}",
				"hooks_url": "https://gitee.com/api/v5/repos/gitee/demo/hooks",
				"branches_url": "https://gitee.com/api/v5/repos/gitee/demo/branches{/branch}",
				"tags_url": "https://gitee.com/api/v5/repos/gitee/demo/tags",
				"blobs_url": "https://gitee.com/api/v5/repos/gitee/demo/git/blobs{/sha}",
				"updated_at": "2026-01-05T00:00:00Z",
				"owner": {"id": 1, "login": "gitee", "name": "Gitee", "avatar_url": "https://gitee.com/avatar.png"}
			}]`

			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, fullRepoPayload), nil
			})

			_, rootSummary := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			summaryOut, _, err := cmdtest.ExecuteCommand(rootSummary, "repo", "list", "--per-page", "1", "--json")
			if err != nil {
				t.Fatalf("repo list --json error = %v", err)
			}

			_, rootFull := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			fullOut, _, err := cmdtest.ExecuteCommand(rootFull, "repo", "list", "--per-page", "1", "--full", "--json")
			if err != nil {
				t.Fatalf("repo list --full --json error = %v", err)
			}

			if len(summaryOut) >= len(fullOut) {
				t.Fatalf("expected summary JSON (%d bytes) smaller than --full (%d bytes)", len(summaryOut), len(fullOut))
			}
			var summaryEnv struct {
				Count    int  `json:"count"`
				Page     int  `json:"page"`
				PerPage  int  `json:"per_page"`
				HasMore  bool `json:"has_more"`
				NextPage int  `json:"next_page"`
			}
			if err := json.Unmarshal([]byte(summaryOut), &summaryEnv); err != nil {
				t.Fatalf("unmarshal summary output: %v\nraw: %s", err, summaryOut)
			}
			if summaryEnv.Count != 1 || summaryEnv.Page != 1 || summaryEnv.PerPage != 1 || !summaryEnv.HasMore || summaryEnv.NextPage != 2 {
				t.Fatalf("expected page envelope metadata: %+v", summaryEnv)
			}

			_, rootFields := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			fieldsOut, _, err := cmdtest.ExecuteCommand(rootFields, "repo", "list", "--per-page", "1", "--fields", "full_name,private", "--json")
			if err != nil {
				t.Fatalf("repo list --fields error = %v", err)
			}
			var projected struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal([]byte(fieldsOut), &projected); err != nil {
				t.Fatalf("unmarshal projected: %v", err)
			}
			if len(projected.Items) != 1 || len(projected.Items[0]) != 2 || projected.Items[0]["full_name"] != "gitee/demo" {
				t.Fatalf("unexpected projected payload: %+v", projected)
			}

			_, rootUnknown := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			if _, _, err := cmdtest.ExecuteCommand(rootUnknown, "repo", "list", "--fields", "bad_field", "--json"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "available fields:") {
				t.Fatalf("expected unknown --fields error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
			}

			_, rootConflict := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			if _, _, err := cmdtest.ExecuteCommand(rootConflict, "repo", "list", "--full", "--compact"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "--full conflicts with --compact") {
				t.Fatalf("expected --full/--compact conflict error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
			}

			_, rootLimitConflict := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			if _, _, err := cmdtest.ExecuteCommand(rootLimitConflict, "repo", "list", "--per-page", "10", "--limit", "5"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "conflicts with --limit") {
				t.Fatalf("expected --per-page/--limit conflict error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
			}

			// --fields id 在 text 模式保留可读输出，并保大整数精度与 TOON omitempty 对齐
			const bigRepoPayload = `[
				{"id":9007199254740993,"full_name":"gitee/one","private":false,"description":"Has desc"},
				{"id":9007199254740994,"full_name":"gitee/two","private":true}
			]`
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, bigRepoPayload), nil
			})
			_, rootText := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			textOut, _, err := cmdtest.ExecuteCommand(rootText, "repo", "list", "--fields", "id")
			if err != nil {
				t.Fatalf("repo list text with --fields id error = %v", err)
			}
			if !strings.Contains(textOut, "gitee/one [public]") || !strings.Contains(textOut, "Has desc") {
				t.Fatalf("expected full text output even with --fields id, got:\n%s", textOut)
			}
			_, rootBigID := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			bigIDOut, _, err := cmdtest.ExecuteCommand(rootBigID, "repo", "list", "--fields", "id", "--json")
			if err != nil {
				t.Fatalf("repo list --fields id --json error = %v", err)
			}
			if !strings.Contains(bigIDOut, "9007199254740993") {
				t.Fatalf("expected exact int64 > 2^53, got:\n%s", bigIDOut)
			}
			_, rootToon := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			toonOut, _, err := cmdtest.ExecuteCommand(rootToon, "repo", "list", "--fields", "full_name,description", "--format", "toon")
			if err != nil {
				t.Fatalf("repo list --format toon error = %v (%s)", err, cmdtest.RenderCLIError(err))
			}
			if !strings.Contains(toonOut, "gitee/one") || !strings.Contains(toonOut, "null") {
				t.Fatalf("expected aligned TOON output, got:\n%s", toonOut)
			}

			// 分页边界零网络校验
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})
			for _, tc := range []struct {
				args []string
				want string
			}{
				{args: []string{"repo", "list", "--page", "-1"}, want: "--page must be non-negative"},
				{args: []string{"repo", "list", "--per-page", "101"}, want: "--per-page must not exceed 100"},
				{args: []string{"repo", "list", "--limit", "101"}, want: "--limit must not exceed 100"},
			} {
				_, rootBad := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
				_, _, err := cmdtest.ExecuteCommand(rootBad, tc.args...)
				if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, tc.want) {
					t.Fatalf("%v error = %q, want %q", tc.args, rendered, tc.want)
				}
			}
			if called {
				t.Fatal("pagination validation errors must not issue HTTP calls")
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
