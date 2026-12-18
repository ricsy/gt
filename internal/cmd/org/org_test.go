package org

import (
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func orgGroup() cobraadapter.Group {
	return cobraadapter.Group{
		Path:    []string{"org"},
		Short:   "Manage organizations",
		RunHelp: true,
	}
}

func TestOrgSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), orgGroup())

	orgCmd := cmdtest.FindSubcommand(t, root, "org")
	if orgCmd.Name() != "org" {
		t.Errorf("expected name 'org', got %s", orgCmd.Name())
	}
	if len(orgCmd.Commands()) != 4 {
		t.Errorf("expected 4 subcommands, got %d", len(orgCmd.Commands()))
	}

	for _, name := range []string{"list", "view", "members", "repos"} {
		sub := cmdtest.FindSubcommand(t, root, "org", name)
		if sub.Name() != name {
			t.Errorf("expected subcommand %q, got %q", name, sub.Name())
		}
	}
}

func TestOrgExecutionContracts(t *testing.T) {
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantOut     []string
		wantErrText string
	}{
		{
			name: "org list [tc-009-1]",
			args: []string{"org", "list"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/orgs" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"login":"gitee","name":"Gitee"}]`), nil
			},
			wantOut: []string{"gitee - Gitee"},
		},
		{
			name: "org view [tc-009-1]",
			args: []string{"org", "view", "gitee"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/orgs/gitee" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `{"login":"gitee","name":"Gitee","location":"Beijing","blog":"https://gitee.com","email":"dev@gitee.com","html_url":"https://gitee.com/gitee"}`), nil
			},
			wantOut: []string{"Login: gitee", "Name: Gitee", "Location: Beijing", "Blog: https://gitee.com", "Email: dev@gitee.com", "URL: https://gitee.com/gitee"},
		},
		{
			name: "org members [tc-009-1]",
			args: []string{"org", "members", "gitee"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/orgs/gitee/members" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"login":"alice","name":"Alice"}]`), nil
			},
			wantOut: []string{"alice (Alice)"},
		},
		{
			name: "org repos [tc-009-1]",
			args: []string{"org", "repos", "gitee"},
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/orgs/gitee/repos" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"full_name":"gitee/demo"}]`), nil
			},
			wantOut: []string{"gitee/demo"},
		},
		{
			name: "org API error propagates [tc-009-4]",
			args: []string{"org", "view", "missing"},
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusNotFound, `{"message":"not found"}`), nil
			},
			wantErrText: "404",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, tc.handler)
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), orgGroup())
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
