package label

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func labelGroups() []cobraadapter.Group {
	return []cobraadapter.Group{
		{Path: []string{"label"}, Short: "Manage labels", RunHelp: true},
		{Path: []string{"label", "issue"}, Short: "Manage issue labels", RunHelp: true},
		{Path: []string{"label", "project"}, Short: "Manage project labels", RunHelp: true},
		{Path: []string{"label", "enterprise"}, Short: "Manage enterprise labels", RunHelp: true},
	}
}

func TestLabelSurfaceCommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), labelGroups()...)

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "list"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "view"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "create"), "owner", "repo", "name", "color")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "update"), "owner", "repo", "new-name", "new-color")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "delete"), "owner", "repo")

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "list"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "add"), "owner", "repo", "names")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "replace"), "owner", "repo", "names")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "remove-all"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "remove"), "owner", "repo")

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "project", "list"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "project", "add"), "owner", "repo", "names")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "project", "replace"), "owner", "repo", "names")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "project", "remove"), "owner", "repo", "names")

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "enterprise", "list"), "enterprise")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "enterprise", "view"), "enterprise")
}

func TestSplitLabelNames(t *testing.T) {
	got := splitLabelNames([]string{"bug, enhancement", " ", "docs,"})
	want := []string{"bug", "enhancement", "docs"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitLabelNames() = %v, want %v", got, want)
	}
}

func TestLabelExecutionContracts(t *testing.T) {
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantOut     []string
		wantErrText string
	}{
		{
			name: "repo label list [tc-008-1]",
			args: []string{"label", "list", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":1,"name":"bug","color":"ff0000"}]`), nil
			},
			wantOut: []string{"bug [ff0000]"},
		},
		{
			name: "repo label list empty [tc-008-3]",
			args: []string{"label", "list", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No labels found"},
		},
		{
			name: "repo label view [tc-008-1]",
			args: []string{"label", "view", "bug", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/labels/bug" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":1,"name":"bug","color":"ff0000","url":"https://gitee.com/gitee/demo/labels/bug"}`), nil
			},
			wantOut: []string{"Name: bug", "Color: ff0000", "ID: 1", "URL: https://gitee.com/gitee/demo/labels/bug"},
		},
		{
			name: "repo label create [tc-008-1]",
			args: []string{"label", "create", "--owner", "gitee", "--repo", "demo", "--name", "bug", "--color", "ff0000"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `{"id":1,"name":"bug","color":"ff0000"}`), nil
			},
			wantOut: []string{"Label created: bug [ff0000]"},
		},
		{
			name: "repo label update [tc-008-1]",
			args: []string{"label", "update", "bug", "--owner", "gitee", "--repo", "demo", "--new-name", "feature", "--new-color", "00ff00"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPatch || req.URL.Path != "/api/v5/repos/gitee/demo/labels/bug" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":1,"name":"feature","color":"00ff00"}`), nil
			},
			wantOut: []string{"Label updated: feature [00ff00]"},
		},
		{
			name: "repo label delete [tc-008-1]",
			args: []string{"label", "delete", "bug", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/repos/gitee/demo/labels/bug" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Label bug deleted"},
		},
		{
			name: "issue label list [tc-008-1]",
			args: []string{"label", "issue", "list", "I123", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/issues/I123/labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":2,"name":"docs","color":"0000ff"}]`), nil
			},
			wantOut: []string{"docs [0000ff]"},
		},
		{
			name: "issue label add splits comma-separated names [tc-008-3]",
			args: []string{"label", "issue", "add", "I123", "--owner", "gitee", "--repo", "demo", "--names", "bug,docs"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/issues/I123/labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				raw, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("read body: %v", err)
				}
				var names []string
				if err := json.Unmarshal(raw, &names); err != nil {
					t.Fatalf("unmarshal body: %v", err)
				}
				if !reflect.DeepEqual(names, []string{"bug", "docs"}) {
					t.Fatalf("names = %v, want [bug docs]", names)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `[{"name":"bug"},{"name":"docs"}]`), nil
			},
			wantOut: []string{"Labels added:", "bug", "docs"},
		},
		{
			name: "issue label replace [tc-008-1]",
			args: []string{"label", "issue", "replace", "I123", "--owner", "gitee", "--repo", "demo", "--names", "feature"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/repos/gitee/demo/issues/I123/labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"name":"feature"}]`), nil
			},
			wantOut: []string{"Labels replaced:", "feature"},
		},
		{
			name: "issue label remove-all [tc-008-1]",
			args: []string{"label", "issue", "remove-all", "I123", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/repos/gitee/demo/issues/I123/labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"All labels removed from issue #I123"},
		},
		{
			name: "issue label remove single [tc-008-1]",
			args: []string{"label", "issue", "remove", "I123", "bug", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/repos/gitee/demo/issues/I123/labels/bug" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Label 'bug' removed from issue #I123"},
		},
		{
			name: "project label list [tc-008-1]",
			args: []string{"label", "project", "list", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/project_labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":10,"name":"backend"}]`), nil
			},
			wantOut: []string{"backend (id: 10)"},
		},
		{
			name: "project label list empty [tc-008-3]",
			args: []string{"label", "project", "list", "--owner", "gitee", "--repo", "demo"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No project labels found"},
		},
		{
			name: "project label add [tc-008-1]",
			args: []string{"label", "project", "add", "--owner", "gitee", "--repo", "demo", "--names", "backend"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.Path != "/api/v5/repos/gitee/demo/project_labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusCreated, `[{"id":10,"name":"backend"}]`), nil
			},
			wantOut: []string{"Labels added:", "backend (id: 10)"},
		},
		{
			name: "project label replace [tc-008-1]",
			args: []string{"label", "project", "replace", "--owner", "gitee", "--repo", "demo", "--names", "api"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/repos/gitee/demo/project_labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":11,"name":"api"}]`), nil
			},
			wantOut: []string{"Labels replaced:", "api (id: 11)"},
		},
		{
			name: "project label remove [tc-008-1]",
			args: []string{"label", "project", "remove", "--owner", "gitee", "--repo", "demo", "--names", "api"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/repos/gitee/demo/project_labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Labels removed"},
		},
		{
			name: "enterprise label list [tc-008-1]",
			args: []string{"label", "enterprise", "list", "--enterprise", "gitee"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/enterprises/gitee/labels" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":20,"name":"security","color":"112233"}]`), nil
			},
			wantOut: []string{"security [112233]"},
		},
		{
			name: "enterprise label view [tc-008-1]",
			args: []string{"label", "enterprise", "view", "security", "--enterprise", "gitee"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/enterprises/gitee/labels/security" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"id":20,"name":"security","color":"112233"}`), nil
			},
			wantOut: []string{"Name: security", "Color: 112233", "ID: 20"},
		},
		{
			name: "API error propagates [tc-008-4]",
			args: []string{"label", "enterprise", "list", "--enterprise", "gitee"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusForbidden, `{"message":"forbidden"}`), nil
			},
			wantErrText: "failed to list enterprise labels",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, tc.handler)
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), labelGroups()...)
			stdout, _, err := cmdtest.ExecuteCommand(root, tc.args...)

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
