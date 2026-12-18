package cmd

import (
	"fmt"
	"os"

	surface "github.com/ricsy/command-surface-go"
	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/spf13/cobra"
)

var version = "0.1.0-beta"

type versionInput struct{}

type versionOutput struct {
	Version string `json:"version"`
}

func versionSurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[versionInput, versionOutput]{
			ID:      "gt.version",
			Summary: "Print version",
			Path:    []string{"version"},
			Effects: []surface.Effect{surface.EffectRead},
			Decode: func(_ surface.CLIValues) (versionInput, error) {
				return versionInput{}, nil
			},
			Handler: func(_ versionInput, _ surface.ExecutionContext) (versionOutput, error) {
				return versionOutput{Version: version}, nil
			},
			RenderText: func(output versionOutput, context surface.CLITextContext) error {
				_, err := fmt.Fprintln(context.Writer, "gt version", output.Version)
				return err
			},
		}),
	}
}

// NewRootCommand 从冻结 Surface 创建唯一的发布命令树。
func NewRootCommand() *cobra.Command {
	frozen, err := NewSurface()
	if err != nil {
		panic(fmt.Sprintf("build command surface: %v", err))
	}
	workspaceRoot, err := os.Getwd()
	if err != nil {
		workspaceRoot = "."
	}
	root, err := NewSurfaceRootCommand(frozen, cobraadapter.Options{
		ExecutionContext: surface.ExecutionContext{WorkspaceRoot: workspaceRoot},
	})
	if err != nil {
		panic(fmt.Sprintf("build Cobra adapter: %v", err))
	}
	return root
}

// Execute 构建并执行 CLI 根命令。
func Execute() error {
	root := NewRootCommand()
	if err := root.Execute(); err != nil {
		cobraadapter.WriteError(root.ErrOrStderr(), err)
		return err
	}
	return nil
}
