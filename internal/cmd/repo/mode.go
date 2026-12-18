package repo

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/config"
)

type repoModeEmptyInput struct{}

type repoModeOrgInput struct {
	Namespace string `json:"namespace"`
}

type repoModeOutput struct {
	Mode        string `json:"mode"`
	Namespace   string `json:"namespace,omitempty"`
	Description string `json:"description"`
}

func renderRepoModeText(output repoModeOutput, context surface.CLITextContext) error {
	_, err := fmt.Fprintf(context.Writer, "Repo scope mode: %s\n", output.Description)
	return err
}

func repoModeSurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoModeEmptyInput, repoModeOutput]{
			ID:      "repo.mode.show",
			Summary: "Show active repository scope mode",
			Path:    []string{"repo", "mode", "show"},
			Effects: []surface.Effect{surface.EffectRead},
			Decode: func(_ surface.CLIValues) (repoModeEmptyInput, error) {
				return repoModeEmptyInput{}, nil
			},
			Handler: func(_ repoModeEmptyInput, _ surface.ExecutionContext) (repoModeOutput, error) {
				scope, err := cmdruntime.LoadRepoScope()
				if err != nil {
					return repoModeOutput{}, err
				}
				return repoModeOutput{
					Mode:        scope.Mode,
					Namespace:   scope.Namespace,
					Description: cmdruntime.DescribeRepoScope(scope),
				}, nil
			},
			RenderText: renderRepoModeText,
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoModeEmptyInput, repoModeOutput]{
			ID:      "repo.mode.personal",
			Summary: "Lock repository operations to the authenticated user",
			Path:    []string{"repo", "mode", "personal"},
			Effects: []surface.Effect{surface.EffectWrite},
			Decode: func(_ surface.CLIValues) (repoModeEmptyInput, error) {
				return repoModeEmptyInput{}, nil
			},
			PlanSummary: func(_ repoModeEmptyInput) string {
				return "Lock repository scope mode to personal"
			},
			Execute: func(_ repoModeEmptyInput, _ surface.ExecutionContext) (repoModeOutput, error) {
				cfg, err := config.LoadConfig()
				if err != nil {
					return repoModeOutput{}, err
				}
				cfg.RepoScopeMode = cmdruntime.RepoScopeModePersonal
				cfg.RepoScopeNamespace = ""
				if err := config.SaveConfig(cfg); err != nil {
					return repoModeOutput{}, err
				}
				return repoModeOutput{
					Mode:        cmdruntime.RepoScopeModePersonal,
					Description: cmdruntime.RepoScopeModePersonal,
				}, nil
			},
			RenderText: renderRepoModeText,
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoModeOrgInput, repoModeOutput]{
			ID:      "repo.mode.org",
			Summary: "Lock repository operations to an organization namespace",
			Path:    []string{"repo", "mode", "org"},
			Effects: []surface.Effect{surface.EffectWrite},
			Arguments: []surface.CLIArgument{
				{Name: "namespace", Description: "Organization namespace", Required: true},
			},
			Decode: func(values surface.CLIValues) (repoModeOrgInput, error) {
				return repoModeOrgInput{
					Namespace: surfacecli.Argument(values, "namespace"),
				}, nil
			},
			PlanSummary: func(input repoModeOrgInput) string {
				return fmt.Sprintf("Lock repository scope mode to org %s", input.Namespace)
			},
			Execute: func(input repoModeOrgInput, _ surface.ExecutionContext) (repoModeOutput, error) {
				cfg, err := config.LoadConfig()
				if err != nil {
					return repoModeOutput{}, err
				}
				cfg.RepoScopeMode = cmdruntime.RepoScopeModeOrg
				cfg.RepoScopeNamespace = input.Namespace
				if err := config.SaveConfig(cfg); err != nil {
					return repoModeOutput{}, err
				}
				return repoModeOutput{
					Mode:        cmdruntime.RepoScopeModeOrg,
					Namespace:   input.Namespace,
					Description: fmt.Sprintf("%s:%s", cmdruntime.RepoScopeModeOrg, input.Namespace),
				}, nil
			},
			RenderText: renderRepoModeText,
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoModeEmptyInput, repoModeOutput]{
			ID:      "repo.mode.clear",
			Summary: "Clear repository scope mode",
			Path:    []string{"repo", "mode", "clear"},
			Effects: []surface.Effect{surface.EffectWrite},
			Decode: func(_ surface.CLIValues) (repoModeEmptyInput, error) {
				return repoModeEmptyInput{}, nil
			},
			PlanSummary: func(_ repoModeEmptyInput) string {
				return "Clear repository scope mode"
			},
			Execute: func(_ repoModeEmptyInput, _ surface.ExecutionContext) (repoModeOutput, error) {
				cfg, err := config.LoadConfig()
				if err != nil {
					return repoModeOutput{}, err
				}
				cfg.RepoScopeMode = ""
				cfg.RepoScopeNamespace = ""
				if err := config.SaveConfig(cfg); err != nil {
					return repoModeOutput{}, err
				}
				return repoModeOutput{
					Mode:        cmdruntime.RepoScopeModeNone,
					Description: "none",
				}, nil
			},
			RenderText: renderRepoModeText,
		}),
	}
}
