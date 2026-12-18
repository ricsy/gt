package org

import (
	"net/http"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var orgTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Manage organizations", "org"),
}

func TestOrgSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), orgTestGroups...)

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
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "org list [tc-009-1]",
			Args:    []string{"org", "list"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/user/orgs", http.StatusOK, `[{"login":"gitee","name":"Gitee"}]`),
			WantOut: []string{"gitee - Gitee"},
		},
		{
			Name:    "org view [tc-009-1]",
			Args:    []string{"org", "view", "gitee"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/orgs/gitee", http.StatusOK, `{"login":"gitee","name":"Gitee","location":"Beijing","blog":"https://gitee.com","email":"dev@gitee.com","html_url":"https://gitee.com/gitee"}`),
			WantOut: []string{"Login: gitee", "Name: Gitee", "Location: Beijing", "Blog: https://gitee.com", "Email: dev@gitee.com", "URL: https://gitee.com/gitee"},
		},
		{
			Name:    "org members [tc-009-1]",
			Args:    []string{"org", "members", "gitee"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/orgs/gitee/members", http.StatusOK, `[{"login":"alice","name":"Alice"}]`),
			WantOut: []string{"alice (Alice)"},
		},
		{
			Name:    "org repos [tc-009-1]",
			Args:    []string{"org", "repos", "gitee"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/orgs/gitee/repos", http.StatusOK, `[{"full_name":"gitee/demo"}]`),
			WantOut: []string{"gitee/demo"},
		},
		{
			Name:        "org API error propagates [tc-009-4]",
			Args:        []string{"org", "view", "missing"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusNotFound, `{"message":"not found"}`),
			WantErrText: "404",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), orgTestGroups, cases)
}
