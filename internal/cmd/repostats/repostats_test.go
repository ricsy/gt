package repostats

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestRepoStatsCommandAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"repostats"}, Short: "View repository statistics", RunHelp: true},
	)

	statsNode := cmdtest.FindSubcommand(t, root, "repostats")
	if statsNode.Use != "repostats" {
		t.Errorf("expected use 'repostats', got %s", statsNode.Use)
	}
	if len(statsNode.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(statsNode.Commands()))
	}

	trafficCmd := cmdtest.FindSubcommand(t, root, "repostats", "traffic")
	cmdtest.AssertFlagsExist(t, trafficCmd, "owner", "repo", "start-day", "end-day")

	languagesCmd := cmdtest.FindSubcommand(t, root, "repostats", "languages")
	cmdtest.AssertFlagsExist(t, languagesCmd, "owner", "repo")

	contributorsCmd := cmdtest.FindSubcommand(t, root, "repostats", "contributors")
	cmdtest.AssertFlagsExist(t, contributorsCmd, "owner", "repo")
}
