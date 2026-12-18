package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestNewSurfaceBuildsAndBindsAllCommandGroups(t *testing.T) {
	frozen, err := NewSurface()
	if err != nil {
		t.Fatalf("NewSurface() error = %v", err)
	}
	if len(frozen.CLICommands()) < 140 {
		t.Fatalf("expected at least 140 CLI commands, got %d", len(frozen.CLICommands()))
	}

	root := NewRootCommand()
	expectedTopLevel := []string{
		"activity", "api", "auth", "check", "completion", "config",
		"email", "enterprise", "gist", "gitdata", "issue", "label",
		"milestone", "notification", "org", "pr", "release", "repo",
		"repostats", "search", "to", "user", "version", "webhook",
	}
	for _, name := range expectedTopLevel {
		cmdtest.FindSubcommand(t, root, name)
	}
}

func TestSurfaceCompletionCommandWorks(t *testing.T) {
	buf := new(bytes.Buffer)
	root := NewRootCommand()
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		cmdtest.FindSubcommand(t, root, "completion", shell)
	}
	root.SetOut(buf)
	root.SetArgs([]string{"completion", "--help"})

	if err := root.Execute(); err != nil {
		t.Fatalf("completion --help error = %v", err)
	}
	if !strings.Contains(buf.String(), "completion [bash|zsh|fish|powershell]") {
		t.Fatalf("unexpected completion help output: %s", buf.String())
	}
}

func TestSurfaceDryRunPreviewsMutatingCommand(t *testing.T) {
	buf := new(bytes.Buffer)
	root := NewRootCommand()
	root.SetOut(buf)
	root.SetArgs([]string{"config", "set", "default_repo", "gitee/demo", "--dry-run"})

	if err := root.Execute(); err != nil {
		t.Fatalf("config set --dry-run error = %v", err)
	}
	if !strings.Contains(buf.String(), "Set config default_repo") {
		t.Fatalf("unexpected dry-run output: %s", buf.String())
	}
}

func TestRequestTimeoutDoesNotLeakAcrossRuns(t *testing.T) {
	root1 := NewRootCommand()
	root1.SetOut(new(bytes.Buffer))
	root1.SetArgs([]string{"version", "--timeout", "2s"})
	if err := root1.Execute(); err != nil {
		t.Fatalf("first run error = %v", err)
	}

	root2 := NewRootCommand()
	root2.SetOut(new(bytes.Buffer))
	root2.SetArgs([]string{"version"})
	if err := root2.Execute(); err != nil {
		t.Fatalf("second run error = %v", err)
	}
	if cmdruntime.RequestTimeout != cmdruntime.NewCommandHTTPClient().Timeout || cmdruntime.RequestTimeout.Seconds() != 30 {
		t.Fatalf("expected RequestTimeout reset to default 30s, got %s", cmdruntime.RequestTimeout)
	}
}
