// Package cmdtest 提供命令树与 CLI 适配器单元测试共享的断言与构建辅助函数。
package cmdtest

import (
	"bytes"
	"strings"
	"testing"

	surface "github.com/ricsy/command-surface-go"
	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/spf13/cobra"
)

// BuildTestSurfaceRoot 从给定声明构建带隔离临时工作区的测试命令树。
func BuildTestSurfaceRoot(t *testing.T, declarations []surface.Declaration, groups ...cobraadapter.Group) (*surface.Surface, *cobra.Command) {
	t.Helper()
	builder := surface.NewBuilder()
	if err := builder.Register(declarations...); err != nil {
		t.Fatalf("register declarations: %v", err)
	}
	frozen, err := builder.Build()
	if err != nil {
		t.Fatalf("build surface: %v", err)
	}
	root, err := cobraadapter.New(frozen, cobraadapter.Options{
		Use:    "gt",
		Short:  "gt is a CLI for Gitee",
		Groups: groups,
		ExecutionContext: surface.ExecutionContext{
			WorkspaceRoot: t.TempDir(),
		},
		ExecutionOptions: surface.ExecutionOptions{
			Interactive: true,
		},
	})
	if err != nil {
		t.Fatalf("build cobra adapter: %v", err)
	}
	return frozen, root
}

// RenderCLIError 返回经框架脱敏渲染后的用户可见错误文本。
func RenderCLIError(err error) string {
	if err == nil {
		return ""
	}
	var buf bytes.Buffer
	cobraadapter.WriteError(&buf, err)
	return strings.TrimSpace(buf.String())
}

// FindSubcommand 按路径定位子命令，找不到时直接失败。
func FindSubcommand(t *testing.T, root *cobra.Command, path ...string) *cobra.Command {
	t.Helper()
	cmd, _, err := root.Find(path)
	if err != nil {
		t.Fatalf("find command %v: %v", path, err)
	}
	if cmd == nil {
		t.Fatalf("command %v not found", path)
	}
	return cmd
}

// AssertFlagsExist 断言目标命令声明了所有预期选项。
func AssertFlagsExist(t *testing.T, cmd *cobra.Command, names ...string) {
	t.Helper()
	for _, name := range names {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("command %q missing expected flag --%s", cmd.CommandPath(), name)
		}
	}
}
