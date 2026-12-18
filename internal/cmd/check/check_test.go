package check

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestCheckSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"check"},
		Short:   "Manage check runs",
		RunHelp: true,
	})
	checkNode := cmdtest.FindSubcommand(t, root, "check")
	expected := map[string][]string{
		"create":      {"owner", "repo", "name", "head_sha", "details_url", "status", "output_title", "output_summary", "output_text"},
		"view":        {"owner", "repo"},
		"update":      {"owner", "repo", "details_url", "status", "started_at", "conclusion", "completed_at", "output_title", "output_summary", "output_text"},
		"annotations": {"owner", "repo", "page", "per-page"},
		"commits":     {"owner", "repo", "page", "per-page"},
	}
	if len(checkNode.Commands()) != len(expected) {
		t.Fatalf("check subcommand count = %d, want %d", len(checkNode.Commands()), len(expected))
	}
	for name, flags := range expected {
		sub := cmdtest.FindSubcommand(t, root, "check", name)
		cmdtest.AssertFlagsExist(t, sub, flags...)
	}
}
