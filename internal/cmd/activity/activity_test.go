package activity

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func buildActivityTestGroup(t *testing.T) cobraadapter.Group {
	t.Helper()
	return cobraadapter.Group{Path: []string{"activity"}, Short: "Manage activity events and watches", RunHelp: true}
}

func TestActivityCommand(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		buildActivityTestGroup(t),
		cobraadapter.Group{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
	)
	activityNode := cmdtest.FindSubcommand(t, root, "activity")
	if activityNode.Use != "activity" {
		t.Errorf("expected use 'activity', got %s", activityNode.Use)
	}
	if len(activityNode.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(activityNode.Commands()))
	}
}

func TestActivityWatchCommand(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		buildActivityTestGroup(t),
		cobraadapter.Group{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
	)
	watchNode := cmdtest.FindSubcommand(t, root, "activity", "watch")
	if watchNode.Use != "watch" {
		t.Errorf("expected use 'watch', got %s", watchNode.Use)
	}
	if len(watchNode.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(watchNode.Commands()))
	}
}

func TestActivityCommandFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		buildActivityTestGroup(t),
		cobraadapter.Group{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
	)

	eventsCmd := cmdtest.FindSubcommand(t, root, "activity", "events")
	cmdtest.AssertFlagsExist(t, eventsCmd, "repo", "org", "public", "received", "network", "page", "per-page")

	watchListCmd := cmdtest.FindSubcommand(t, root, "activity", "watch", "list")
	cmdtest.AssertFlagsExist(t, watchListCmd, "page", "per-page")

	watchRepoCmd := cmdtest.FindSubcommand(t, root, "activity", "watch", "repo")
	cmdtest.AssertFlagsExist(t, watchRepoCmd, "repo")

	unwatchCmd := cmdtest.FindSubcommand(t, root, "activity", "watch", "unwatch")
	cmdtest.AssertFlagsExist(t, unwatchCmd, "repo")

	subscribersCmd := cmdtest.FindSubcommand(t, root, "activity", "subscribers")
	cmdtest.AssertFlagsExist(t, subscribersCmd, "repo", "page", "per-page")
}
