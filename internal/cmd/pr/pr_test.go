package pr

import (
	"bytes"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
	"github.com/ricsy/gt/pkg/util"
)

var prGroup = cobraadapter.Group{
	Path:    []string{"pr"},
	Short:   "Manage pull requests",
	Long:    "Commands for working with pull requests on Gitee.",
	RunHelp: true,
}

func TestPRCommandHelp(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"pr", "--help"})
	if err := root.Execute(); err != nil {
		t.Errorf("Execute() error = %v", err)
	}
	if buf.Len() == 0 {
		t.Error("expected non-empty help output for pr command")
	}
}

func TestPRSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), prGroup)
	prNode := cmdtest.FindSubcommand(t, root, "pr")
	if len(prNode.Commands()) != 9 {
		t.Fatalf("pr subcommand count = %d, want 9", len(prNode.Commands()))
	}

	listCmd := cmdtest.FindSubcommand(t, root, "pr", "list")
	cmdtest.AssertFlagsExist(t, listCmd, "repo", "state")

	viewCmd := cmdtest.FindSubcommand(t, root, "pr", "view")
	if viewCmd.Use != "view <number>" {
		t.Errorf("pr view Use = %q, want %q", viewCmd.Use, "view <number>")
	}
	if viewCmd.Args == nil {
		t.Error("pr view should have Args defined")
	}
	cmdtest.AssertFlagsExist(t, viewCmd, "repo")

	createCmd := cmdtest.FindSubcommand(t, root, "pr", "create")
	cmdtest.AssertFlagsExist(t, createCmd, "repo", "title", "body", "head", "base")

	mergeCmd := cmdtest.FindSubcommand(t, root, "pr", "merge")
	if mergeCmd.Use != "merge <number>" {
		t.Errorf("pr merge Use = %q, want %q", mergeCmd.Use, "merge <number>")
	}
	cmdtest.AssertFlagsExist(t, mergeCmd, "repo", "pass-gates", "force")

	reviewCmd := cmdtest.FindSubcommand(t, root, "pr", "review")
	if reviewCmd.Use != "review <number>" {
		t.Errorf("pr review Use = %q, want %q", reviewCmd.Use, "review <number>")
	}
	cmdtest.AssertFlagsExist(t, reviewCmd, "repo", "force")

	testCmd := cmdtest.FindSubcommand(t, root, "pr", "test")
	if testCmd.Use != "test <number>" {
		t.Errorf("pr test Use = %q, want %q", testCmd.Use, "test <number>")
	}
	cmdtest.AssertFlagsExist(t, testCmd, "repo", "force")

	closeCmd := cmdtest.FindSubcommand(t, root, "pr", "close")
	if closeCmd.Use != "close <number>" {
		t.Errorf("pr close Use = %q, want %q", closeCmd.Use, "close <number>")
	}
	cmdtest.AssertFlagsExist(t, closeCmd, "repo")

	commentCmd := cmdtest.FindSubcommand(t, root, "pr", "comment")
	if commentCmd.Use != "comment <number>" {
		t.Errorf("pr comment Use = %q, want %q", commentCmd.Use, "comment <number>")
	}
	cmdtest.AssertFlagsExist(t, commentCmd, "repo", "body")

	stateCmd := cmdtest.FindSubcommand(t, root, "pr", "state")
	if stateCmd.Use != "state <number>" {
		t.Errorf("pr state Use = %q, want %q", stateCmd.Use, "state <number>")
	}
	cmdtest.AssertFlagsExist(t, stateCmd, "repo", "state")
}

func TestSplitOwnerRepo(t *testing.T) {
	owner, repo := util.SplitOwnerRepo("owner/repo")
	if owner != "owner" || repo != "repo" {
		t.Errorf("SplitOwnerRepo = (%s, %s), want (owner, repo)", owner, repo)
	}

	owner, repo = util.SplitOwnerRepo("onlyname")
	if repo != "onlyname" || owner != "" {
		t.Errorf("SplitOwnerRepo single = (%s, %s), want (, onlyname)", owner, repo)
	}
}
