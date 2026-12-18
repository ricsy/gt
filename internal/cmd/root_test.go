package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/pkg/config"
)

func TestVersionCommand(t *testing.T) {
	buf := new(bytes.Buffer)
	root := NewRootCommand()
	root.SetOut(buf)
	root.SetArgs([]string{"version"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	expected := "gt version " + version + "\n"
	if buf.String() != expected {
		t.Errorf("expected %q, got %q", expected, buf.String())
	}
}

func TestRootCommandHelp(t *testing.T) {
	buf := new(bytes.Buffer)
	root := NewRootCommand()
	root.SetOut(buf)
	root.SetArgs([]string{"--help"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(buf.String(), "Gitee's command line tool.") {
		t.Fatalf("unexpected help output: %s", buf.String())
	}
}

func TestRootCommandHasGlobalFlags(t *testing.T) {
	root := NewRootCommand()
	for _, name := range []string{"timeout", "host", "env-file", "dry-run", "yes", "format", "json"} {
		if root.PersistentFlags().Lookup(name) == nil {
			t.Errorf("expected root command to define persistent flag --%s", name)
		}
	}
}

func TestRootCommandSilencesUsageOnError(t *testing.T) {
	root := NewRootCommand()
	if !root.SilenceUsage {
		t.Fatal("expected root command to silence usage output on command errors")
	}
}

func TestCommandHTTPClientUsesRequestTimeout(t *testing.T) {
	originalTimeout := cmdruntime.RequestTimeout
	t.Cleanup(func() {
		cmdruntime.RequestTimeout = originalTimeout
	})

	cmdruntime.RequestTimeout = 7 * time.Second

	client := cmdruntime.NewCommandHTTPClient()
	if client.Timeout != cmdruntime.RequestTimeout {
		t.Fatalf("expected timeout %s, got %s", cmdruntime.RequestTimeout, client.Timeout)
	}
}

func TestResolveCommandHostPrecedence(t *testing.T) {
	originalCommandHost := cmdruntime.CommandHost
	cmdruntime.CommandHost = ""
	t.Cleanup(func() {
		cmdruntime.CommandHost = originalCommandHost
		_ = os.Unsetenv("GT_HOST")
		config.SetConfigDirFunc(config.ConfigDirImpl)
	})

	tmpDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return tmpDir })

	cfg := config.DefaultConfig()
	cfg.DefaultHost = "config.example.com"
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	if got := cmdruntime.ResolveCommandHost(); got != "config.example.com" {
		t.Fatalf("ResolveCommandHost() = %s, want config.example.com", got)
	}

	if err := os.Setenv("GT_HOST", "env.example.com"); err != nil {
		t.Fatalf("Setenv() error = %v", err)
	}
	if got := cmdruntime.ResolveCommandHost(); got != "env.example.com" {
		t.Fatalf("ResolveCommandHost() with env = %s, want env.example.com", got)
	}

	cmdruntime.CommandHost = "flag.example.com"
	if got := cmdruntime.ResolveCommandHost(); got != "flag.example.com" {
		t.Fatalf("ResolveCommandHost() with flag = %s, want flag.example.com", got)
	}
}

func TestResolveCommandEnvFilePrecedence(t *testing.T) {
	originalCommandEnvFile := cmdruntime.CommandEnvFile
	cmdruntime.CommandEnvFile = ""
	t.Cleanup(func() {
		cmdruntime.CommandEnvFile = originalCommandEnvFile
		_ = os.Unsetenv("GT_ENV_FILE")
	})

	if err := os.Setenv("GT_ENV_FILE", "env.from.var"); err != nil {
		t.Fatalf("Setenv() error = %v", err)
	}
	if got := cmdruntime.ResolveCommandEnvFile(); got != "env.from.var" {
		t.Fatalf("ResolveCommandEnvFile() with env = %s, want env.from.var", got)
	}

	cmdruntime.CommandEnvFile = "env.from.flag"
	if got := cmdruntime.ResolveCommandEnvFile(); got != "env.from.flag" {
		t.Fatalf("ResolveCommandEnvFile() with flag = %s, want env.from.flag", got)
	}
}

func TestLoadCommandEnvFileLoadsVariables(t *testing.T) {
	originalCommandEnvFile := cmdruntime.CommandEnvFile
	cmdruntime.CommandEnvFile = ""
	t.Cleanup(func() {
		cmdruntime.CommandEnvFile = originalCommandEnvFile
		_ = os.Unsetenv("GT_ENV_FILE")
		_ = os.Unsetenv("GT_SCOPE_CHECK")
	})

	tmpDir := t.TempDir()
	envFile := filepath.Join(tmpDir, ".env.test")
	if err := os.WriteFile(envFile, []byte("GT_SCOPE_CHECK=loaded\n"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	cmdruntime.CommandEnvFile = envFile

	if err := cmdruntime.LoadCommandEnvFile(); err != nil {
		t.Fatalf("LoadCommandEnvFile() error = %v", err)
	}
	if got := os.Getenv("GT_SCOPE_CHECK"); got != "loaded" {
		t.Fatalf("GT_SCOPE_CHECK = %q, want %q", got, "loaded")
	}
}
