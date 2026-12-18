package cmd

import (
	surface "github.com/ricsy/command-surface-go"
	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	activitycmd "github.com/ricsy/gt/internal/cmd/activity"
	apicmd "github.com/ricsy/gt/internal/cmd/api"
	authcmd "github.com/ricsy/gt/internal/cmd/auth"
	checkcmd "github.com/ricsy/gt/internal/cmd/check"
	configcmd "github.com/ricsy/gt/internal/cmd/config"
	emailcmd "github.com/ricsy/gt/internal/cmd/email"
	enterprisecmd "github.com/ricsy/gt/internal/cmd/enterprise"
	gistcmd "github.com/ricsy/gt/internal/cmd/gist"
	gitdatacmd "github.com/ricsy/gt/internal/cmd/gitdata"
	issuecmd "github.com/ricsy/gt/internal/cmd/issue"
	labelcmd "github.com/ricsy/gt/internal/cmd/label"
	milestonecmd "github.com/ricsy/gt/internal/cmd/milestone"
	notificationcmd "github.com/ricsy/gt/internal/cmd/notification"
	orgcmd "github.com/ricsy/gt/internal/cmd/org"
	prcmd "github.com/ricsy/gt/internal/cmd/pr"
	releasecmd "github.com/ricsy/gt/internal/cmd/release"
	repocmd "github.com/ricsy/gt/internal/cmd/repo"
	repostatscmd "github.com/ricsy/gt/internal/cmd/repostats"
	searchcmd "github.com/ricsy/gt/internal/cmd/search"
	tocmd "github.com/ricsy/gt/internal/cmd/to"
	usercmd "github.com/ricsy/gt/internal/cmd/user"
	webhookcmd "github.com/ricsy/gt/internal/cmd/webhook"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/pkg/api"
	"github.com/spf13/cobra"
)

// NewSurface 从显式声明构建不可变命令表面。
func NewSurface() (*surface.Surface, error) {
	builder := surface.NewBuilder()
	declarations := make([]surface.Declaration, 0, 160)
	declarations = append(declarations, versionSurfaceDeclarations()...)
	declarations = append(declarations, apicmd.SurfaceDeclarations()...)
	declarations = append(declarations, tocmd.SurfaceDeclarations()...)
	declarations = append(declarations, configcmd.SurfaceDeclarations()...)
	declarations = append(declarations, authcmd.SurfaceDeclarations()...)
	declarations = append(declarations, checkcmd.SurfaceDeclarations()...)
	declarations = append(declarations, repocmd.SurfaceDeclarations()...)
	declarations = append(declarations, issuecmd.SurfaceDeclarations()...)
	declarations = append(declarations, prcmd.SurfaceDeclarations()...)
	declarations = append(declarations, labelcmd.SurfaceDeclarations()...)
	declarations = append(declarations, milestonecmd.SurfaceDeclarations()...)
	declarations = append(declarations, releasecmd.SurfaceDeclarations()...)
	declarations = append(declarations, orgcmd.SurfaceDeclarations()...)
	declarations = append(declarations, usercmd.SurfaceDeclarations()...)
	declarations = append(declarations, emailcmd.SurfaceDeclarations()...)
	declarations = append(declarations, enterprisecmd.SurfaceDeclarations()...)
	declarations = append(declarations, gistcmd.SurfaceDeclarations()...)
	declarations = append(declarations, gitdatacmd.SurfaceDeclarations()...)
	declarations = append(declarations, activitycmd.SurfaceDeclarations()...)
	declarations = append(declarations, notificationcmd.SurfaceDeclarations()...)
	declarations = append(declarations, repostatscmd.SurfaceDeclarations()...)
	declarations = append(declarations, searchcmd.SurfaceDeclarations()...)
	declarations = append(declarations, webhookcmd.SurfaceDeclarations()...)
	if err := builder.Register(declarations...); err != nil {
		return nil, err
	}
	return builder.Build()
}

