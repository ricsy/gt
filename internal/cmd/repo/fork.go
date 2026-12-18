package repo

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type repoForkListInput struct {
	Repo    string `json:"repo,omitempty"`
	Sort    string `json:"sort,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
}

type repoForkCreateInput struct {
	Repo string `json:"repo,omitempty"`
}

func repoForkSurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoForkListInput, []api.ForkRepository]{
			ID:      "repo.fork.list",
			Summary: "List repository forks",
			Path:    []string{"repo", "fork", "list"},
			Options: append(
				[]surface.CLIOption{
					surfacecli.RepoOption(""),
					{Name: "sort", Description: "Sort by: newest, oldest, stargazers", Kind: surface.CLIValueString},
				},
				surfacecli.PaginationOptions()...,
			),
			Decode: func(values surface.CLIValues) (repoForkListInput, error) {
				return repoForkListInput{
					Repo:    surfacecli.StringOption(values.Options, "repo"),
					Sort:    surfacecli.StringOption(values.Options, "sort"),
					Page:    surfacecli.IntOption(values.Options, "page"),
					PerPage: surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Handler: func(input repoForkListInput, execCtx surface.ExecutionContext) ([]api.ForkRepository, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				forks, err := client.ListForks(owner, repoName, api.ListForksOptions{
					Sort:    input.Sort,
					Page:    input.Page,
					PerPage: input.PerPage,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to list forks: %w", err)
				}
				return forks, nil
			},
			RenderText: func(forks []api.ForkRepository, context surface.CLITextContext) error {
				for _, fork := range forks {
					_, _ = fmt.Fprintf(context.Writer, "%s\n", fork.FullName)
				}
				return nil
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoForkCreateInput, *api.ForkRepository]{
			ID:      "repo.fork.create",
			Summary: "Fork a repository",
			Path:    []string{"repo", "fork", "create"},
			Effects: []surface.Effect{surface.EffectExecute},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (repoForkCreateInput, error) {
				return repoForkCreateInput{
					Repo: surfacecli.StringOption(values.Options, "repo"),
				}, nil
			},
			PlanSummary: func(input repoForkCreateInput) string {
				if input.Repo != "" {
					return fmt.Sprintf("Fork repository %s", input.Repo)
				}
				return "Fork repository"
			},
			Execute: func(input repoForkCreateInput, execCtx surface.ExecutionContext) (*api.ForkRepository, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				fork, err := client.ForkRepository(owner, repoName)
				if err != nil {
					return nil, fmt.Errorf("failed to fork repository: %w", err)
				}
				return fork, nil
			},
			RenderText: func(fork *api.ForkRepository, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Forked: %s\n", fork.HTMLURL)
				return err
			},
		}),
	}
}
