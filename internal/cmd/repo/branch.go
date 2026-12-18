package repo

import (
	"fmt"
	"io"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type repoBranchListInput struct {
	Repo      string `json:"repo,omitempty"`
	Sort      string `json:"sort,omitempty"`
	Direction string `json:"direction,omitempty"`
	Page      int    `json:"page,omitempty"`
	PerPage   int    `json:"per_page,omitempty"`
}

type repoBranchTargetInput struct {
	Repo   string `json:"repo,omitempty"`
	Branch string `json:"branch"`
}

type repoBranchCreateInput struct {
	Repo   string `json:"repo,omitempty"`
	Branch string `json:"branch"`
	Refs   string `json:"refs,omitempty"`
}

func repoBranchSurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoBranchListInput, []api.Branch]{
			ID:      "repo.branch.list",
			Summary: "List repository branches",
			Path:    []string{"repo", "branch", "list"},
			Options: append(
				[]surface.CLIOption{
					surfacecli.RepoOption(""),
					{Name: "sort", Description: "Sort by: name or updated", Kind: surface.CLIValueString},
					{Name: "direction", Description: "Sort direction: asc or desc", Kind: surface.CLIValueString},
				},
				surfacecli.PaginationOptions()...,
			),
			Decode: func(values surface.CLIValues) (repoBranchListInput, error) {
				return repoBranchListInput{
					Repo:      surfacecli.StringOption(values.Options, "repo"),
					Sort:      surfacecli.StringOption(values.Options, "sort"),
					Direction: surfacecli.StringOption(values.Options, "direction"),
					Page:      surfacecli.IntOption(values.Options, "page"),
					PerPage:   surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Handler: func(input repoBranchListInput, execCtx surface.ExecutionContext) ([]api.Branch, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				branches, err := client.ListBranches(owner, repoName, api.ListBranchesOptions{
					Sort:      input.Sort,
					Direction: input.Direction,
					Page:      input.Page,
					PerPage:   input.PerPage,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to list branches: %w", err)
				}
				return branches, nil
			},
			RenderText: func(branches []api.Branch, context surface.CLITextContext) error {
				for _, branch := range branches {
					if err := writeBranch(context.Writer, branch.Name, branch.Commit.SHA, branch.Protected); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoBranchTargetInput, *api.CompleteBranch]{
			ID:      "repo.branch.view",
			Summary: "View a repository branch",
			Path:    []string{"repo", "branch", "view"},
			Arguments: []surface.CLIArgument{
				{Name: "branch", Description: "Branch name", Required: true},
			},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (repoBranchTargetInput, error) {
				return repoBranchTargetInput{
					Repo:   surfacecli.StringOption(values.Options, "repo"),
					Branch: surfacecli.Argument(values, "branch"),
				}, nil
			},
			Handler: func(input repoBranchTargetInput, execCtx surface.ExecutionContext) (*api.CompleteBranch, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				branch, err := client.GetBranch(owner, repoName, input.Branch)
				if err != nil {
					return nil, fmt.Errorf("failed to get branch: %w", err)
				}
				return branch, nil
			},
			RenderText: func(branch *api.CompleteBranch, context surface.CLITextContext) error {
				return writeBranch(context.Writer, branch.Name, branch.Commit.SHA, branch.Protected)
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoBranchCreateInput, *api.CompleteBranch]{
			ID:      "repo.branch.create",
			Summary: "Create a repository branch",
			Path:    []string{"repo", "branch", "create"},
			Effects: []surface.Effect{surface.EffectExecute},
			Arguments: []surface.CLIArgument{
				{Name: "branch", Description: "Branch name", Required: true},
			},
			Options: []surface.CLIOption{
				surfacecli.RepoOption(""),
				{Name: "refs", Description: "Starting ref", Kind: surface.CLIValueString, Default: repoPrimaryBranch},
			},
			Decode: func(values surface.CLIValues) (repoBranchCreateInput, error) {
				return repoBranchCreateInput{
					Repo:   surfacecli.StringOption(values.Options, "repo"),
					Branch: surfacecli.Argument(values, "branch"),
					Refs:   surfacecli.StringOption(values.Options, "refs"),
				}, nil
			},
			PlanSummary: func(input repoBranchCreateInput) string {
				return fmt.Sprintf("Create branch %s from %s", input.Branch, input.Refs)
			},
			Execute: func(input repoBranchCreateInput, execCtx surface.ExecutionContext) (*api.CompleteBranch, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				branch, err := client.CreateBranch(owner, repoName, api.CreateBranchOptions{
					Refs:       input.Refs,
					BranchName: input.Branch,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to create branch: %w", err)
				}
				return branch, nil
			},
			RenderText: func(branch *api.CompleteBranch, context surface.CLITextContext) error {
				return writeBranch(context.Writer, branch.Name, branch.Commit.SHA, branch.Protected)
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoBranchTargetInput, *api.CompleteBranch]{
			ID:      "repo.branch.protect",
			Summary: "Protect a repository branch",
			Path:    []string{"repo", "branch", "protect"},
			Effects: []surface.Effect{surface.EffectExecute},
			Arguments: []surface.CLIArgument{
				{Name: "branch", Description: "Branch name", Required: true},
			},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (repoBranchTargetInput, error) {
				return repoBranchTargetInput{
					Repo:   surfacecli.StringOption(values.Options, "repo"),
					Branch: surfacecli.Argument(values, "branch"),
				}, nil
			},
			PlanSummary: func(input repoBranchTargetInput) string {
				return fmt.Sprintf("Protect branch %s", input.Branch)
			},
			Execute: func(input repoBranchTargetInput, execCtx surface.ExecutionContext) (*api.CompleteBranch, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				branch, err := client.ProtectBranch(owner, repoName, input.Branch)
				if err != nil {
					return nil, fmt.Errorf("failed to protect branch: %w", err)
				}
				return branch, nil
			},
			RenderText: func(branch *api.CompleteBranch, context surface.CLITextContext) error {
				return writeBranch(context.Writer, branch.Name, branch.Commit.SHA, branch.Protected)
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoBranchTargetInput, surfacecli.ActionResult]{
			ID:      "repo.branch.unprotect",
			Summary: "Remove branch protection",
			Path:    []string{"repo", "branch", "unprotect"},
			Effects: []surface.Effect{surface.EffectExecute},
			Arguments: []surface.CLIArgument{
				{Name: "branch", Description: "Branch name", Required: true},
			},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (repoBranchTargetInput, error) {
				return repoBranchTargetInput{
					Repo:   surfacecli.StringOption(values.Options, "repo"),
					Branch: surfacecli.Argument(values, "branch"),
				}, nil
			},
			PlanSummary: func(input repoBranchTargetInput) string {
				return fmt.Sprintf("Remove protection from branch %s", input.Branch)
			},
			Execute: func(input repoBranchTargetInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				if err := client.UnprotectBranch(owner, repoName, input.Branch); err != nil {
					return surfacecli.ActionResult{}, fmt.Errorf("failed to unprotect branch: %w", err)
				}
				return surfacecli.ActionResult{
					Message: fmt.Sprintf("Unprotected branch: %s\n", input.Branch),
					Data:    map[string]string{"branch": input.Branch},
				}, nil
			},
			RenderText: surfacecli.RenderMessageText,
		}),
	}
}

func writeBranch(w io.Writer, name, commit string, protected bool) error {
	protection := "unprotected"
	if protected {
		protection = "protected"
	}
	_, err := fmt.Fprintf(w, "%s\t%s\t%s\n", name, commit, protection)
	return err
}
