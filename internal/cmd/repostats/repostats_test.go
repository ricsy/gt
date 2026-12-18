package repostats

import (
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var repostatsTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("View repository statistics", "repostats"),
}

func TestRepoStatsCommandAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsTestGroups...)

	statsNode := cmdtest.FindSubcommand(t, root, "repostats")
	if statsNode.Use != "repostats" {
		t.Errorf("expected use 'repostats', got %s", statsNode.Use)
	}
	if len(statsNode.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(statsNode.Commands()))
	}

	trafficCmd := cmdtest.FindSubcommand(t, root, "repostats", "traffic")
	cmdtest.AssertFlagsExist(t, trafficCmd, "owner", "repo", "start-day", "end-day")

	languagesCmd := cmdtest.FindSubcommand(t, root, "repostats", "languages")
	cmdtest.AssertFlagsExist(t, languagesCmd, "owner", "repo")

	contributorsCmd := cmdtest.FindSubcommand(t, root, "repostats", "contributors")
	cmdtest.AssertFlagsExist(t, contributorsCmd, "owner", "repo", "fields")
}

func TestRepoStatsExecutionContracts(t *testing.T) {
	cases := []cmdtest.ExecutionContractCase{
		{
			Name: "traffic data [tc-009-1]",
			Args: []string{"repostats", "traffic", "--owner", "gitee", "--repo", "demo", "--start-day", "2026-01-01", "--end-day", "2026-01-07"},
			Handler: func(t *testing.T, req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPost, "/api/v5/repos/gitee/demo/traffic-data")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["start_day"] != "2026-01-01" || payload["end_day"] != "2026-01-07" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"summary":{"ip":10,"pull":5,"push":2,"download_zip":1},"counts":[{"bucket":"2026-01-01","ip":10,"pull":5,"push":2,"download_zip":1}]}`), nil
			},
			WantOut: []string{"Traffic Data for gitee/demo", "Total - Views: 10, Pulls: 5, Pushes: 2, Downloads: 1", "Daily breakdown:", "Bucket 2026-01-01: Views: 10, Pulls: 5, Pushes: 2, Downloads: 1"},
		},
		{
			Name:    "languages map [tc-009-1]",
			Args:    []string{"repostats", "languages", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/languages", http.StatusOK, `{"languages":{"Go":1234}}`),
			WantOut: []string{"Languages for gitee/demo", "Go: 1234 bytes"},
		},
		{
			Name:    "languages empty array fallback [tc-009-3]",
			Args:    []string{"repostats", "languages", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `{"languages":[]}`),
			WantOut: []string{"Languages for gitee/demo"},
		},
		{
			Name:    "contributors list [tc-009-1]",
			Args:    []string{"repostats", "contributors", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/contributors", http.StatusOK, `[{"name":"alice","email":"alice@example.com","contributions":12}]`),
			WantOut: []string{"Contributors for gitee/demo", "alice (alice@example.com): 12 contributions"},
		},
		{
			Name:    "contributors empty [tc-009-3]",
			Args:    []string{"repostats", "contributors", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `[]`),
			WantOut: []string{"No contributors found"},
		},
		{
			Name:        "repostats API error propagates [tc-009-4]",
			Args:        []string{"repostats", "traffic", "--owner", "gitee", "--repo", "demo"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusInternalServerError, `{"message":"error"}`),
			WantErrText: "failed to get traffic data",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), repostatsTestGroups, cases)
}

func TestRepoStatsOwnerRepoResolutionScopeAndProjection(t *testing.T) {
	t.Run("repo owner/repo format without -o hits target API and renders resolved owner/repo", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/contributors" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, `[{"name":"alice","email":"alice@example.com","contributions":12}]`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "repostats", "contributors", "--repo", "gitee/demo")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "Contributors for gitee/demo") || !strings.Contains(stdout, "alice (alice@example.com): 12 contributions") {
			t.Fatalf("stdout = %q", stdout)
		}
	})

	t.Run("legacy -o owner -r repo remains compatible", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/languages" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, `{"languages":{"Go":1234}}`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "repostats", "languages", "-o", "gitee", "-r", "demo")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "Languages for gitee/demo") {
			t.Fatalf("stdout = %q", stdout)
		}
	})

	t.Run("missing repo context fails with unified error and zero HTTP calls", func(t *testing.T) {
		cmdtest.StubNoGitWorkTree(t)
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsTestGroups...)
		_, _, err := cmdtest.ExecuteCommand(root, "repostats", "contributors")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "repo is required") {
			t.Fatalf("expected repo is required error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if called {
			t.Fatal("expected zero HTTP requests when repo context is missing")
		}
	})

	t.Run("org repo scope blocks out-of-scope owner with zero HTTP calls", func(t *testing.T) {
		for _, args := range [][]string{
			{"repostats", "contributors", "-o", "alice", "-r", "demo"},
			{"repostats", "contributors", "--repo", "alice/demo"},
		} {
			t.Run(strings.Join(args, " "), func(t *testing.T) {
				called := false
				cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
					called = true
					return nil, nil
				})
				t.Setenv("GT_REPO_SCOPE_MODE", "org")
				t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsTestGroups...)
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

	t.Run("fields projects contributors JSON and TOON outputs and rejects unknown fields", func(t *testing.T) {
		body := `[{"name":"alice","email":"alice@example.com","contributions":12}]`
		for _, formatArgs := range [][]string{{"--json"}, {"--format", "toon"}} {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, body), nil
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsTestGroups...)
			args := append([]string{"repostats", "contributors", "--repo", "gitee/demo", "--fields", "name,contributions"}, formatArgs...)
			stdout, _, err := cmdtest.ExecuteCommand(root, args...)
			if err != nil {
				t.Fatalf("Execute(%v) error: %v (%s)", args, err, cmdtest.RenderCLIError(err))
			}
			if !strings.Contains(stdout, "alice") || strings.Contains(stdout, "alice@example.com") {
				t.Fatalf("unexpected projected stdout: %s", stdout)
			}
		}

		// 验证未知字段报错
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, body), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsTestGroups...)
		_, _, err := cmdtest.ExecuteCommand(root, "repostats", "contributors", "--repo", "gitee/demo", "--fields", "no_such_field", "--json")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "available fields:") {
			t.Fatalf("expected unknown fields error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}

		// 验证空字段段零网络拒绝
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})
		_, root2 := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsTestGroups...)
		_, _, err = cmdtest.ExecuteCommand(root2, "repostats", "contributors", "--repo", "gitee/demo", "--fields", "name, ,email")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "empty field name") {
			t.Fatalf("expected empty field name error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if called {
			t.Fatal("expected zero HTTP requests for invalid --fields syntax")
		}
	})

	t.Run("empty contributors JSON normalizes nil slice to empty array", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, `null`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repostatsTestGroups...)
		stdout, _, err := cmdtest.ExecuteCommand(root, "repostats", "contributors", "--repo", "gitee/demo", "--json")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if strings.TrimSpace(stdout) != `{"owner":"gitee","repo":"demo","contributors":[]}` {
			t.Fatalf("stdout = %q", stdout)
		}
	})
}
