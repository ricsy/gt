package label

import (
	"reflect"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func labelGroups() []cobraadapter.Group {
	return []cobraadapter.Group{
		{Path: []string{"label"}, Short: "Manage labels", RunHelp: true},
		{Path: []string{"label", "issue"}, Short: "Manage issue labels", RunHelp: true},
		{Path: []string{"label", "project"}, Short: "Manage project labels", RunHelp: true},
		{Path: []string{"label", "enterprise"}, Short: "Manage enterprise labels", RunHelp: true},
	}
}

func TestLabelSurfaceCommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), labelGroups()...)

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "list"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "view"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "create"), "owner", "repo", "name", "color")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "update"), "owner", "repo", "new-name", "new-color")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "delete"), "owner", "repo")

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "list"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "add"), "owner", "repo", "names")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "replace"), "owner", "repo", "names")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "remove-all"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "issue", "remove"), "owner", "repo")

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "project", "list"), "owner", "repo")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "project", "add"), "owner", "repo", "names")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "project", "replace"), "owner", "repo", "names")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "project", "remove"), "owner", "repo", "names")

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "enterprise", "list"), "enterprise")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "label", "enterprise", "view"), "enterprise")
}

func TestSplitLabelNames(t *testing.T) {
	got := splitLabelNames([]string{"bug, enhancement", " ", "docs,"})
	want := []string{"bug", "enhancement", "docs"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitLabelNames() = %v, want %v", got, want)
	}
}
