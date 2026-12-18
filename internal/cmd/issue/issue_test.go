package issue

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

var issueGroup = cobraadapter.Group{
	Path:    []string{"issue"},
	Short:   "Manage issues",
	Long:    "Commands for managing Gitee issues",
	RunHelp: true,
}

func TestIssueCommandHelp(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"issue", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("issue --help error = %v", err)
	}
	if buf.Len() == 0 {
		t.Fatal("expected non-empty help output for issue command")
	}
}

func TestIssueSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
	issueNode := cmdtest.FindSubcommand(t, root, "issue")
	if len(issueNode.Commands()) != 6 {
		t.Fatalf("issue subcommand count = %d, want 6", len(issueNode.Commands()))
	}

	listCmd := cmdtest.FindSubcommand(t, root, "issue", "list")
	if listCmd.Use != "list" {
		t.Errorf("issue list Use = %q, want %q", listCmd.Use, "list")
	}
	cmdtest.AssertFlagsExist(t, listCmd, "repo", "owner", "state", "labels", "sort", "direction", "milestone", "assignee", "creator", "search", "limit")

	viewCmd := cmdtest.FindSubcommand(t, root, "issue", "view")
	if viewCmd.Use != "view <number>" {
		t.Errorf("issue view Use = %q, want %q", viewCmd.Use, "view <number>")
	}
	cmdtest.AssertFlagsExist(t, viewCmd, "repo", "owner")

	createCmd := cmdtest.FindSubcommand(t, root, "issue", "create")
	if createCmd.Use != "create" {
		t.Errorf("issue create Use = %q, want %q", createCmd.Use, "create")
	}
	cmdtest.AssertFlagsExist(t, createCmd, "repo", "owner", "title", "body")

	updateCmd := cmdtest.FindSubcommand(t, root, "issue", "update")
	if updateCmd.Use != "update <number>" {
		t.Fatalf("issue update Use = %q, want %q", updateCmd.Use, "update <number>")
	}
	cmdtest.AssertFlagsExist(t, updateCmd, "repo", "title", "body", "body-file")
	if flag := updateCmd.Flags().ShorthandLookup("F"); flag == nil || flag.Name != "body-file" {
		t.Errorf("expected -F shorthand to map to --body-file, got %v", flag)
	}

	stateCmd := cmdtest.FindSubcommand(t, root, "issue", "state")
	if stateCmd.Use != "state <number>" {
		t.Errorf("issue state Use = %q, want %q", stateCmd.Use, "state <number>")
	}
	cmdtest.AssertFlagsExist(t, stateCmd, "repo", "owner", "state")

	commentCmd := cmdtest.FindSubcommand(t, root, "issue", "comment")
	if commentCmd.Use != "comment <number>" {
		t.Errorf("issue comment Use = %q, want %q", commentCmd.Use, "comment <number>")
	}
	cmdtest.AssertFlagsExist(t, commentCmd, "repo", "owner", "body")
}

func TestBuildIssueUpdateRequestRequiresChangedField(t *testing.T) {
	_, err := buildIssueUpdateRequest(issueUpdateInput{}, nil)
	if err == nil {
		t.Fatal("expected an error when no update field is provided")
	}
	if !strings.Contains(err.Error(), "at least one of --title, --body, or --body-file must be provided") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuildIssueUpdateRequestRejectsMutuallyExclusiveBodyFlags(t *testing.T) {
	_, err := buildIssueUpdateRequest(issueUpdateInput{
		Body:             "inline",
		BodyFile:         "body.md",
		BodyProvided:     true,
		BodyFileProvided: true,
	}, nil)
	if err == nil {
		t.Fatal("expected an error when both --body and --body-file are provided")
	}
}

func TestIssueUpdateCLIMutualExclusionAndRequiredFields(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), issueGroup)
	root.SetOut(new(bytes.Buffer))
	root.SetErr(new(bytes.Buffer))

	root.SetArgs([]string{"issue", "update", "I123"})
	if err := root.Execute(); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "at least one of --title, --body, or --body-file must be provided") {
		t.Fatalf("expected missing fields error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
	}

	root.SetArgs([]string{"issue", "update", "I123", "--body", "text", "-F", "file.md"})
	if err := root.Execute(); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "mutually exclusive") {
		t.Fatalf("expected mutual exclusion error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
	}
}

func TestBuildIssueUpdateRequestReadsBodyFile(t *testing.T) {
	bodyPath := filepath.Join(t.TempDir(), "issue.md")
	const body = "# Updated issue\n\nDetails.\n"
	if err := os.WriteFile(bodyPath, []byte(body), 0o600); err != nil {
		t.Fatalf("failed to write body fixture: %v", err)
	}

	req, err := buildIssueUpdateRequest(issueUpdateInput{
		BodyFile:         bodyPath,
		BodyFileProvided: true,
	}, nil)
	if err != nil {
		t.Fatalf("buildIssueUpdateRequest() error = %v", err)
	}
	if req.Body == nil || *req.Body != body {
		t.Fatalf("request body = %v, want %q", req.Body, body)
	}
}

func TestBuildIssueUpdateRequestReadsBodyFromStdin(t *testing.T) {
	req, err := buildIssueUpdateRequest(issueUpdateInput{
		BodyFile:         "-",
		BodyFileProvided: true,
	}, bytes.NewBufferString("updated from stdin"))
	if err != nil {
		t.Fatalf("buildIssueUpdateRequest() error = %v", err)
	}
	if req.Body == nil || *req.Body != "updated from stdin" {
		t.Fatalf("request body = %v", req.Body)
	}
}