// NewSurfaceRootCommand 从冻结声明构造发布用根命令。
func NewSurfaceRootCommand(frozen *surface.Surface, options cobraadapter.Options) (*cobra.Command, error) {
	options.Use = "gt"
	options.Short = "gt is a CLI for Gitee"
	options.Long = "Gitee's command line tool."
	options.Groups = surfaceGroups()
	options.ExecutionOptions.Interactive = true

	root, err := cobraadapter.New(frozen, options)
	if err != nil {
		return nil, err
	}
	root.Version = version
	root.PersistentFlags().StringVar(&cmdruntime.CommandHost, "host", "", "Git host (defaults to configured host or gitee.com)")
	root.PersistentFlags().StringVar(&cmdruntime.CommandEnvFile, "env-file", "", "Environment file to load before executing the command")
	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		cmdruntime.RequestTimeout = api.DefaultTimeout
		if timeoutFlag := cmd.Root().PersistentFlags().Lookup(surface.CLIOptionTimeout); timeoutFlag != nil && timeoutFlag.Changed {
			if timeoutValue, parseErr := cmd.Root().PersistentFlags().GetDuration(surface.CLIOptionTimeout); parseErr == nil && timeoutValue > 0 {
				cmdruntime.RequestTimeout = timeoutValue
			}
		}
		return cmdruntime.LoadCommandEnvFile()
	}
	return root, nil
}

func surfaceGroups() []cobraadapter.Group {
	return []cobraadapter.Group{
		{Path: []string{"activity"}, Short: "Manage activity events and watches", RunHelp: true},
		{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
		{Path: []string{"auth"}, Short: "Manage git authentication", Long: "Manage authentication for git hosts.", RunHelp: true},
		{Path: []string{"check"}, Short: "Manage check runs", Long: "Commands for managing Gitee check runs", RunHelp: true},
		{Path: []string{"config"}, Short: "Manage gt configuration", Long: "Manage gt configuration settings.", RunHelp: true},
		{Path: []string{"email"}, Short: "Manage user emails", RunHelp: true},
		{Path: []string{"enterprise"}, Short: "Manage enterprises", RunHelp: true},
		{Path: []string{"enterprise", "member"}, Short: "Manage enterprise members", RunHelp: true},
		{Path: []string{"gist"}, Short: "Manage gists", RunHelp: true},
		{Path: []string{"gist", "comment"}, Short: "Manage gist comments", RunHelp: true},
		{Path: []string{"gitdata"}, Short: "Manage git data objects", RunHelp: true},
		{Path: []string{"issue"}, Short: "Manage issues", RunHelp: true},
		{Path: []string{"label"}, Short: "Manage labels", RunHelp: true},
		{Path: []string{"label", "enterprise"}, Short: "Manage enterprise labels", RunHelp: true},
		{Path: []string{"label", "issue"}, Short: "Manage issue labels", RunHelp: true},
		{Path: []string{"label", "project"}, Short: "Manage project labels", RunHelp: true},
		{Path: []string{"milestone"}, Short: "Manage milestones", RunHelp: true},
		{Path: []string{"notification"}, Short: "Manage notifications", RunHelp: true},
		{Path: []string{"notification", "message"}, Short: "Manage private messages", RunHelp: true},
		{Path: []string{"notification", "repo"}, Short: "Manage repository notifications", RunHelp: true},
		{Path: []string{"notification", "thread"}, Short: "Manage notification threads", RunHelp: true},
		{Path: []string{"org"}, Short: "Manage organizations", RunHelp: true},
		{Path: []string{"pr"}, Short: "Manage pull requests", RunHelp: true},
		{Path: []string{"release"}, Short: "Manage releases", RunHelp: true},
		{Path: []string{"repo"}, Short: "Manage repositories", RunHelp: true},
		{Path: []string{"repo", "branch"}, Short: "Manage repository branches", RunHelp: true},
		{Path: []string{"repo", "collaborator"}, Short: "Manage repository collaborators", RunHelp: true},
		{Path: []string{"repo", "fork"}, Short: "Manage repository forks", RunHelp: true},
		{Path: []string{"repo", "mode"}, Short: "Manage repository namespace scope mode", RunHelp: true},
		{Path: []string{"repostats"}, Short: "View repository statistics", RunHelp: true},
		{Path: []string{"search"}, Short: "Search Gitee resources", RunHelp: true},
		{Path: []string{"user"}, Short: "Manage users", RunHelp: true},
		{Path: []string{"user", "key"}, Short: "Manage SSH keys", RunHelp: true},
		{Path: []string{"user", "namespace"}, Short: "Manage namespaces", RunHelp: true},
		{Path: []string{"webhook"}, Short: "Manage webhooks", RunHelp: true},
	}
}
