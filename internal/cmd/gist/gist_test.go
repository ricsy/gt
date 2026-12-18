package gist

import (
	"net/http"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var gistTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Manage gists", "gist"),
	cmdtest.NewGroup("Manage gist comments", "gist", "comment"),
}

func TestGistSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), gistTestGroups...)

	gistNode := cmdtest.FindSubcommand(t, root, "gist")
	if len(gistNode.Commands()) != 12 {
		t.Errorf("expected 12 gist subcommands, got %d", len(gistNode.Commands()))
	}

	commentNode := cmdtest.FindSubcommand(t, root, "gist", "comment")
	if len(commentNode.Commands()) != 5 {
		t.Errorf("expected 5 gist comment subcommands, got %d", len(commentNode.Commands()))
	}

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "list"), "since")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "starred"), "since")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "create"), "description", "public", "files")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "update"), "description", "files")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "comment", "create"), "body")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "comment", "update"), "body")
}

func TestParseGistFiles(t *testing.T) {
	files, err := parseGistFiles(`{"smoke.txt":{"content":"hello"}}`)
	if err != nil {
		t.Fatalf("parseGistFiles() returned error: %v", err)
	}

	if files["smoke.txt"]["content"] != "hello" {
		t.Fatalf("files[smoke.txt][content] = %q, want %q", files["smoke.txt"]["content"], "hello")
	}
}

func TestParseGistFilesRejectsEmptyObject(t *testing.T) {
	_, err := parseGistFiles(`{}`)
	if err == nil {
		t.Fatal("parseGistFiles() error = nil, want non-nil")
	}
}

