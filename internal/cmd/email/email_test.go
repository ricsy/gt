package email

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestEmailSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"email"},
		Short:   "Manage user emails",
		RunHelp: true,
	})

	emailNode := cmdtest.FindSubcommand(t, root, "email")
	if emailNode.Name() != "email" {
		t.Errorf("expected name 'email', got %s", emailNode.Name())
	}
	if len(emailNode.Commands()) != 1 {
		t.Errorf("expected 1 subcommand, got %d", len(emailNode.Commands()))
	}

	listCmd := cmdtest.FindSubcommand(t, root, "email", "list")
	if listCmd.Name() != "list" {
		t.Errorf("expected subcommand 'list', got %q", listCmd.Name())
	}
}
