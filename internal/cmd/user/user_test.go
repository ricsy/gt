package user

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestUserSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(
		t,
		SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"user"}, Short: "Manage users", RunHelp: true},
		cobraadapter.Group{Path: []string{"user", "key"}, Short: "Manage SSH keys", RunHelp: true},
		cobraadapter.Group{Path: []string{"user", "namespace"}, Short: "Manage namespaces", RunHelp: true},
	)

	userNode := cmdtest.FindSubcommand(t, root, "user")
	if userNode.Name() != "user" {
		t.Errorf("expected name 'user', got %s", userNode.Name())
	}
	if len(userNode.Commands()) != 9 {
		t.Errorf("expected 9 subcommands, got %d", len(userNode.Commands()))
	}

	keyNode := cmdtest.FindSubcommand(t, root, "user", "key")
	if keyNode.Name() != "key" {
		t.Errorf("expected name 'key', got %s", keyNode.Name())
	}
	if len(keyNode.Commands()) != 4 {
		t.Errorf("expected 4 subcommands, got %d", len(keyNode.Commands()))
	}

	nsNode := cmdtest.FindSubcommand(t, root, "user", "namespace")
	if len(nsNode.Commands()) != 2 {
		t.Errorf("expected 2 namespace subcommands, got %d", len(nsNode.Commands()))
	}

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "update"), "name", "blog", "weibo", "bio")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "followers"), "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "following"), "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "key", "list"), "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "key", "create"), "title", "key")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "namespace", "list"), "mode", "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "user", "namespace", "view"), "path")
}
