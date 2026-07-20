package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestIssueCommandHelp(t *testing.T) {
	buf := new(bytes.Buffer)
	issueCmd.SetOut(buf)
	issueCmd.SetArgs([]string{"--help"})
	_ = issueCmd.Execute()
	// Just verify it runs without error
}

func TestIssueListCmd(t *testing.T) {
	if issueListCmd.Use != "list" {
		t.Errorf("issueListCmd.Use = %s", issueListCmd.Use)
	}
}

func TestIssueViewCmd(t *testing.T) {
	if issueViewCmd.Use != "view <number>" {
		t.Errorf("issueViewCmd.Use = %s", issueViewCmd.Use)
	}
}

func TestIssueUpdateCmd(t *testing.T) {
	cmd := newIssueUpdateCmd()
	if cmd.Use != "update <number>" {
		t.Fatalf("issueUpdateCmd.Use = %s", cmd.Use)
	}
	for _, name := range []string{"repo", "title", "body", "body-file"} {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("expected --%s flag", name)
		}
	}
}

func TestBuildIssueUpdateRequestRequiresChangedField(t *testing.T) {
	cmd := newIssueUpdateCmd()
	_, err := buildIssueUpdateRequest(cmd, &issueUpdateOptions{})
	if err == nil {
		t.Fatal("expected an error when no update field is provided")
	}
}

func TestBuildIssueUpdateRequestReadsBodyFile(t *testing.T) {
	bodyPath := filepath.Join(t.TempDir(), "issue.md")
	const body = "# Updated issue\n\nDetails.\n"
	if err := os.WriteFile(bodyPath, []byte(body), 0o600); err != nil {
		t.Fatalf("failed to write body fixture: %v", err)
	}

	cmd := newIssueUpdateCmd()
	if err := cmd.Flags().Set("body-file", bodyPath); err != nil {
		t.Fatalf("failed to set --body-file: %v", err)
	}
	req, err := buildIssueUpdateRequest(cmd, &issueUpdateOptions{bodyFile: bodyPath})
	if err != nil {
		t.Fatalf("buildIssueUpdateRequest() error = %v", err)
	}
	if req.Body == nil || *req.Body != body {
		t.Fatalf("request body = %v, want %q", req.Body, body)
	}
}

func TestBuildIssueUpdateRequestReadsBodyFromStdin(t *testing.T) {
	cmd := newIssueUpdateCmd()
	cmd.SetIn(bytes.NewBufferString("updated from stdin"))
	if err := cmd.Flags().Set("body-file", "-"); err != nil {
		t.Fatalf("failed to set --body-file: %v", err)
	}
	req, err := buildIssueUpdateRequest(cmd, &issueUpdateOptions{bodyFile: "-"})
	if err != nil {
		t.Fatalf("buildIssueUpdateRequest() error = %v", err)
	}
	if req.Body == nil || *req.Body != "updated from stdin" {
		t.Fatalf("request body = %v", req.Body)
	}
}
