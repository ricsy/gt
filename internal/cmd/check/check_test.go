package check

import (
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var checkTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Manage check runs", "check"),
}

func TestCheckSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
	checkNode := cmdtest.FindSubcommand(t, root, "check")
	expected := map[string][]string{
		"create":      {"owner", "repo", "name", "head_sha", "details_url", "status", "output_title", "output_summary", "output_text"},
		"view":        {"owner", "repo"},
		"update":      {"owner", "repo", "details_url", "status", "started_at", "conclusion", "completed_at", "output_title", "output_summary", "output_text"},
		"annotations": {"owner", "repo", "page", "per-page", "fields"},
		"commits":     {"owner", "repo", "page", "per-page", "fields"},
	}
	if len(checkNode.Commands()) != len(expected) {
		t.Fatalf("check subcommand count = %d, want %d", len(checkNode.Commands()), len(expected))
	}
	for name, flags := range expected {
		sub := cmdtest.FindSubcommand(t, root, "check", name)
		cmdtest.AssertFlagsExist(t, sub, flags...)
	}
}

func TestCheckExecutionContracts(t *testing.T) {
	cases := []cmdtest.ExecutionContractCase{
		{
			Name: "create check run [tc-008-1]",
			Args: []string{"check", "create", "--owner", "gitee", "--repo", "demo", "--name", "ci", "--head_sha", "abc123", "--details_url", "https://example.com/ci", "--status", "in_progress", "--output_title", "Build", "--output_summary", "Running", "--output_text", "Logs"},
			Handler: func(t *testing.T, req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPost, "/api/v5/repos/gitee/demo/check-runs")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["name"] != "ci" || payload["head_sha"] != "abc123" || payload["output[title]"] != "Build" || payload["output[summary]"] != "Running" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":101,"name":"ci","status":"in_progress","head_sha":"abc123"}`), nil
			},
			WantOut: []string{"Check run created successfully: #101 ci"},
		},
		{
			Name:    "view check run with output [tc-008-1]",
			Args:    []string{"check", "view", "101", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/check-runs/101", http.StatusOK, `{"id":101,"name":"ci","status":"completed","conclusion":"success","head_sha":"abc123","output":{"title":"Build","summary":"All passed"}}`),
			WantOut: []string{"#101 ci", "Status: completed | Conclusion: success", "Head SHA: abc123", "--- Output ---", "All passed"},
		},
		{
			Name:        "view rejects non-numeric check run ID [tc-008-2]",
			Args:        []string{"check", "view", "not-a-number", "--owner", "gitee", "--repo", "demo"},
			WantErrText: "invalid check run ID",
		},
		{
			Name: "update check run [tc-008-1]",
			Args: []string{"check", "update", "101", "--owner", "gitee", "--repo", "demo", "--status", "completed", "--conclusion", "success", "--started_at", "2026-01-01T00:00:00Z", "--completed_at", "2026-01-01T00:01:00Z", "--output_title", "Done", "--output_summary", "Green"},
			Handler: func(t *testing.T, req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPatch, "/api/v5/repos/gitee/demo/check-runs/101")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["status"] != "completed" || payload["conclusion"] != "success" || payload["output[summary]"] != "Green" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":101,"name":"ci","status":"completed","conclusion":"success"}`), nil
			},
			WantOut: []string{"Check run #101 updated successfully"},
		},
		{
			Name:        "update rejects non-numeric check run ID [tc-008-2]",
			Args:        []string{"check", "update", "abc", "--owner", "gitee", "--repo", "demo", "--status", "completed"},
			WantErrText: "invalid check run ID",
		},
		{
			Name:    "annotations list with pagination [tc-008-1]",
			Args:    []string{"check", "annotations", "101", "--owner", "gitee", "--repo", "demo", "--page", "2", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/check-runs/101/annotations", map[string]string{"page": "2", "per_page": "10"}, http.StatusOK, `[{"path":"main.go","start_line":10,"end_line":12,"annotation_level":"warning","message":"unused var"}]`),
			WantOut: []string{"[warning] main.go:10-12 unused var"},
		},
		{
			Name:    "annotations empty list renders fallback [tc-008-3]",
			Args:    []string{"check", "annotations", "101", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `[]`),
			WantOut: []string{"No annotations found"},
		},
		{
			Name:        "annotations rejects non-numeric ID [tc-008-2]",
			Args:        []string{"check", "annotations", "bad", "--owner", "gitee", "--repo", "demo"},
			WantErrText: "invalid check run ID",
		},
		{
			Name:    "commits list check runs [tc-008-1]",
			Args:    []string{"check", "commits", "abc123", "--owner", "gitee", "--repo", "demo", "--page", "1", "--per-page", "5"},
			Handler: cmdtest.QueryJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/commits/abc123/check-runs", map[string]string{"page": "1", "per_page": "5"}, http.StatusOK, `{"total_count":1,"check_runs":[{"id":101,"name":"ci","status":"completed","head_sha":"abc123"}]}`),
			WantOut: []string{"#101 [completed] ci (abc123)"},
		},
		{
			Name:    "commits empty check runs renders fallback [tc-008-3]",
			Args:    []string{"check", "commits", "abc123", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `{"total_count":0,"check_runs":[]}`),
			WantOut: []string{"No check runs found"},
		},
		{
			Name:        "API error propagates wrapped failure [tc-008-4]",
			Args:        []string{"check", "view", "101", "--owner", "gitee", "--repo", "demo"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusNotFound, `{"message":"not found"}`),
			WantErrText: "failed to get check run",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), checkTestGroups, cases)
}