func TestGistExecutionContracts(t *testing.T) {
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "gist list with since [tc-009-1]",
			Args:    []string{"gist", "list", "--since", "2026-01-01T00:00:00Z"},
			Handler: cmdtest.QueryJSONHandler(t, http.MethodGet, "/api/v5/gists", map[string]string{"since": "2026-01-01T00:00:00Z"}, http.StatusOK, `[{"id":"g1","description":"demo gist"}]`),
			WantOut: []string{"g1 [demo gist]"},
		},
		{
			Name:    "gist starred empty [tc-009-3]",
			Args:    []string{"gist", "starred"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/gists/starred", http.StatusOK, `[]`),
			WantOut: []string{"No starred gists found"},
		},
		{
			Name:    "gist view [tc-009-1]",
			Args:    []string{"gist", "view", "g1"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/gists/g1", http.StatusOK, `{"id":"g1","description":"demo","public":true,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-02T00:00:00Z","url":"https://gitee.com/gists/g1"}`),
			WantOut: []string{"ID: g1", "Description: demo", "Public: true", "URL: https://gitee.com/gists/g1"},
		},
		{
			Name: "gist create [tc-009-1]",
			Args: []string{"gist", "create", "--description", "hello", "--public", "--files", `{"a.txt":{"content":"hi"}}`},
			Handler: func(req *http.Request) (*http.Response, error) {
				cmdtest.AssertRequest(t, req, http.MethodPost, "/api/v5/gists")
				payload := cmdtest.DecodeJSONBody(t, req)
				if payload["description"] != "hello" || payload["public"] != true {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":"g3"}`), nil
			},
			WantOut: []string{"Gist created: g3"},
		},
		{
			Name:        "gist create rejects invalid files JSON [tc-009-2]",
			Args:        []string{"gist", "create", "--description", "bad", "--files", "{invalid"},
			WantErrText: "invalid --files JSON",
		},
		{
			Name:    "gist update [tc-009-1]",
			Args:    []string{"gist", "update", "g3", "--description", "new", "--files", `{"a.txt":{"content":"v2"}}`},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPatch, "/api/v5/gists/g3", http.StatusOK, `{"id":"g3"}`),
			WantOut: []string{"Gist updated: g3"},
		},
		{
			Name:        "gist update rejects empty files JSON [tc-009-2]",
			Args:        []string{"gist", "update", "g3", "--files", `{}`},
			WantErrText: "at least one file is required",
		},
		{
			Name:    "gist delete [tc-009-1]",
			Args:    []string{"gist", "delete", "g3"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodDelete, "/api/v5/gists/g3", http.StatusNoContent, ""),
			WantOut: []string{"Gist g3 deleted"},
		},
		{
			Name:    "gist star [tc-009-1]",
			Args:    []string{"gist", "star", "g3"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPut, "/api/v5/gists/g3/star", http.StatusNoContent, ""),
			WantOut: []string{"Gist g3 starred"},
		},
		{
			Name:    "gist unstar [tc-009-1]",
			Args:    []string{"gist", "unstar", "g3"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodDelete, "/api/v5/gists/g3/star", http.StatusNoContent, ""),
			WantOut: []string{"Gist g3 unstarred"},
		},
		{
			Name:    "gist fork [tc-009-1]",
			Args:    []string{"gist", "fork", "g3"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPost, "/api/v5/gists/g3/forks", http.StatusCreated, `{"id":"g4"}`),
			WantOut: []string{"Gist forked: g4"},
		},
		{
			Name:    "gist forks list [tc-009-1]",
			Args:    []string{"gist", "forks", "g3"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/gists/g3/forks", http.StatusOK, `[{"id":"g4","description":"forked"}]`),
			WantOut: []string{"g4 [forked]"},
		},
		{
			Name:    "gist commits with history [tc-009-1]",
			Args:    []string{"gist", "commits", "g3"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/gists/g3/commits", http.StatusOK, `{"id":"g3","history":[{"version":"v1"}]}`),
			WantOut: []string{"v1"},
		},
		{
			Name:    "gist commits empty history [tc-009-3]",
			Args:    []string{"gist", "commits", "g3"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `{"id":"g3"}`),
			WantOut: []string{"No commits found"},
		},
		{
			Name:    "gist comment list [tc-009-1]",
			Args:    []string{"gist", "comment", "list", "g3"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/gists/g3/comments", http.StatusOK, `[{"id":5,"body":"nice"}]`),
			WantOut: []string{"5: nice"},
		},
		{
			Name:    "gist comment list empty [tc-009-3]",
			Args:    []string{"gist", "comment", "list", "g3"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `[]`),
			WantOut: []string{"No comments found"},
		},
		{
			Name:    "gist comment view [tc-009-1]",
			Args:    []string{"gist", "comment", "view", "g3", "5"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/gists/g3/comments/5", http.StatusOK, `{"id":5,"body":"nice","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-02T00:00:00Z"}`),
			WantOut: []string{"ID: 5", "Body: nice"},
		},
		{
			Name:        "gist comment view rejects non-numeric comment ID [tc-009-2]",
			Args:        []string{"gist", "comment", "view", "g3", "abc"},
			WantErrText: "comment ID",
		},
		{
			Name:    "gist comment create [tc-009-1]",
			Args:    []string{"gist", "comment", "create", "g3", "--body", "hi"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPost, "/api/v5/gists/g3/comments", http.StatusCreated, `{"id":6,"body":"hi"}`),
			WantOut: []string{"Comment created: 6"},
		},
		{
			Name:    "gist comment update [tc-009-1]",
			Args:    []string{"gist", "comment", "update", "g3", "6", "--body", "edited"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodPatch, "/api/v5/gists/g3/comments/6", http.StatusOK, `{"id":6,"body":"edited"}`),
			WantOut: []string{"Comment updated: 6"},
		},
		{
			Name:        "gist comment update rejects non-numeric comment ID [tc-009-2]",
			Args:        []string{"gist", "comment", "update", "g3", "bad", "--body", "edited"},
			WantErrText: "comment ID",
		},
		{
			Name:    "gist comment delete [tc-009-1]",
			Args:    []string{"gist", "comment", "delete", "g3", "6"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodDelete, "/api/v5/gists/g3/comments/6", http.StatusNoContent, ""),
			WantOut: []string{"Comment 6 deleted"},
		},
		{
			Name:        "gist comment delete rejects non-numeric comment ID [tc-009-2]",
			Args:        []string{"gist", "comment", "delete", "g3", "bad"},
			WantErrText: "comment ID",
		},
		{
			Name:        "gist API error propagates [tc-009-4]",
			Args:        []string{"gist", "view", "missing"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusNotFound, `{"message":"not found"}`),
			WantErrText: "failed to get gist",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), gistTestGroups, cases)
}
