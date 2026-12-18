package release

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestReleaseSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"release"},
		Short:   "Manage releases",
		RunHelp: true,
	})
	cmd := cmdtest.FindSubcommand(t, root, "release")
	if cmd.Use != "release" {
		t.Errorf("expected use 'release', got %s", cmd.Use)
	}
	if len(cmd.Commands()) != 4 {
		t.Errorf("expected 4 subcommands, got %d", len(cmd.Commands()))
	}

	listCmd := cmdtest.FindSubcommand(t, root, "release", "list")
	if listCmd.Use != "list" {
		t.Errorf("expected use 'list', got %s", listCmd.Use)
	}
	cmdtest.AssertFlagsExist(t, listCmd, "repo")

	viewCmd := cmdtest.FindSubcommand(t, root, "release", "view")
	if viewCmd.Use != "view <tag>" {
		t.Errorf("expected use 'view <tag>', got %s", viewCmd.Use)
	}
	cmdtest.AssertFlagsExist(t, viewCmd, "repo")

	createCmd := cmdtest.FindSubcommand(t, root, "release", "create")
	if createCmd.Use != "create <tag>" {
		t.Errorf("expected use 'create <tag>', got %s", createCmd.Use)
	}
	cmdtest.AssertFlagsExist(t, createCmd, "repo", "name", "body", "target")

	deleteCmd := cmdtest.FindSubcommand(t, root, "release", "delete")
	if deleteCmd.Use != "delete <tag>" {
		t.Errorf("expected use 'delete <tag>', got %s", deleteCmd.Use)
	}
	cmdtest.AssertFlagsExist(t, deleteCmd, "repo")
}

func TestReleaseWorkflowContracts(t *testing.T) {
	releaseGroup := cobraadapter.Group{
		Path:    []string{"release"},
		Short:   "Manage releases",
		RunHelp: true,
	}

	t.Run("release list view create and delete [tc-006-11]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		t.Run("list_text", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/releases" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"tag_name":"v1.0.0","name":"Release 1.0","created_at":"2026-01-01T00:00:00Z"}]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "release", "list", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("release list error = %v", err)
			}
			if strings.TrimSpace(stdout) != "v1.0.0 - Release 1.0 (2026-01-01T00:00:00Z)" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("list_empty", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "release", "list", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("release list empty error = %v", err)
			}
			if stdout != "" {
				t.Fatalf("expected empty stdout for empty release list, got %q", stdout)
			}
		})

		t.Run("view", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/releases/tags/v1.0.0" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":99,"tag_name":"v1.0.0","name":"Release 1.0","target_commitish":"main","prerelease":false,"body":"Release notes"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "release", "view", "v1.0.0", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("release view error = %v", err)
			}
			for _, want := range []string{"Tag: v1.0.0", "Name: Release 1.0", "Target: main", "Prerelease: false", "Release notes"} {
				if !strings.Contains(stdout, want) {
					t.Fatalf("stdout missing %q:\n%s", want, stdout)
				}
			}
		})

		t.Run("create_defaults", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/releases" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, _ := io.ReadAll(req.Body)
				var payload map[string]any
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["tag_name"] != "v1.1.0" || payload["name"] != "v1.1.0" || payload["target_commitish"] != "main" || payload["body"] != "Notes" {
					t.Fatalf("unexpected create payload: %+v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":100,"tag_name":"v1.1.0"}`), nil
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "release", "create", "v1.1.0", "--repo", "gitee/demo", "--body", "Notes")
			if err != nil {
				t.Fatalf("release create error = %v", err)
			}
			if strings.TrimSpace(stdout) != "Created release: v1.1.0" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})

		t.Run("delete", func(t *testing.T) {
			var calls []string
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				calls = append(calls, req.Method+" "+req.URL.Path)
				switch req.Method + " " + req.URL.Path {
				case "GET /api/v5/repos/gitee/demo/releases/tags/v1.0.0":
					return cmdtest.JSONResponse(http.StatusOK, `{"id":99,"tag_name":"v1.0.0"}`), nil
				case "DELETE /api/v5/repos/gitee/demo/releases/99":
					return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
				default:
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
					return nil, nil
				}
			})

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			stdout, _, err := cmdtest.ExecuteCommand(root, "release", "delete", "v1.0.0", "--repo", "gitee/demo")
			if err != nil {
				t.Fatalf("release delete error = %v", err)
			}
			if len(calls) != 2 || calls[0] != "GET /api/v5/repos/gitee/demo/releases/tags/v1.0.0" || calls[1] != "DELETE /api/v5/repos/gitee/demo/releases/99" {
				t.Fatalf("calls = %v, want GET tag then DELETE id", calls)
			}
			if strings.TrimSpace(stdout) != "Deleted release: v1.0.0" {
				t.Fatalf("unexpected stdout: %q", stdout)
			}
		})
	})
}
