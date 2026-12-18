package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
	pkgconfig "github.com/ricsy/gt/pkg/config"
)

func TestConfigSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"config"},
		Short:   "Manage gt configuration",
		RunHelp: true,
	})
	cfgNode := cmdtest.FindSubcommand(t, root, "config")
	if len(cfgNode.Commands()) != 3 {
		t.Fatalf("expected 3 config subcommands, got %d", len(cfgNode.Commands()))
	}

	originalConfigDirFunc := pkgconfig.DefaultDir
	tmpDir := t.TempDir()
	pkgconfig.SetConfigDirFunc(func() string { return tmpDir })
	t.Cleanup(func() { pkgconfig.SetConfigDirFunc(originalConfigDirFunc) })

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"config", "set", "default_repo", "gitee/demo"})
	if err := root.Execute(); err != nil {
		t.Fatalf("config set error = %v", err)
	}
	if buf.String() != "Set default_repo = gitee/demo\n" {
		t.Fatalf("config set stdout = %q, want %q", buf.String(), "Set default_repo = gitee/demo\n")
	}

	buf.Reset()
	root.SetArgs([]string{"config", "get", "default_repo"})
	if err := root.Execute(); err != nil {
		t.Fatalf("config get error = %v", err)
	}
	if strings.TrimSpace(buf.String()) != "gitee/demo" {
		t.Fatalf("config get = %q, want gitee/demo", buf.String())
	}

	buf.Reset()
	root.SetArgs([]string{"config", "list"})
	if err := root.Execute(); err != nil {
		t.Fatalf("config list error = %v", err)
	}
	if !strings.Contains(buf.String(), "default_repo: gitee/demo") {
		t.Fatalf("unexpected config list output: %s", buf.String())
	}
}

func TestConfigCommandContract(t *testing.T) {
	newRoot := func(t *testing.T) (*bytes.Buffer, func(args ...string) error) {
		t.Helper()
		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
			Path:    []string{"config"},
			Short:   "Manage gt configuration",
			RunHelp: true,
		})
		out := new(bytes.Buffer)
		root.SetOut(out)
		root.SetErr(new(bytes.Buffer))
		return out, func(args ...string) error {
			out.Reset()
			root.SetArgs(args)
			return root.Execute()
		}
	}

	t.Run("config set get and list support all valid keys in text and json [tc-002-8]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		pairs := [][2]string{
			{"default_repo", "gitee/demo"},
			{"default_owner", "gitee"},
			{"default_host", "gitee.example.com"},
			{"repo_scope_mode", "org"},
			{"repo_scope_namespace", "gitee"},
		}
		for _, pair := range pairs {
			outSet, runSet := newRoot(t)
			if err := runSet("config", "set", pair[0], pair[1]); err != nil {
				t.Fatalf("config set %s error = %v", pair[0], err)
			}
			wantSet := "Set " + pair[0] + " = " + pair[1] + "\n"
			if outSet.String() != wantSet {
				t.Fatalf("config set %s stdout = %q, want %q", pair[0], outSet.String(), wantSet)
			}

			outGet, runGet := newRoot(t)
			if err := runGet("config", "get", pair[0]); err != nil {
				t.Fatalf("config get %s error = %v", pair[0], err)
			}
			if strings.TrimSpace(outGet.String()) != pair[1] {
				t.Fatalf("config get %s = %q, want %q", pair[0], outGet.String(), pair[1])
			}
		}

		outJSON, runListJSON := newRoot(t)
		if err := runListJSON("config", "list", "--json"); err != nil {
			t.Fatalf("config list --json error = %v", err)
		}
		var payload map[string]string
		if err := json.Unmarshal(outJSON.Bytes(), &payload); err != nil {
			t.Fatalf("json.Unmarshal(config list) error = %v; output=%s", err, outJSON.String())
		}
		for _, pair := range pairs {
			if payload[pair[0]] != pair[1] {
				t.Fatalf("payload[%q] = %q, want %q", pair[0], payload[pair[0]], pair[1])
			}
		}
	})

	t.Run("config set --dry-run previews plan without writing config file [tc-002-9]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		out, run := newRoot(t)
		if err := run("config", "set", "default_repo", "gitee/dry-run-repo", "--dry-run"); err != nil {
			t.Fatalf("config set --dry-run error = %v", err)
		}
		if !strings.Contains(out.String(), "Set config default_repo") {
			t.Fatalf("unexpected dry-run output: %s", out.String())
		}
		if _, err := os.Stat(pkgconfig.File()); !os.IsNotExist(err) {
			t.Fatalf("config.yml should not be created during --dry-run, stat err = %v", err)
		}
	})

	t.Run("config get and set reject missing args and unknown keys without mutating config [tc-002-10]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		_, runGetMissing := newRoot(t)
		if err := runGetMissing("config", "get"); err == nil {
			t.Fatal("config get without key error = nil, want non-nil")
		}

		_, runSetMissing := newRoot(t)
		if err := runSetMissing("config", "set", "default_repo"); err == nil {
			t.Fatal("config set without value error = nil, want non-nil")
		}

		_, runGetUnknown := newRoot(t)
		errGet := runGetUnknown("config", "get", "unknown_setting")
		if errGet == nil || !strings.Contains(cmdtest.RenderCLIError(errGet), "unknown key:") {
			t.Fatalf("config get unknown key = %q, want unknown key error", cmdtest.RenderCLIError(errGet))
		}

		_, runSetUnknown := newRoot(t)
		errSet := runSetUnknown("config", "set", "unknown_setting", "val")
		if errSet == nil || !strings.Contains(cmdtest.RenderCLIError(errSet), "unknown key:") {
			t.Fatalf("config set unknown key = %q, want unknown key error", cmdtest.RenderCLIError(errSet))
		}

		if _, err := os.Stat(pkgconfig.File()); !os.IsNotExist(err) {
			t.Fatalf("config.yml should not be written on unknown key error, stat err = %v", err)
		}
	})

	t.Run("config set --dry-run rejects unknown key and invalid repo_scope_mode", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		_, runUnknown := newRoot(t)
		if err := runUnknown("config", "set", "unknown_setting", "val", "--dry-run"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "unknown key:") {
			t.Fatalf("config set unknown key --dry-run = %q, want unknown key error", cmdtest.RenderCLIError(err))
		}

		_, runBadScope := newRoot(t)
		if err := runBadScope("config", "set", "repo_scope_mode", "invalid_mode", "--dry-run"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "invalid repo_scope_mode") {
			t.Fatalf("config set invalid repo_scope_mode --dry-run = %q, want invalid repo_scope_mode error", cmdtest.RenderCLIError(err))
		}

		if _, err := os.Stat(pkgconfig.File()); !os.IsNotExist(err) {
			t.Fatalf("config.yml must not be created on dry-run validation failure, stat err = %v", err)
		}
	})
}
