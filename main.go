package main

import (
	"os"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmd"
	"github.com/ricsy/gt/internal/cmdruntime"
)

func main() {
	if handled, code := cmdruntime.HandleInternalGitAskPass(os.Args[1:], os.Stdout); handled {
		os.Exit(code)
	}
	if err := cmd.Execute(); err != nil {
		os.Exit(cobraadapter.ExitCode(err))
	}
}
