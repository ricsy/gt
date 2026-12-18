package check

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func buildCheckTestRoot(t *testing.T) cobraadapter.Group {
	t.Helper()
	return cobraadapter.Group{
		Path:    []string{"check"},
		Short:   "Manage check runs",
		RunHelp: true,
	}
}

func TestCheckSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), buildCheckTestRoot(t))
	checkNode := cmdtest.FindSubcommand(t, root, "check")
	expected := map[string][]string{
		"create":      {"owner", "repo", "name", "head_sha", "details_url", "status", "output_title", "output_summary", "output_text"},
		"view":        {"owner", "repo"},
		"update":      {"owner", "repo", "details_url", "status", "started_at", "conclusion", "completed_at", "output_title", "output_summary", "output_text"},
		"annotations": {"owner", "repo", "page", "per-page"},
		"commits":     {"owner", "repo", "page", "per-page"},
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
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantCalled  bool
		wantOut     []string
		wantErrText string
	}{
		{
			name:       "create check run [tc-008-1]",
			args:       []string{"check", "create", "--owner", "gitee", "--repo", "demo", "--name", "ci", "--head_sha", "abc123", "--details_url", "https://example.com/ci", "--status", "in_progress", "--output_title", "Build", "--output_summary", "Running", "--output_text", "Logs"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/check-runs" {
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
				if payload["name"] != "ci" || payload["head_sha"] != "abc123" || payload["output[title]"] != "Build" || payload["output[summary]"] != "Running" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":101,"name":"ci","status":"in_progress","head_sha":"abc123"}`), nil
			},
			wantOut: []string{"Check run created successfully: #101 ci"},
		},
		{
			name:       "view check run with output [tc-008-1]",
			args:       []string{"check", "view", "101", "--owner", "gitee", "--repo", "demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/check-runs/101" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":101,"name":"ci","status":"completed","conclusion":"success","head_sha":"abc123","output":{"title":"Build","summary":"All passed"}}`), nil
			},
			wantOut: []string{"#101 ci", "Status: completed | Conclusion: success", "Head SHA: abc123", "--- Output ---", "All passed"},
		},
		{
			name:        "view rejects non-numeric check run ID [tc-008-2]",
			args:        []string{"check", "view", "not-a-number", "--owner", "gitee", "--repo", "demo"},
			wantCalled:  false,
			wantErrText: "invalid check run ID",
		},
		{
			name:       "update check run [tc-008-1]",
			args:       []string{"check", "update", "101", "--owner", "gitee", "--repo", "demo", "--status", "completed", "--conclusion", "success", "--started_at", "2026-01-01T00:00:00Z", "--completed_at", "2026-01-01T00:01:00Z", "--output_title", "Done", "--output_summary", "Green"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/repos/gitee/demo/check-runs/101" {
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
				if payload["status"] != "completed" || payload["conclusion"] != "success" || payload["output[summary]"] != "Green" {
					t.Fatalf("unexpected payload: %v", payload)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":101,"name":"ci","status":"completed","conclusion":"success"}`), nil
			},
			wantOut: []string{"Check run #101 updated successfully"},
		},
		{
			name:        "update rejects non-numeric check run ID [tc-008-2]",
			args:        []string{"check", "update", "abc", "--owner", "gitee", "--repo", "demo", "--status", "completed"},
			wantCalled:  false,
			wantErrText: "invalid check run ID",
		},
		{
			name:       "annotations list with pagination [tc-008-1]",
			args:       []string{"check", "annotations", "101", "--owner", "gitee", "--repo", "demo", "--page", "2", "--per-page", "10"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/check-runs/101/annotations" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if q := req.URL.Query(); q.Get("page") != "2" || q.Get("per_page") != "10" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"path":"main.go","start_line":10,"end_line":12,"annotation_level":"warning","message":"unused var"}]`), nil
			},
			wantOut: []string{"[warning] main.go:10-12 unused var"},
		},
		{
			name:       "annotations empty list renders fallback [tc-008-3]",
			args:       []string{"check", "annotations", "101", "--owner", "gitee", "--repo", "demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No annotations found"},
		},
		{
			name:        "annotations rejects non-numeric ID [tc-008-2]",
			args:        []string{"check", "annotations", "bad", "--owner", "gitee", "--repo", "demo"},
			wantCalled:  false,
			wantErrText: "invalid check run ID",
		},
		{
			name:       "commits list check runs [tc-008-1]",
			args:       []string{"check", "commits", "abc123", "--owner", "gitee", "--repo", "demo", "--page", "1", "--per-page", "5"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/commits/abc123/check-runs" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				if q := req.URL.Query(); q.Get("page") != "1" || q.Get("per_page") != "5" {
					t.Fatalf("unexpected query: %s", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"total_count":1,"check_runs":[{"id":101,"name":"ci","status":"completed","head_sha":"abc123"}]}`), nil
			},
			wantOut: []string{"#101 [completed] ci (abc123)"},
		},
		{
			name:       "commits empty check runs renders fallback [tc-008-3]",
			args:       []string{"check", "commits", "abc123", "--owner", "gitee", "--repo", "demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `{"total_count":0,"check_runs":[]}`), nil
			},
			wantOut: []string{"No check runs found"},
		},
		{
			name:       "API error propagates wrapped failure [tc-008-4]",
			args:       []string{"check", "view", "101", "--owner", "gitee", "--repo", "demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusNotFound, `{"message":"not found"}`), nil
			},
			wantErrText: "failed to get check run",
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
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), buildCheckTestRoot(t))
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
