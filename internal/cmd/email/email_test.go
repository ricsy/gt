package email

import (
	"net/http"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var emailTestGroups = []cobraadapter.Group{
	cmdtest.NewGroup("Manage user emails", "email"),
}

func TestEmailSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), emailTestGroups...)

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

func TestEmailExecutionContracts(t *testing.T) {
	cases := []cmdtest.ExecutionContractCase{
		{
			Name:    "list emails with verified and unknown state [tc-009-1]",
			Args:    []string{"email", "list"},
			Handler: cmdtest.StaticJSONHandler(t, http.MethodGet, "/api/v5/emails", http.StatusOK, `[{"email":"alice@example.com","verified":true,"state":"confirmed"},{"email":"pending@example.com","verified":false,"state":""}]`),
			WantOut: []string{"alice@example.com (confirmed) [verified]", "pending@example.com (unknown)"},
		},
		{
			Name:    "list emails empty [tc-009-3]",
			Args:    []string{"email", "list"},
			Handler: cmdtest.StatusJSONHandler(http.StatusOK, `[]`),
			WantOut: []string{"No emails found"},
		},
		{
			Name:        "list emails API error [tc-009-4]",
			Args:        []string{"email", "list"},
			Handler:     cmdtest.StatusJSONHandler(http.StatusUnauthorized, `{"message":"unauthorized"}`),
			WantErrText: "failed to list emails",
		},
	}

	cmdtest.RunExecutionContracts(t, SurfaceDeclarations(), emailTestGroups, cases)
}
