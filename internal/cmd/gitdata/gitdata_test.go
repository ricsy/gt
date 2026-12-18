package gitdata

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestGitDataSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"gitdata"},
		Short:   "Manage git data objects",
		RunHelp: true,
	})

	gitDataNode := cmdtest.FindSubcommand(t, root, "gitdata")
	if gitDataNode.Name() != "gitdata" {
		t.Errorf("expected name 'gitdata', got %s", gitDataNode.Name())
	}
	if len(gitDataNode.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(gitDataNode.Commands()))
	}

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gitdata", "blob"), "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gitdata", "tree"), "repo", "recursive")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gitdata", "metrics"), "repo")
}
