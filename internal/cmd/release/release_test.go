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
	cmdtest.AssertFlagsExist(t, listCmd, "repo", "page", "per-page", "fields", "full", "compact")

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

		t.Run("list_pagination_summary_and_projection", func(t *testing.T) {
			const fullReleasePayload = `[{
				"id": 501,
				"tag_name": "v2.0.0",
				"name": "Release 2.0",
				"body": "Long changelog body omitted in default release summary output to reduce token usage.",
				"prerelease": false,
				"target_commitish": "main",
				"created_at": "2026-02-01T00:00:00Z",
				"assets": [{"name":"gt_linux.tar.gz","browser_download_url":"https://gitee.com/gitee/demo/releases/download/v2.0.0/gt_linux.tar.gz"}]
			}]`
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				q := req.URL.Query()
				if q.Get("page") != "2" || q.Get("per_page") != "1" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, fullReleasePayload), nil
			})

			_, rootSummary := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			summaryOut, _, err := cmdtest.ExecuteCommand(rootSummary, "release", "list", "--repo", "gitee/demo", "--page", "2", "--per-page", "1", "--json")
			if err != nil {
				t.Fatalf("release list --json error = %v", err)
			}

			_, rootFull := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			fullOut, _, err := cmdtest.ExecuteCommand(rootFull, "release", "list", "--repo", "gitee/demo", "--page", "2", "--per-page", "1", "--full", "--json")
			if err != nil {
				t.Fatalf("release list --full --json error = %v", err)
			}

			if len(summaryOut) >= len(fullOut) {
				t.Fatalf("expected summary JSON (%d bytes) smaller than --full (%d bytes)", len(summaryOut), len(fullOut))
			}
			var summaryEnv struct {
				Items []struct {
					AssetCount int `json:"asset_count"`
				} `json:"items"`
				Count    int  `json:"count"`
				Page     int  `json:"page"`
				PerPage  int  `json:"per_page"`
				HasMore  bool `json:"has_more"`
				NextPage int  `json:"next_page"`
			}
			if err := json.Unmarshal([]byte(summaryOut), &summaryEnv); err != nil {
				t.Fatalf("unmarshal summary output: %v\nraw: %s", err, summaryOut)
			}
			if summaryEnv.Count != 1 || summaryEnv.Page != 2 || summaryEnv.PerPage != 1 || !summaryEnv.HasMore || summaryEnv.NextPage != 3 || len(summaryEnv.Items) != 1 || summaryEnv.Items[0].AssetCount != 1 {
				t.Fatalf("unexpected summary JSON: %+v (raw: %s)", summaryEnv, summaryOut)
			}

			_, rootCompact := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			compactOut, _, err := cmdtest.ExecuteCommand(rootCompact, "release", "list", "--repo", "gitee/demo", "--page", "2", "--per-page", "1", "--compact", "--json")
			if err != nil {
				t.Fatalf("release list --compact --json error = %v", err)
			}
			if strings.Contains(compactOut, "target_commitish") {
				t.Fatalf("expected --compact to omit target_commitish: %s", compactOut)
			}

			_, rootFields := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			fieldsOut, _, err := cmdtest.ExecuteCommand(rootFields, "release", "list", "--repo", "gitee/demo", "--page", "2", "--per-page", "1", "--fields", "tag_name,name", "--json")
			if err != nil {
				t.Fatalf("release list --fields error = %v", err)
			}
			var projected struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal([]byte(fieldsOut), &projected); err != nil {
				t.Fatalf("unmarshal projected: %v", err)
			}
			if len(projected.Items) != 1 || len(projected.Items[0]) != 2 || projected.Items[0]["tag_name"] != "v2.0.0" {
				t.Fatalf("unexpected projected payload: %+v", projected)
			}

			_, rootConflict := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			if _, _, err := cmdtest.ExecuteCommand(rootConflict, "release", "list", "--repo", "gitee/demo", "--full", "--compact"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "--full conflicts with --compact") {
				t.Fatalf("expected --full/--compact conflict error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
			}

			// --fields id 在 text 模式保持完整可读输出，并验证大整数精度与 TOON 对齐
			const bigRelPayload = `[
				{"id":9007199254740993,"tag_name":"v2.0.0","name":"Release 2.0","target_commitish":"main","created_at":"2026-02-01T00:00:00Z"},
				{"id":9007199254740994,"tag_name":"v2.0.1","name":"Release 2.0.1","created_at":"2026-02-02T00:00:00Z"}
			]`
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, bigRelPayload), nil
			})
			_, rootText := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			textOut, _, err := cmdtest.ExecuteCommand(rootText, "release", "list", "--repo", "gitee/demo", "--fields", "id")
			if err != nil {
				t.Fatalf("release list text with --fields id error = %v", err)
			}
			if !strings.Contains(textOut, "v2.0.0 - Release 2.0 (2026-02-01T00:00:00Z)") {
				t.Fatalf("expected full text output even with --fields id, got:\n%s", textOut)
			}
			_, rootBigID := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			bigIDOut, _, err := cmdtest.ExecuteCommand(rootBigID, "release", "list", "--repo", "gitee/demo", "--fields", "id", "--json")
			if err != nil {
				t.Fatalf("release list --fields id --json error = %v", err)
			}
			if !strings.Contains(bigIDOut, "9007199254740993") {
				t.Fatalf("expected exact int64 > 2^53, got:\n%s", bigIDOut)
			}
			_, rootToon := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
			toonOut, _, err := cmdtest.ExecuteCommand(rootToon, "release", "list", "--repo", "gitee/demo", "--fields", "tag_name,target_commitish", "--format", "toon")
			if err != nil {
				t.Fatalf("release list --format toon error = %v (%s)", err, cmdtest.RenderCLIError(err))
			}
			if !strings.Contains(toonOut, "v2.0.0") || !strings.Contains(toonOut, "null") {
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
				{args: []string{"release", "list", "--repo", "gitee/demo", "--page", "-1"}, want: "--page must be non-negative"},
				{args: []string{"release", "list", "--repo", "gitee/demo", "--per-page", "101"}, want: "--per-page must not exceed 100"},
			} {
				_, rootBad := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), releaseGroup)
				_, _, err := cmdtest.ExecuteCommand(rootBad, tc.args...)
				if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, tc.want) {
					t.Fatalf("%v error = %q, want %q", tc.args, rendered, tc.want)
				}
			}
			if called {
				t.Fatal("pagination validation errors must not issue HTTP calls")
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
