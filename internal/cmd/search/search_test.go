package search

import (
	"bytes"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestSearchCmd(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"search"}, Short: "Search Gitee resources", RunHelp: true},
	)
	cmd := cmdtest.FindSubcommand(t, root, "search")
	if cmd.Use != "search" {
		t.Errorf("expected use 'search', got %s", cmd.Use)
	}
	if len(cmd.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(cmd.Commands()))
	}
}

func TestSearchSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"search"}, Short: "Search Gitee resources", RunHelp: true},
	)
	expected := map[string][]string{
		"repos":  {"q", "owner", "language", "sort", "order", "fork", "page", "per-page"},
		"issues": {"q", "owner", "repo", "language", "label", "state", "author", "assignee", "sort", "order", "page", "per-page"},
		"users":  {"q", "sort", "order", "page", "per-page"},
	}
	for name, flags := range expected {
		cmd := cmdtest.FindSubcommand(t, root, "search", name)
		if cmd.Name() != name {
			t.Errorf("expected name %q, got %s", name, cmd.Name())
		}
		cmdtest.AssertFlagsExist(t, cmd, flags...)
	}
}

func TestSearchRequiresQueryAtRuntime(t *testing.T) {
	for _, sub := range []string{"repos", "issues", "users"} {
		t.Run(sub, func(t *testing.T) {
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
				cobraadapter.Group{Path: []string{"search"}, Short: "Search Gitee resources", RunHelp: true},
			)
			root.SetOut(new(bytes.Buffer))
			root.SetErr(new(bytes.Buffer))
			root.SetArgs([]string{"search", sub})
			err := root.Execute()
			if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "q is required: use --q") {
				t.Fatalf("search %s without --q error = %q (raw: %v), want containing %q", sub, cmdtest.RenderCLIError(err), err, "q is required: use --q")
			}
		})
	}
}
