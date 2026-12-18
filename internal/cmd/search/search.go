package search

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type reposInput struct {
	Q        string `json:"q"`
	Owner    string `json:"owner,omitempty"`
	Language string `json:"language,omitempty"`
	Sort     string `json:"sort,omitempty"`
	Order    string `json:"order,omitempty"`
	Fork     bool   `json:"fork,omitempty"`
	Page     int    `json:"page,omitempty"`
	PerPage  int    `json:"per_page,omitempty"`
}

type issuesInput struct {
	Q        string `json:"q"`
	Owner    string `json:"owner,omitempty"`
	Repo     string `json:"repo,omitempty"`
	Language string `json:"language,omitempty"`
	Label    string `json:"label,omitempty"`
	State    string `json:"state,omitempty"`
	Author   string `json:"author,omitempty"`
	Assignee string `json:"assignee,omitempty"`
	Sort     string `json:"sort,omitempty"`
	Order    string `json:"order,omitempty"`
	Page     int    `json:"page,omitempty"`
	PerPage  int    `json:"per_page,omitempty"`
}

type usersInput struct {
	Q       string `json:"q"`
	Sort    string `json:"sort,omitempty"`
	Order   string `json:"order,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
}

func validateSearchQuery(q string) error {
	if q == "" {
		return fmt.Errorf("q is required: use --q")
	}
	return nil
}

func queryOption() surface.CLIOption {
	return surface.CLIOption{Name: "q", Description: "Search keyword (required)", Kind: surface.CLIValueString}
}

func sortOrderPaginationOptions(sortDesc string) []surface.CLIOption {
	return append([]surface.CLIOption{
		{Name: "sort", Description: sortDesc, Kind: surface.CLIValueString},
		{Name: "order", Description: "Sort order: asc, desc", Kind: surface.CLIValueString},
	}, surfacecli.PaginationOptions()...)
}

// SurfaceDeclarations 返回 search 领域的全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[reposInput, []api.Repository]{
			ID:      "search.repos",
			Summary: "Search repositories",
			Path:    []string{"search", "repos"},
			Options: append([]surface.CLIOption{
				queryOption(),
				{Name: "owner", Description: "Filter by owner", Kind: surface.CLIValueString},
				{Name: "language", Description: "Filter by language", Kind: surface.CLIValueString},
				{Name: "fork", Description: "Include forked repos", Kind: surface.CLIValueBool},
			}, sortOrderPaginationOptions("Sort by: last_push_at, stars_count, forks_count, watches_count")...),
			Decode: func(values surface.CLIValues) (reposInput, error) {
				return reposInput{
					Q:        surfacecli.StringOption(values.Options, "q"),
					Owner:    surfacecli.StringOption(values.Options, "owner"),
					Language: surfacecli.StringOption(values.Options, "language"),
					Sort:     surfacecli.StringOption(values.Options, "sort"),
					Order:    surfacecli.StringOption(values.Options, "order"),
					Fork:     surfacecli.BoolOption(values.Options, "fork"),
					Page:     surfacecli.IntOption(values.Options, "page"),
					PerPage:  surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Validate: func(input reposInput) error {
				return validateSearchQuery(input.Q)
			},
			Handler: func(input reposInput, execCtx surface.ExecutionContext) ([]api.Repository, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.SearchRepos(api.SearchReposOptions{
					Q:        input.Q,
					Owner:    input.Owner,
					Fork:     api.BoolPtr(input.Fork),
					Language: input.Language,
					Sort:     input.Sort,
					Order:    input.Order,
					Page:     input.Page,
					PerPage:  input.PerPage,
				})
			},
			RenderText: func(repos []api.Repository, context surface.CLITextContext) error {
				if len(repos) == 0 {
					_, err := fmt.Fprintln(context.Writer, "No repositories found")
					return err
				}
				for _, r := range repos {
					if _, err := fmt.Fprintf(context.Writer, "%s - %s\n", r.FullName, r.Description); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[issuesInput, []api.Issue]{
			ID:      "search.issues",
			Summary: "Search issues",
			Path:    []string{"search", "issues"},
			Options: append([]surface.CLIOption{
				queryOption(),
				{Name: "owner", Description: "Filter by owner", Kind: surface.CLIValueString},
				surfacecli.RepoOption("Filter by repo"),
				{Name: "language", Description: "Filter by language", Kind: surface.CLIValueString},
				{Name: "label", Description: "Filter by label", Kind: surface.CLIValueString},
				{Name: "state", Description: "Filter by state: open, progressing, closed, rejected", Kind: surface.CLIValueString},
				{Name: "author", Description: "Filter by author", Kind: surface.CLIValueString},
				{Name: "assignee", Description: "Filter by assignee", Kind: surface.CLIValueString},
			}, sortOrderPaginationOptions("Sort by: created_at, updated_at, notes_count")...),
			Decode: func(values surface.CLIValues) (issuesInput, error) {
				return issuesInput{
					Q:        surfacecli.StringOption(values.Options, "q"),
					Owner:    surfacecli.StringOption(values.Options, "owner"),
					Repo:     surfacecli.StringOption(values.Options, "repo"),
					Language: surfacecli.StringOption(values.Options, "language"),
					Label:    surfacecli.StringOption(values.Options, "label"),
					State:    surfacecli.StringOption(values.Options, "state"),
					Author:   surfacecli.StringOption(values.Options, "author"),
					Assignee: surfacecli.StringOption(values.Options, "assignee"),
					Sort:     surfacecli.StringOption(values.Options, "sort"),
					Order:    surfacecli.StringOption(values.Options, "order"),
					Page:     surfacecli.IntOption(values.Options, "page"),
					PerPage:  surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Validate: func(input issuesInput) error {
				return validateSearchQuery(input.Q)
			},
			Handler: func(input issuesInput, execCtx surface.ExecutionContext) ([]api.Issue, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.SearchIssues(api.SearchIssuesOptions{
					Q:        input.Q,
					Repo:     input.Repo,
					Language: input.Language,
					Label:    input.Label,
					State:    input.State,
					Author:   input.Author,
					Assignee: input.Assignee,
					Sort:     input.Sort,
					Order:    input.Order,
					Page:     input.Page,
					PerPage:  input.PerPage,
				})
			},
			RenderText: func(issues []api.Issue, context surface.CLITextContext) error {
				if len(issues) == 0 {
					_, err := fmt.Fprintln(context.Writer, "No issues found")
					return err
				}
				for _, i := range issues {
					if _, err := fmt.Fprintf(context.Writer, "#%s %s [%s]\n", i.Number, i.Title, i.State); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[usersInput, []api.User]{
			ID:      "search.users",
			Summary: "Search users",
			Path:    []string{"search", "users"},
			Options: append([]surface.CLIOption{queryOption()}, sortOrderPaginationOptions("Sort by: joined_at")...),
			Decode: func(values surface.CLIValues) (usersInput, error) {
				return usersInput{
					Q:       surfacecli.StringOption(values.Options, "q"),
					Sort:    surfacecli.StringOption(values.Options, "sort"),
					Order:   surfacecli.StringOption(values.Options, "order"),
					Page:    surfacecli.IntOption(values.Options, "page"),
					PerPage: surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Validate: func(input usersInput) error {
				return validateSearchQuery(input.Q)
			},
			Handler: func(input usersInput, execCtx surface.ExecutionContext) ([]api.User, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.SearchUsers(api.SearchUsersOptions{
					Q:       input.Q,
					Sort:    input.Sort,
					Order:   input.Order,
					Page:    input.Page,
					PerPage: input.PerPage,
				})
			},
			RenderText: func(users []api.User, context surface.CLITextContext) error {
				if len(users) == 0 {
					_, err := fmt.Fprintln(context.Writer, "No users found")
					return err
				}
				for _, u := range users {
					if _, err := fmt.Fprintf(context.Writer, "%s - %s\n", u.Login, u.Name); err != nil {
						return err
					}
				}
				return nil
			},
		}),
	}
}
