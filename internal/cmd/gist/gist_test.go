package gist

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func gistGroups() []cobraadapter.Group {
	return []cobraadapter.Group{
		{Path: []string{"gist"}, Short: "Manage gists", RunHelp: true},
		{Path: []string{"gist", "comment"}, Short: "Manage gist comments", RunHelp: true},
	}
}

func TestGistSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), gistGroups()...)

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
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantCalled  bool
		wantOut     []string
		wantErrText string
	}{
		{
			name:       "gist list with since [tc-009-1]",
			args:       []string{"gist", "list", "--since", "2026-01-01T00:00:00Z"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/gists" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if req.URL.Query().Get("since") != "2026-01-01T00:00:00Z" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":"g1","description":"demo gist"}]`), nil
			},
			wantOut: []string{"g1 [demo gist]"},
		},
		{
			name:       "gist starred empty [tc-009-3]",
			args:       []string{"gist", "starred"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/gists/starred" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No starred gists found"},
		},
		{
			name:       "gist view [tc-009-1]",
			args:       []string{"gist", "view", "g1"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/gists/g1" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":"g1","description":"demo","public":true,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-02T00:00:00Z","url":"https://gitee.com/gists/g1"}`), nil
			},
			wantOut: []string{"ID: g1", "Description: demo", "Public: true", "URL: https://gitee.com/gists/g1"},
		},
		{
			name:       "gist create [tc-009-1]",
			args:       []string{"gist", "create", "--description", "hello", "--public", "--files", `{"a.txt":{"content":"hi"}}`},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/gists" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("read body: %v", err)
				}
				var payload map[string]any
				if err := json.Unmarshal(raw, &payload); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if payload["description"] != "hello" || payload["public"] != true {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":"g3"}`), nil
			},
			wantOut: []string{"Gist created: g3"},
		},
		{
			name:        "gist create rejects invalid files JSON [tc-009-2]",
			args:        []string{"gist", "create", "--description", "bad", "--files", "{invalid"},
			wantCalled:  false,
			wantErrText: "invalid --files JSON",
		},
		{
			name:       "gist update [tc-009-1]",
			args:       []string{"gist", "update", "g3", "--description", "new", "--files", `{"a.txt":{"content":"v2"}}`},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/gists/g3" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":"g3"}`), nil
			},
			wantOut: []string{"Gist updated: g3"},
		},
		{
			name:        "gist update rejects empty files JSON [tc-009-2]",
			args:        []string{"gist", "update", "g3", "--files", `{}`},
			wantCalled:  false,
			wantErrText: "at least one file is required",
		},
		{
			name:       "gist delete [tc-009-1]",
			args:       []string{"gist", "delete", "g3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/gists/g3" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Gist g3 deleted"},
		},
		{
			name:       "gist star [tc-009-1]",
			args:       []string{"gist", "star", "g3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/gists/g3/star" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Gist g3 starred"},
		},
		{
			name:       "gist unstar [tc-009-1]",
			args:       []string{"gist", "unstar", "g3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/gists/g3/star" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Gist g3 unstarred"},
		},
		{
			name:       "gist fork [tc-009-1]",
			args:       []string{"gist", "fork", "g3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/gists/g3/forks" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":"g4"}`), nil
			},
			wantOut: []string{"Gist forked: g4"},
		},
		{
			name:       "gist forks list [tc-009-1]",
			args:       []string{"gist", "forks", "g3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/gists/g3/forks" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":"g4","description":"forked"}]`), nil
			},
			wantOut: []string{"g4 [forked]"},
		},
		{
			name:       "gist commits with history [tc-009-1]",
			args:       []string{"gist", "commits", "g3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/gists/g3/commits" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":"g3","history":[{"version":"v1"}]}`), nil
			},
			wantOut: []string{"v1"},
		},
		{
			name:       "gist commits empty history [tc-009-3]",
			args:       []string{"gist", "commits", "g3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `{"id":"g3"}`), nil
			},
			wantOut: []string{"No commits found"},
		},
		{
			name:       "gist comment list [tc-009-1]",
			args:       []string{"gist", "comment", "list", "g3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/gists/g3/comments" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":5,"body":"nice"}]`), nil
			},
			wantOut: []string{"5: nice"},
		},
		{
			name:       "gist comment list empty [tc-009-3]",
			args:       []string{"gist", "comment", "list", "g3"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No comments found"},
		},
		{
			name:       "gist comment view [tc-009-1]",
			args:       []string{"gist", "comment", "view", "g3", "5"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/gists/g3/comments/5" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":5,"body":"nice","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-02T00:00:00Z"}`), nil
			},
			wantOut: []string{"ID: 5", "Body: nice"},
		},
		{
			name:        "gist comment view rejects non-numeric comment ID [tc-009-2]",
			args:        []string{"gist", "comment", "view", "g3", "abc"},
			wantCalled:  false,
			wantErrText: "comment ID",
		},
		{
			name:       "gist comment create [tc-009-1]",
			args:       []string{"gist", "comment", "create", "g3", "--body", "hi"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/gists/g3/comments" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":6,"body":"hi"}`), nil
			},
			wantOut: []string{"Comment created: 6"},
		},
		{
			name:       "gist comment update [tc-009-1]",
			args:       []string{"gist", "comment", "update", "g3", "6", "--body", "edited"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/gists/g3/comments/6" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":6,"body":"edited"}`), nil
			},
			wantOut: []string{"Comment updated: 6"},
		},
		{
			name:        "gist comment update rejects non-numeric comment ID [tc-009-2]",
			args:        []string{"gist", "comment", "update", "g3", "bad", "--body", "edited"},
			wantCalled:  false,
			wantErrText: "comment ID",
		},
		{
			name:       "gist comment delete [tc-009-1]",
			args:       []string{"gist", "comment", "delete", "g3", "6"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/gists/g3/comments/6" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Comment 6 deleted"},
		},
		{
			name:        "gist comment delete rejects non-numeric comment ID [tc-009-2]",
			args:        []string{"gist", "comment", "delete", "g3", "bad"},
			wantCalled:  false,
			wantErrText: "comment ID",
		},
		{
			name:       "gist API error propagates [tc-009-4]",
			args:       []string{"gist", "view", "missing"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusNotFound, `{"message":"not found"}`), nil
			},
			wantErrText: "failed to get gist",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				if tc.handler == nil {
					t.Fatalf("unexpected HTTP call: %s %s", req.Method, req.URL.Path)
				}
				return tc.handler(req)
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), gistGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, tc.args...)

			if called != tc.wantCalled {
				t.Fatalf("http called = %v, want %v", called, tc.wantCalled)
			}
			if tc.wantErrText != "" {
				if err == nil {
					t.Fatalf("Execute() error = nil, want %q", tc.wantErrText)
				}
				if rendered := cmdtest.RenderCLIError(err); !strings.Contains(rendered, tc.wantErrText) {
					t.Fatalf("Execute() error = %q, want substring %q", rendered, tc.wantErrText)
				}
				return
			}
			if err != nil {
				t.Fatalf("Execute() unexpected error: %v (%s)", err, cmdtest.RenderCLIError(err))
			}
			for _, sub := range tc.wantOut {
				if !strings.Contains(stdout, sub) {
					t.Fatalf("stdout = %q, want substring %q", stdout, sub)
				}
			}
		})
	}
}
