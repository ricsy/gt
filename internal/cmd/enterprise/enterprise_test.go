package enterprise

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestEnterpriseSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(
		t,
		SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"enterprise"}, Short: "Manage enterprises", RunHelp: true},
		cobraadapter.Group{Path: []string{"enterprise", "member"}, Short: "Manage enterprise members", RunHelp: true},
	)

	entNode := cmdtest.FindSubcommand(t, root, "enterprise")
	if entNode.Name() != "enterprise" {
		t.Errorf("expected name 'enterprise', got %s", entNode.Name())
	}
	if len(entNode.Commands()) != 5 {
		t.Errorf("expected 5 subcommands, got %d", len(entNode.Commands()))
	}

	memberNode := cmdtest.FindSubcommand(t, root, "enterprise", "member")
	if memberNode.Name() != "member" {
		t.Errorf("expected name 'member', got %s", memberNode.Name())
	}
	if len(memberNode.Commands()) != 6 {
		t.Errorf("expected 6 subcommands, got %d", len(memberNode.Commands()))
	}

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "list"), "admin", "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "member", "list"), "role", "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "member", "search"), "query-type", "query-value")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "member", "add"), "email", "username", "role", "name")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "member", "update"), "active", "role", "name")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "repo"), "search", "type", "direct", "page", "per-page")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "enterprise", "pr"),
		"state", "repo", "issue-number", "head", "base", "since",
		"labels", "sort", "direction", "program-id", "milestone-number", "page", "per-page",
	)
}
