package gist

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestGistSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(
		t,
		SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"gist"}, Short: "Manage gists", RunHelp: true},
		cobraadapter.Group{Path: []string{"gist", "comment"}, Short: "Manage gist comments", RunHelp: true},
	)

	gistNode := cmdtest.FindSubcommand(t, root, "gist")
	if len(gistNode.Commands()) != 12 {
		t.Errorf("expected 12 gist subcommands, got %d", len(gistNode.Commands()))
	}

	commentNode := cmdtest.FindSubcommand(t, root, "gist", "comment")
	if len(commentNode.Commands()) != 5 {
		t.Errorf("expected 5 gist comment subcommands, got %d", len(commentNode.Commands()))
	}

	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "list"), "since")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "starred"), "since")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "create"), "description", "public", "files")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "update"), "description", "files")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "comment", "create"), "body")
	cmdtest.AssertFlagsExist(t, cmdtest.FindSubcommand(t, root, "gist", "comment", "update"), "body")
}

func TestParseGistFiles(t *testing.T) {
	files, err := parseGistFiles(`{"smoke.txt":{"content":"hello"}}`)
	if err != nil {
		t.Fatalf("parseGistFiles() returned error: %v", err)
	}

	if files["smoke.txt"]["content"] != "hello" {
		t.Fatalf("files[smoke.txt][content] = %q, want %q", files["smoke.txt"]["content"], "hello")
	}
}

func TestParseGistFilesRejectsEmptyObject(t *testing.T) {
	_, err := parseGistFiles(`{}`)
	if err == nil {
		t.Fatal("parseGistFiles() error = nil, want non-nil")
	}
}
