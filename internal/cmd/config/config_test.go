package config

import (
	"bytes"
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

	originalConfigDirFunc := pkgconfig.ConfigDirImpl
	tmpDir := t.TempDir()
	pkgconfig.SetConfigDirFunc(func() string { return tmpDir })
	t.Cleanup(func() { pkgconfig.SetConfigDirFunc(originalConfigDirFunc) })

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"config", "set", "default_repo", "gitee/demo"})
	if err := root.Execute(); err != nil {
		t.Fatalf("config set error = %v", err)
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
