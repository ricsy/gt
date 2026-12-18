// Package config 提供本地配置读写与列表命令的声明与执行逻辑。
package config

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	pkgconfig "github.com/ricsy/gt/pkg/config"
)

func validateConfigSetInput(input configSetInput) error {
	switch input.Key {
	case "default_repo", "default_owner", "default_host", "repo_scope_namespace":
		return nil
	case "repo_scope_mode":
		switch input.Value {
		case cmdruntime.RepoScopeModeNone, cmdruntime.RepoScopeModePersonal, cmdruntime.RepoScopeModeOrg:
			return nil
		default:
			return fmt.Errorf("invalid repo_scope_mode %q: expected personal, org, or empty", input.Value)
		}
	default:
		return fmt.Errorf("unknown key: %s", input.Key)
	}
}

type configGetInput struct {
	Key string `json:"key"`
}

type configGetOutput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type configSetInput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type configListInput struct{}

type configListOutput struct {
	DefaultRepo        string `json:"default_repo"`
	DefaultOwner       string `json:"default_owner"`
	DefaultHost        string `json:"default_host"`
	RepoScopeMode      string `json:"repo_scope_mode"`
	RepoScopeNamespace string `json:"repo_scope_namespace"`
}

// SurfaceDeclarations 返回 config 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[configGetInput, configGetOutput]{
			ID:      "config.get",
			Summary: "Get a configuration value",
			Path:    []string{"config", "get"},
			Effects: []surface.Effect{surface.EffectRead},
			Arguments: []surface.CLIArgument{
				{Name: "key", Description: "Configuration key", Required: true},
			},
			Decode: func(values surface.CLIValues) (configGetInput, error) {
				return configGetInput{Key: surfacecli.Argument(values, "key")}, nil
			},
			Handler: func(input configGetInput, _ surface.ExecutionContext) (configGetOutput, error) {
				cfg, err := pkgconfig.LoadConfig()
				if err != nil {
					return configGetOutput{}, err
				}
				var val string
				switch input.Key {
				case "default_repo":
					val = cfg.DefaultRepo
				case "default_owner":
					val = cfg.DefaultOwner
				case "default_host":
					val = cfg.DefaultHost
				case "repo_scope_mode":
					val = cfg.RepoScopeMode
				case "repo_scope_namespace":
					val = cfg.RepoScopeNamespace
				default:
					return configGetOutput{}, fmt.Errorf("unknown key: %s", input.Key)
				}
				return configGetOutput{Key: input.Key, Value: val}, nil
			},
			RenderText: func(output configGetOutput, context surface.CLITextContext) error {
				_, err := fmt.Fprintln(context.Writer, output.Value)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[configSetInput, configGetOutput]{
			ID:      "config.set",
			Summary: "Set a configuration value",
			Path:    []string{"config", "set"},
			Effects: []surface.Effect{surface.EffectWrite},
			Arguments: []surface.CLIArgument{
				{Name: "key", Description: "Configuration key", Required: true},
				{Name: "value", Description: "Configuration value", Required: true},
			},
			Decode: func(values surface.CLIValues) (configSetInput, error) {
				return configSetInput{
					Key:   surfacecli.Argument(values, "key"),
					Value: surfacecli.Argument(values, "value"),
				}, nil
			},
			Validate: validateConfigSetInput,
			PlanSummary: func(input configSetInput) string {
				return fmt.Sprintf("Set config %s", input.Key)
			},
			Execute: func(input configSetInput, _ surface.ExecutionContext) (configGetOutput, error) {
				cfg, err := pkgconfig.LoadConfig()
				if err != nil {
					return configGetOutput{}, err
				}
				switch input.Key {
				case "default_repo":
					cfg.DefaultRepo = input.Value
				case "default_owner":
					cfg.DefaultOwner = input.Value
				case "default_host":
					cfg.DefaultHost = input.Value
				case "repo_scope_mode":
					cfg.RepoScopeMode = input.Value
				case "repo_scope_namespace":
					cfg.RepoScopeNamespace = input.Value
				default:
					return configGetOutput{}, fmt.Errorf("unknown key: %s", input.Key)
				}
				if err := pkgconfig.SaveConfig(cfg); err != nil {
					return configGetOutput{}, err
				}
				return configGetOutput(input), nil
			},
			RenderText: func(output configGetOutput, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Set %s = %s\n", output.Key, output.Value)
				return err
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[configListInput, configListOutput]{
			ID:      "config.list",
			Summary: "List all configuration values",
			Path:    []string{"config", "list"},
			Effects: []surface.Effect{surface.EffectRead},
			Decode: func(_ surface.CLIValues) (configListInput, error) {
				return configListInput{}, nil
			},
			Handler: func(_ configListInput, _ surface.ExecutionContext) (configListOutput, error) {
				cfg, err := pkgconfig.LoadConfig()
				if err != nil {
					return configListOutput{}, err
				}
				return configListOutput{
					DefaultRepo:        cfg.DefaultRepo,
					DefaultOwner:       cfg.DefaultOwner,
					DefaultHost:        cfg.DefaultHost,
					RepoScopeMode:      cfg.RepoScopeMode,
					RepoScopeNamespace: cfg.RepoScopeNamespace,
				}, nil
			},
			RenderText: func(output configListOutput, context surface.CLITextContext) error {
				_, _ = fmt.Fprintf(context.Writer, "default_repo: %s\n", output.DefaultRepo)
				_, _ = fmt.Fprintf(context.Writer, "default_owner: %s\n", output.DefaultOwner)
				_, _ = fmt.Fprintf(context.Writer, "default_host: %s\n", output.DefaultHost)
				_, _ = fmt.Fprintf(context.Writer, "repo_scope_mode: %s\n", output.RepoScopeMode)
				_, _ = fmt.Fprintf(context.Writer, "repo_scope_namespace: %s\n", output.RepoScopeNamespace)
				return nil
			},
		}),
	}
}
