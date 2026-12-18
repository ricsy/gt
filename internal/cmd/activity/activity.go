package activity

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type eventsInput struct {
	Username string `json:"username,omitempty"`
	Repo     string `json:"repo,omitempty"`
	Org      string `json:"org,omitempty"`
	Public   bool   `json:"public,omitempty"`
	Received bool   `json:"received,omitempty"`
	Network  bool   `json:"network,omitempty"`
	PerPage  int    `json:"per_page,omitempty"`
	PrevID   int    `json:"prev_id,omitempty"`
}

type watchListInput struct {
	Username string `json:"username,omitempty"`
	Page     int    `json:"page,omitempty"`
	PerPage  int    `json:"per_page,omitempty"`
	PrevID   int    `json:"prev_id,omitempty"`
}

type repoInput struct {
	Repo string `json:"repo,omitempty"`
}

type subscribersInput struct {
	Repo    string `json:"repo,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
}

func decodeRepoInput(values surface.CLIValues) (repoInput, error) {
	return repoInput{
		Repo: surfacecli.StringOption(values.Options, "repo"),
	}, nil
}

func defineWatchMutationCommand(
	id, summary, subcmd, planVerb, resultVerb string,
	mutate func(*api.Client, string, string) error,
) surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoInput, surfacecli.ActionResult]{
		ID:      id,
		Summary: summary,
		Path:    []string{"activity", "watch", subcmd},
		Effects: []surface.Effect{surface.EffectExecute},
		Options: []surface.CLIOption{surfacecli.RepoOption("")},
		Decode:  decodeRepoInput,
		PlanSummary: func(input repoInput) string {
			if input.Repo != "" {
				return fmt.Sprintf("%s repository %s", planVerb, input.Repo)
			}
			return fmt.Sprintf("%s repository", planVerb)
		},
		Execute: func(input repoInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := mutate(client, owner, repoName); err != nil {
				return surfacecli.ActionResult{}, err
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("%s %s/%s\n", resultVerb, owner, repoName),
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

// SurfaceDeclarations 返回 activity 领域的全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[eventsInput, []api.Event]{
			ID:      "activity.events",
			Summary: "List activity events",
			Path:    []string{"activity", "events"},
			Arguments: []surface.CLIArgument{
				{Name: "username", Description: "Username", Required: false},
			},
			Options: append(surfacecli.CursorPaginationOptions("Cursor ID of the last event from the previous page"),
				surfacecli.RepoOption(""),
				surface.CLIOption{Name: "org", Description: "Organization login", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "public", Description: "List only public events", Kind: surface.CLIValueBool},
				surface.CLIOption{Name: "received", Description: "List received events for a user", Kind: surface.CLIValueBool},
				surface.CLIOption{Name: "network", Description: "List public network events for a repo", Kind: surface.CLIValueBool},
			),
			Decode: func(values surface.CLIValues) (eventsInput, error) {
				return eventsInput{
					Username: surfacecli.Argument(values, "username"),
					Repo:     surfacecli.StringOption(values.Options, "repo"),
					Org:      surfacecli.StringOption(values.Options, "org"),
					Public:   surfacecli.BoolOption(values.Options, "public"),
					Received: surfacecli.BoolOption(values.Options, "received"),
					Network:  surfacecli.BoolOption(values.Options, "network"),
					PerPage:  surfacecli.IntOption(values.Options, "per-page"),
					PrevID:   surfacecli.IntOption(values.Options, "prev-id"),
				}, nil
			},
			Handler: func(input eventsInput, execCtx surface.ExecutionContext) ([]api.Event, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				opts := api.ListEventsOptions{PrevID: input.PrevID, Limit: input.PerPage}

				switch {
				case input.Repo != "":
					owner, repoName, err := cmdruntime.ResolveRepo(input.Repo)
					if err != nil {
						return nil, err
					}
					if input.Network {
						return client.ListNetworkEvents(owner, repoName, opts)
					}
					return client.ListRepoEvents(owner, repoName, opts)
				case input.Org != "":
					return client.ListOrgEvents(input.Org, opts)
				case input.Username != "":
					if input.Received {
						return client.ListUserReceivedEvents(input.Username, input.Public, opts)
					}
					return client.ListUserEvents(input.Username, input.Public, opts)
				default:
					return nil, fmt.Errorf("specify [username], --repo, or --org")
				}
			},
			RenderText: func(events []api.Event, context surface.CLITextContext) error {
				for _, event := range events {
					if _, err := fmt.Fprintf(context.Writer, "%s\t%s\t%s\n", event.ID, event.Type, event.CreatedAt); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[watchListInput, []api.Repository]{
			ID:      "activity.watch.list",
			Summary: "List watched repositories",
			Path:    []string{"activity", "watch", "list"},
			Arguments: []surface.CLIArgument{
				{Name: "username", Description: "Username", Required: false},
			},
			Options: append(surfacecli.PaginationOptions(),
				surface.CLIOption{Name: "prev-id", Description: "Cursor ID of the last repository from the previous page (for [username])", Kind: surface.CLIValueInt},
			),
			Decode: func(values surface.CLIValues) (watchListInput, error) {
				return watchListInput{
					Username: surfacecli.Argument(values, "username"),
					Page:     surfacecli.IntOption(values.Options, "page"),
					PerPage:  surfacecli.IntOption(values.Options, "per-page"),
					PrevID:   surfacecli.IntOption(values.Options, "prev-id"),
				}, nil
			},
			Handler: func(input watchListInput, execCtx surface.ExecutionContext) ([]api.Repository, error) {
				if input.Username != "" && input.Page != 0 {
					return nil, fmt.Errorf("--page is not supported when listing another user's subscriptions (cursor-based pagination); use --prev-id and --per-page instead")
				}
				if input.Username == "" && input.PrevID != 0 {
					return nil, fmt.Errorf("--prev-id is only supported when listing another user's subscriptions; use --page and --per-page instead")
				}
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				if input.Username != "" {
					return client.ListUserSubscriptions(input.Username, api.ListUserSubscriptionsOptions{PrevID: input.PrevID, Limit: input.PerPage})
				}
				return client.ListSubscriptions(api.ListSubscriptionsOptions{Page: input.Page, PerPage: input.PerPage})
			},
			RenderText: func(repos []api.Repository, context surface.CLITextContext) error {
				for _, repo := range repos {
					if _, err := fmt.Fprintf(context.Writer, "%s\t%s\n", repo.FullName, repo.Description); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		defineWatchMutationCommand(
			"activity.watch.repo",
			"Watch a repository",
			"repo",
			"Watch",
			"Watching",
			func(client *api.Client, owner, repoName string) error {
				return client.WatchRepo(owner, repoName)
			},
		),
		defineWatchMutationCommand(
			"activity.watch.unwatch",
			"Unwatch a repository",
			"unwatch",
			"Unwatch",
			"Unwatched",
			func(client *api.Client, owner, repoName string) error {
				return client.UnwatchRepo(owner, repoName)
			},
		),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[subscribersInput, []api.User]{
			ID:      "activity.subscribers",
			Summary: "List repository watchers",
			Path:    []string{"activity", "subscribers"},
			Options: append(surfacecli.PaginationOptions(), surfacecli.RepoOption("")),
			Decode: func(values surface.CLIValues) (subscribersInput, error) {
				return subscribersInput{
					Repo:    surfacecli.StringOption(values.Options, "repo"),
					Page:    surfacecli.IntOption(values.Options, "page"),
					PerPage: surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Handler: func(input subscribersInput, execCtx surface.ExecutionContext) ([]api.User, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				return client.ListSubscribers(owner, repoName, api.ListSubscribersOptions{
					Page:    input.Page,
					PerPage: input.PerPage,
				})
			},
			RenderText: func(users []api.User, context surface.CLITextContext) error {
				for _, user := range users {
					if _, err := fmt.Fprintf(context.Writer, "%s\t%s\n", user.Login, user.Name); err != nil {
						return err
					}
				}
				return nil
			},
		}),
	}
}
