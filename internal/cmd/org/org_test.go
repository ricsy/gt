package org

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestOrgSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"org"},
		Short:   "Manage organizations",
		RunHelp: true,
	})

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
