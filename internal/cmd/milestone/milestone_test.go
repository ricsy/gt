package milestone

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	surface "github.com/ricsy/command-surface-go"
	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var milestoneGroup = cobraadapter.Group{
	Path:    []string{"milestone"},
	Short:   "Manage milestones",
	Long:    "Commands for managing Gitee milestones",
	RunHelp: true,
}

func TestMilestoneCmd(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
	cmd := cmdtest.FindSubcommand(t, root, "milestone")
	if cmd.Use != "milestone" {
		t.Errorf("expected use 'milestone', got %s", cmd.Use)
	}
	if len(cmd.Commands()) != 5 {
		t.Errorf("expected 5 subcommands, got %d", len(cmd.Commands()))
	}
}

func TestMilestoneSubcommandUses(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)

	cases := []struct {
		path []string
		want string
	}{
		{[]string{"milestone", "list"}, "list"},
		{[]string{"milestone", "view"}, "view <number>"},
		{[]string{"milestone", "create"}, "create"},
		{[]string{"milestone", "update"}, "update <number>"},
		{[]string{"milestone", "delete"}, "delete <number>"},
	}

	for _, tc := range cases {
		if got := cmdtest.FindSubcommand(t, root, tc.path...).Use; got != tc.want {
			t.Errorf("command %v Use = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestMilestoneListFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
	cmd := cmdtest.FindSubcommand(t, root, "milestone", "list")
	cmdtest.AssertFlagsExist(t, cmd, "repo", "owner", "state", "sort", "direction", "page", "per-page", "fields")
}

func TestMilestoneCreateFlags(t *testing.T) {
	frozen, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
	cmd := cmdtest.FindSubcommand(t, root, "milestone", "create")
	cmdtest.AssertFlagsExist(t, cmd, "repo", "owner", "title", "state", "description", "due_on")

	assertSurfaceOptionOptional(t, frozen, "milestone.create", "repo")
	assertSurfaceOptionOptional(t, frozen, "milestone.create", "owner")
	assertSurfaceOptionRequired(t, frozen, "milestone.create", "title")
	assertSurfaceOptionRequired(t, frozen, "milestone.create", "due_on")

	root.SetOut(new(bytes.Buffer))
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"milestone", "create", "--owner", "gitee", "--repo", "demo", "--title", "v1.0"})
	err := root.Execute()
	if err == nil || !strings.Contains(err.Error(), "required flag --due_on was not set") {
		t.Fatalf("expected missing --due_on error, got %v", err)
	}
}