func TestCheckOwnerRepoResolutionScopeAndProjection(t *testing.T) {
	t.Run("repo owner/repo format without -o hits target API", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/commits/abc123/check-runs" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, `{"total_count":1,"check_runs":[{"id":101,"name":"ci","status":"completed","head_sha":"abc123"}]}`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "check", "commits", "abc123", "--repo", "gitee/demo")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "#101 [completed] ci (abc123)") {
			t.Fatalf("stdout = %q", stdout)
		}
	})

	t.Run("legacy -o owner -r repo remains compatible", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/commits/abc123/check-runs" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, `{"total_count":1,"check_runs":[{"id":101,"name":"ci","status":"completed","head_sha":"abc123"}]}`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "check", "commits", "abc123", "-o", "gitee", "-r", "demo")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "#101 [completed] ci (abc123)") {
			t.Fatalf("stdout = %q", stdout)
		}
	})

	t.Run("dry-run plan summary formats --repo owner/repo cleanly", func(t *testing.T) {
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "check", "update", "101", "--repo", "gitee/demo", "--status", "completed", "--dry-run")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "Update check run #101 on gitee/demo") {
			t.Fatalf("dry-run stdout = %q", stdout)
		}
	})

	t.Run("missing repo context fails with unified error and zero HTTP calls", func(t *testing.T) {
		cmdtest.StubNoGitWorkTree(t)
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
		_, _, err := cmdtest.ExecuteCommand(root, "check", "commits", "abc123")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "repo is required") {
			t.Fatalf("expected repo is required error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if called {
			t.Fatal("expected zero HTTP requests when repo context is missing")
		}
	})

	t.Run("org repo scope blocks out-of-scope owner with zero HTTP calls", func(t *testing.T) {
		for _, args := range [][]string{
			{"check", "commits", "abc123", "-o", "alice", "-r", "demo"},
			{"check", "commits", "abc123", "--repo", "alice/demo"},
		} {
			t.Run(strings.Join(args, " "), func(t *testing.T) {
				called := false
				cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
					called = true
					return nil, nil
				})
				t.Setenv("GT_REPO_SCOPE_MODE", "org")
				t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
				_, _, err := cmdtest.ExecuteCommand(root, args...)
				if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "outside the active scope") {
					t.Fatalf("expected repo scope error, got %v (%s)", err, cmdtest.RenderCLIError(err))
				}
				if called {
					t.Fatal("expected zero HTTP requests when blocked by repo scope")
				}
			})
		}
	})

	t.Run("fields projects JSON and TOON outputs and rejects unknown fields", func(t *testing.T) {
		body := `{"total_count":1,"check_runs":[{"id":101,"name":"ci","status":"completed","head_sha":"abc123","html_url":"https://gitee.com/gitee/demo/checks/101"}]}`
		for _, formatArgs := range [][]string{{"--json"}, {"--format", "toon"}} {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, body), nil
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
			args := append([]string{"check", "commits", "abc123", "--repo", "gitee/demo", "--fields", "id,name"}, formatArgs...)
			stdout, _, err := cmdtest.ExecuteCommand(root, args...)
			if err != nil {
				t.Fatalf("Execute(%v) error: %v (%s)", args, err, cmdtest.RenderCLIError(err))
			}
			if !strings.Contains(stdout, "ci") || strings.Contains(stdout, "html_url") || strings.Contains(stdout, "abc123") {
				t.Fatalf("unexpected projected stdout: %s", stdout)
			}
		}

		// 验证未知字段报错
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, body), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
		_, _, err := cmdtest.ExecuteCommand(root, "check", "commits", "abc123", "--repo", "gitee/demo", "--fields", "no_such_field", "--json")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "available fields:") {
			t.Fatalf("expected unknown fields error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}

		// 验证 annotations 也支持 --fields 裁剪
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, `[{"path":"main.go","start_line":10,"end_line":12,"annotation_level":"warning","message":"unused var","blob_href":"https://gitee.com/blob"}]`), nil
		})
		_, rootAnn := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(rootAnn, "check", "annotations", "101", "--repo", "gitee/demo", "--fields", "path,message", "--json")
		if err != nil {
			t.Fatalf("annotations --fields error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, `"path":"main.go"`) || strings.Contains(stdout, "blob_href") {
			t.Fatalf("unexpected projected annotations stdout: %s", stdout)
		}

		// 验证非法空字段零网络拒绝
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})
		_, root2 := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
		_, _, err = cmdtest.ExecuteCommand(root2, "check", "commits", "abc123", "--repo", "gitee/demo", "--fields", "id, ,name")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "empty field name") {
			t.Fatalf("expected empty field name error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if called {
			t.Fatal("expected zero HTTP requests for invalid --fields syntax")
		}
	})

	t.Run("dry-run mutating commands reject owner/repo conflicts orphan owner and out-of-scope with zero HTTP calls", func(t *testing.T) {
		dryRunCases := []struct {
			name        string
			args        []string
			scopeMode   string
			scopeNS     string
			wantErrText string
		}{
			{
				name:        "create conflict",
				args:        []string{"check", "create", "-o", "alice", "-r", "gitee/demo", "--name", "ci", "--head_sha", "abc123", "--output_title", "T", "--output_summary", "S", "--dry-run"},
				wantErrText: "conflicts with --repo",
			},
			{
				name:        "update orphan owner",
				args:        []string{"check", "update", "101", "-o", "alice", "--status", "completed", "--dry-run"},
				wantErrText: "--repo is required when --owner is specified",
			},
			{
				name:        "update org scope violation",
				args:        []string{"check", "update", "101", "--repo", "alice/demo", "--status", "completed", "--dry-run"},
				scopeMode:   "org",
				scopeNS:     "gitee",
				wantErrText: "outside the active scope",
			},
		}
		for _, tc := range dryRunCases {
			t.Run(tc.name, func(t *testing.T) {
				called := false
				cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
					called = true
					return nil, nil
				})
				if tc.scopeMode != "" {
					t.Setenv("GT_REPO_SCOPE_MODE", tc.scopeMode)
					t.Setenv("GT_REPO_SCOPE_NAMESPACE", tc.scopeNS)
				}
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
				_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
				if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), tc.wantErrText) {
					t.Fatalf("expected error containing %q, got %v (%s)", tc.wantErrText, err, cmdtest.RenderCLIError(err))
				}
				if called {
					t.Fatal("expected zero HTTP requests on dry-run validation failure")
				}
			})
		}
	})

	t.Run("pagination rejects negative page and per-page over 100 with zero HTTP calls", func(t *testing.T) {
		for _, tc := range []struct {
			args        []string
			wantErrText string
		}{
			{args: []string{"check", "commits", "abc123", "--repo", "gitee/demo", "--page", "-1"}, wantErrText: "--page must be non-negative"},
			{args: []string{"check", "commits", "abc123", "--repo", "gitee/demo", "--per-page", "101"}, wantErrText: "--per-page must not exceed 100"},
			{args: []string{"check", "annotations", "101", "--repo", "gitee/demo", "--page", "-1"}, wantErrText: "--page must be non-negative"},
			{args: []string{"check", "annotations", "101", "--repo", "gitee/demo", "--per-page", "101"}, wantErrText: "--per-page must not exceed 100"},
		} {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
			_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
			if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), tc.wantErrText) {
				t.Fatalf("args %v: expected error %q, got %v (%s)", tc.args, tc.wantErrText, err, cmdtest.RenderCLIError(err))
			}
			if called {
				t.Fatalf("args %v: expected zero HTTP calls", tc.args)
			}
		}
	})

	t.Run("empty list JSON normalizes nil slices to empty arrays", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if strings.Contains(req.URL.Path, "annotations") {
				return cmdtest.JSONResponse(http.StatusOK, `null`), nil
			}
			return cmdtest.JSONResponse(http.StatusOK, `{"total_count":0,"check_runs":null}`), nil
		})
		for _, args := range [][]string{
			{"check", "commits", "abc123", "--repo", "gitee/demo", "--json"},
			{"check", "annotations", "101", "--repo", "gitee/demo", "--json"},
		} {
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), checkTestGroups...)
			stdout, _, err := cmdtest.ExecuteCommand(root, args...)
			if err != nil {
				t.Fatalf("Execute(%v) error: %v (%s)", args, err, cmdtest.RenderCLIError(err))
			}
			if strings.TrimSpace(stdout) != `[]` {
				t.Fatalf("args %v: stdout = %q, want []", args, stdout)
			}
		}
	})
}
