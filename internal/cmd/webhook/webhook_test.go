package webhook

import (
	"bytes"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestWebhookCmd(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"webhook"}, Short: "Manage webhooks", RunHelp: true},
	)
	cmd := cmdtest.FindSubcommand(t, root, "webhook")
	if cmd.Use != "webhook" {
		t.Errorf("expected use 'webhook', got %s", cmd.Use)
	}
	if cmd.Short != "Manage webhooks" {
		t.Errorf("expected short 'Manage webhooks', got %q", cmd.Short)
	}
	if len(cmd.Commands()) != 6 {
		t.Errorf("expected 6 subcommands, got %d", len(cmd.Commands()))
	}
}

func TestWebhookSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"webhook"}, Short: "Manage webhooks", RunHelp: true},
	)

	listCmd := cmdtest.FindSubcommand(t, root, "webhook", "list")
	cmdtest.AssertFlagsExist(t, listCmd, "repo", "page", "per-page")

	viewCmd := cmdtest.FindSubcommand(t, root, "webhook", "view")
	cmdtest.AssertFlagsExist(t, viewCmd, "repo")

	mutationFlags := []string{
		"repo", "url", "title", "encryption-type", "password",
		"push-events", "tag-push-events", "issues-events", "note-events", "merge-requests-events",
	}
	createCmd := cmdtest.FindSubcommand(t, root, "webhook", "create")
	cmdtest.AssertFlagsExist(t, createCmd, mutationFlags...)

	updateCmd := cmdtest.FindSubcommand(t, root, "webhook", "update")
	cmdtest.AssertFlagsExist(t, updateCmd, mutationFlags...)

	deleteCmd := cmdtest.FindSubcommand(t, root, "webhook", "delete")
	cmdtest.AssertFlagsExist(t, deleteCmd, "repo")

	testCmd := cmdtest.FindSubcommand(t, root, "webhook", "test")
	cmdtest.AssertFlagsExist(t, testCmd, "repo")
}

func TestWebhookRequiresURLAtRuntime(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "create", args: []string{"webhook", "create"}},
		{name: "update", args: []string{"webhook", "update", "42"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
				cobraadapter.Group{Path: []string{"webhook"}, Short: "Manage webhooks", RunHelp: true},
			)
			root.SetOut(new(bytes.Buffer))
			root.SetErr(new(bytes.Buffer))
			root.SetArgs(tc.args)
			err := root.Execute()
			if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "url is required: use --url") {
				t.Fatalf("webhook %s without --url error = %q (raw: %v), want containing %q", tc.name, cmdtest.RenderCLIError(err), err, "url is required: use --url")
			}
		})
	}
}
