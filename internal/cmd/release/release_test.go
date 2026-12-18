package release

import (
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