func TestMilestoneExecutionContracts(t *testing.T) {
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "list milestones [tc-008-1]",
			Args:    []string{"milestone", "list", "--owner", "gitee", "--repo", "demo", "--state", "all", "--sort", "due_on", "--direction", "desc", "--page", "1", "--per-page", "10"},
			Handler: cmdtest.QueryJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/milestones", map[string]string{"state": "all", "sort": "due_on", "direction": "desc", "page": "1", "per_page": "10"}, http.StatusOK, `[{"number":1,"state":"open","title":"v1.0","due_on":"2026-12-31"}]`),
			WantOut: []string{"#1 [open] v1.0 (due: 2026-12-31)"},
		},
		{
			Name:    "list empty milestones [tc-008-3]",
			Args:    []string{"milestone", "list", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `[]`),
			WantOut: []string{"No milestones found"},
		},
		{
			Name:    "view milestone with description [tc-008-1]",
			Args:    []string{"milestone", "view", "1", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodGet, "/api/v5/repos/gitee/demo/milestones/1", http.StatusOK, `{"number":1,"state":"open","title":"v1.0","due_on":"2026-12-31","open_issues":3,"closed_issues":7,"description":"First release"}`),
			WantOut: []string{"#1 v1.0", "State: open | Due: 2026-12-31", "Open issues: 3 | Closed issues: 7", "--- Description ---", "First release"},
		},
		{
			Name:        "view rejects non-numeric milestone number [tc-008-2]",
			Args:        []string{"milestone", "view", "abc", "--owner", "gitee", "--repo", "demo"},
			WantErrText: "invalid milestone number",
		},
		{
			Name: "create milestone [tc-008-1]",
			Args: []string{"milestone", "create", "--owner", "gitee", "--repo", "demo", "--title", "v1.0", "--due_on", "2026-12-31", "--state", "open", "--description", "Desc"},
			Handler: func(t *testing.T, req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPost, "/api/v5/repos/gitee/demo/milestones")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["title"] != "v1.0" || payload["due_on"] != "2026-12-31" || payload["description"] != "Desc" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"number":2,"title":"v1.0"}`), nil
			},
			WantOut: []string{"Milestone created successfully: #2 v1.0"},
		},
		{
			Name: "update milestone backfills missing title and due_on from current [tc-008-3]",
			Args: []string{"milestone", "update", "2", "--owner", "gitee", "--repo", "demo", "--state", "closed", "--description", "Done"},
			Handler: func() cmdtest.ContractHandlerFunc {
				step := 0
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					step++
					switch step {
					case 1:
						cmdtest.AssertRequest(t, req, http.MethodGet, "/api/v5/repos/gitee/demo/milestones/2")
						return cmdtest.JSONResponse(http.StatusOK, `{"number":2,"title":"v1.0","due_on":"2026-12-31"}`), nil
					case 2:
						cmdtest.AssertRequest(t, req, http.MethodPatch, "/api/v5/repos/gitee/demo/milestones/2")
						payload := cmdtest.DecodeJSONBody(t, req)
						if payload["title"] != "v1.0" || payload["due_on"] != "2026-12-31" || payload["state"] != "closed" || payload["description"] != "Done" {
							t.Fatalf("unexpected backfill payload: %v", payload)
						}
						return cmdtest.JSONResponse(http.StatusOK, `{"number":2,"title":"v1.0","state":"closed"}`), nil
					default:
						t.Fatalf("unexpected extra HTTP call #%d: %s %s", step, req.Method, req.URL.Path)
						return nil, nil
					}
				}
			}(),
			WantOut: []string{"Milestone #2 updated successfully"},
		},
		{
			Name:        "update rejects non-numeric milestone number [tc-008-2]",
			Args:        []string{"milestone", "update", "bad", "--owner", "gitee", "--repo", "demo", "--title", "v2.0"},
			WantErrText: "invalid milestone number",
		},
		{
			Name:    "delete milestone [tc-008-1]",
			Args:    []string{"milestone", "delete", "2", "--owner", "gitee", "--repo", "demo"},
			Handler: cmdtest.StaticJSONHandler(http.MethodDelete, "/api/v5/repos/gitee/demo/milestones/2", http.StatusNoContent, ""),
			WantOut: []string{"Milestone #2 deleted successfully"},
		},
		{
			Name:        "delete rejects non-numeric milestone number [tc-008-2]",
			Args:        []string{"milestone", "delete", "bad", "--owner", "gitee", "--repo", "demo"},
			WantErrText: "invalid milestone number",
		},
		{
			Name:        "update fails when preload current milestone fails [tc-008-4]",
			Args:        []string{"milestone", "update", "99", "--owner", "gitee", "--repo", "demo", "--title", "v2.0"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusNotFound, `{"message":"not found"}`),
			WantErrText: "failed to load current milestone",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), []cobraadapter.Group{milestoneGroup}, cases)
}

func assertSurfaceOptionRequired(t *testing.T, frozen *surface.Surface, capabilityID, optionName string) {
	t.Helper()
	for _, descriptor := range frozen.CLICommands() {
		if descriptor.ID != capabilityID {
			continue
		}
		for _, opt := range descriptor.CLIOptions {
			if opt.Name == optionName {
				if !opt.Required {
					t.Fatalf("expected option %q on %s to be marked required", optionName, capabilityID)
				}
				return
			}
		}
		t.Fatalf("option %q not found on %s", optionName, capabilityID)
	}
	t.Fatalf("capability %q not found in surface", capabilityID)
}

func assertSurfaceOptionOptional(t *testing.T, frozen *surface.Surface, capabilityID, optionName string) {
	t.Helper()
	for _, descriptor := range frozen.CLICommands() {
		if descriptor.ID != capabilityID {
			continue
		}
		for _, opt := range descriptor.CLIOptions {
			if opt.Name == optionName {
				if opt.Required {
					t.Fatalf("expected option %q on %s to be optional", optionName, capabilityID)
				}
				return
			}
		}
		t.Fatalf("option %q not found on %s", optionName, capabilityID)
	}
	t.Fatalf("capability %q not found in surface", capabilityID)
}

func TestMilestoneOwnerRepoResolutionScopeAndProjection(t *testing.T) {
	t.Run("repo owner/repo format without -o hits target API", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/milestones" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, `[{"number":1,"state":"open","title":"v1.0","due_on":"2026-12-31"}]`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
		stdout, _, err := cmdtest.ExecuteCommand(root, "milestone", "list", "--repo", "gitee/demo")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "#1 [open] v1.0") {
			t.Fatalf("stdout = %q, want #1 [open] v1.0", stdout)
		}
	})

	t.Run("legacy -o owner -r repo remains compatible", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/milestones" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, `[{"number":1,"state":"open","title":"v1.0","due_on":"2026-12-31"}]`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
		stdout, _, err := cmdtest.ExecuteCommand(root, "milestone", "list", "-o", "gitee", "-r", "demo")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, "#1 [open] v1.0") {
			t.Fatalf("stdout = %q, want #1 [open] v1.0", stdout)
		}
	})

	t.Run("dry-run plan summary formats --repo owner/repo cleanly", func(t *testing.T) {
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
		stdout, _, err := cmdtest.ExecuteCommand(root, "milestone", "create", "--repo", "gitee/demo", "--title", "v1.0", "--due_on", "2026-12-31", "--dry-run")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(stdout, `Create milestone "v1.0" in gitee/demo`) {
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
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
		_, _, err := cmdtest.ExecuteCommand(root, "milestone", "create", "--title", "v1.0", "--due_on", "2026-12-31")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "repo is required") {
			t.Fatalf("expected repo is required error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if called {
			t.Fatal("expected zero HTTP requests when repo context is missing")
		}
	})

	t.Run("org repo scope blocks out-of-scope owner with zero HTTP calls", func(t *testing.T) {
		for _, args := range [][]string{
			{"milestone", "list", "-o", "alice", "-r", "demo"},
			{"milestone", "list", "--repo", "alice/demo"},
		} {
			t.Run(strings.Join(args, " "), func(t *testing.T) {
				called := false
				cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
					called = true
					return nil, nil
				})
				t.Setenv("GT_REPO_SCOPE_MODE", "org")
				t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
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
		body := `[{"number":1,"state":"open","title":"v1.0","due_on":"2026-12-31","html_url":"https://gitee.com/gitee/demo/milestones/1"}]`
		for _, formatArgs := range [][]string{{"--json"}, {"--format", "toon"}} {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, body), nil
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
			args := append([]string{"milestone", "list", "--repo", "gitee/demo", "--fields", "number,title"}, formatArgs...)
			stdout, _, err := cmdtest.ExecuteCommand(root, args...)
			if err != nil {
				t.Fatalf("Execute(%v) error: %v (%s)", args, err, cmdtest.RenderCLIError(err))
			}
			if !strings.Contains(stdout, "v1.0") || strings.Contains(stdout, "html_url") || strings.Contains(stdout, "2026-12-31") {
				t.Fatalf("unexpected projected stdout: %s", stdout)
			}
		}

		// 验证未知字段报错
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, body), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
		_, _, err := cmdtest.ExecuteCommand(root, "milestone", "list", "--repo", "gitee/demo", "--fields", "no_such_field", "--json")
		if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "available fields:") {
			t.Fatalf("expected unknown fields error, got %v (%s)", err, cmdtest.RenderCLIError(err))
		}

		// 验证空字段段零网络拒绝
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})
		_, root2 := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
		_, _, err = cmdtest.ExecuteCommand(root2, "milestone", "list", "--repo", "gitee/demo", "--fields", "number,,title")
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
				args:        []string{"milestone", "create", "-o", "alice", "-r", "gitee/demo", "--title", "v1.0", "--due_on", "2026-12-31", "--dry-run"},
				wantErrText: "conflicts with --repo",
			},
			{
				name:        "update orphan owner",
				args:        []string{"milestone", "update", "1", "-o", "alice", "--title", "v1.1", "--dry-run"},
				wantErrText: "--repo is required when --owner is specified",
			},
			{
				name:        "delete org scope violation",
				args:        []string{"milestone", "delete", "1", "--repo", "alice/demo", "--dry-run"},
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
				_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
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
			{args: []string{"milestone", "list", "--repo", "gitee/demo", "--page", "-1"}, wantErrText: "--page must be non-negative"},
			{args: []string{"milestone", "list", "--repo", "gitee/demo", "--per-page", "101"}, wantErrText: "--per-page must not exceed 100"},
		} {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				return nil, nil
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
			_, _, err := cmdtest.ExecuteCommand(root, tc.args...)
			if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), tc.wantErrText) {
				t.Fatalf("args %v: expected error %q, got %v (%s)", tc.args, tc.wantErrText, err, cmdtest.RenderCLIError(err))
			}
			if called {
				t.Fatalf("args %v: expected zero HTTP calls", tc.args)
			}
		}
	})

	t.Run("empty list JSON normalizes nil slice to empty array", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, `null`), nil
		})
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
		stdout, _, err := cmdtest.ExecuteCommand(root, "milestone", "list", "--repo", "gitee/demo", "--json")
		if err != nil {
			t.Fatalf("Execute() error: %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if strings.TrimSpace(stdout) != `{"milestones":[]}` {
			t.Fatalf("stdout = %q, want {\"milestones\":[]}", stdout)
		}
	})
}
