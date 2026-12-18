package milestone

import (
	"bytes"
	"strings"
	"testing"

	surface "github.com/ricsy/command-surface-go"
	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var milestoneGroup = cobraadapter.Group{
	Path:    []string{"milestone"},
	Short:   "Manage milestones",
	Long:    "Commands for managing Gitee milestones",
	RunHelp: true,
}

func TestMilestoneCmd(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
	cmd := cmdtest.FindSubcommand(t, root, "milestone")
	if cmd.Use != "milestone" {
		t.Errorf("expected use 'milestone', got %s", cmd.Use)
	}
	if len(cmd.Commands()) != 5 {
		t.Errorf("expected 5 subcommands, got %d", len(cmd.Commands()))
	}
}

func TestMilestoneSubcommandUses(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)

	cases := []struct {
		path []string
		want string
	}{
		{[]string{"milestone", "list"}, "list"},
		{[]string{"milestone", "view"}, "view <number>"},
		{[]string{"milestone", "create"}, "create"},
		{[]string{"milestone", "update"}, "update <number>"},
		{[]string{"milestone", "delete"}, "delete <number>"},
	}

	for _, tc := range cases {
		if got := cmdtest.FindSubcommand(t, root, tc.path...).Use; got != tc.want {
			t.Errorf("command %v Use = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestMilestoneListFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
	cmd := cmdtest.FindSubcommand(t, root, "milestone", "list")
	cmdtest.AssertFlagsExist(t, cmd, "repo", "owner", "state", "sort", "direction", "page", "per-page")
}

func TestMilestoneCreateFlags(t *testing.T) {
	frozen, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), milestoneGroup)
	cmd := cmdtest.FindSubcommand(t, root, "milestone", "create")
	cmdtest.AssertFlagsExist(t, cmd, "repo", "owner", "title", "state", "description", "due_on")

	assertSurfaceOptionRequired(t, frozen, "milestone.create", "repo")
	assertSurfaceOptionRequired(t, frozen, "milestone.create", "owner")
	assertSurfaceOptionRequired(t, frozen, "milestone.create", "title")
	assertSurfaceOptionRequired(t, frozen, "milestone.create", "due_on")

	root.SetOut(new(bytes.Buffer))
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"milestone", "create", "--owner", "gitee", "--repo", "demo", "--title", "v1.0"})
	err := root.Execute()
	if err == nil || !strings.Contains(err.Error(), "required flag --due_on was not set") {
		t.Fatalf("expected missing --due_on error, got %v", err)
	}
}

func assertSurfaceOptionRequired(t *testing.T, frozen *surface.Surface, capabilityID, optionName string) {
	t.Helper()
	for _, descriptor := range frozen.CLICommands() {
		if descriptor.ID != capabilityID {
			continue
		}
		for _, opt := range descriptor.CLIOptions {
			if opt.Name == optionName {
				if !opt.Required {
					t.Fatalf("expected option %q on %s to be marked required", optionName, capabilityID)
				}
				return
			}
		}
		t.Fatalf("option %q not found on %s", optionName, capabilityID)
	}
	t.Fatalf("capability %q not found in surface", capabilityID)
}
