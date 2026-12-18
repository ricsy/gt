package activity

import (
	"fmt"
	"io"
	"strconv"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

const defaultActivityPerPage = 20

type eventsInput struct {
	Username string `json:"username,omitempty"`
	Repo     string `json:"repo,omitempty"`
	Org      string `json:"org,omitempty"`
	Public   bool   `json:"public,omitempty"`
	Received bool   `json:"received,omitempty"`
	Network  bool   `json:"network,omitempty"`
	PerPage  int    `json:"per_page,omitempty"`
	PrevID   int    `json:"prev_id,omitempty"`
	surfacecli.OutputControl
}

type watchListInput struct {
	Username string `json:"username,omitempty"`
	Page     int    `json:"page,omitempty"`
	PerPage  int    `json:"per_page,omitempty"`
	PrevID   int    `json:"prev_id,omitempty"`
	surfacecli.OutputControl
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
	eventsOptions := append(surfacecli.CursorPaginationOptions("Cursor ID of the last event from the previous page"),
		surfacecli.RepoOption(""),
		surface.CLIOption{Name: "org", Description: "Organization login", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "public", Description: "List only public events", Kind: surface.CLIValueBool},
		surface.CLIOption{Name: "received", Description: "List received events for a user", Kind: surface.CLIValueBool},
		surface.CLIOption{Name: "network", Description: "List public network events for a repo", Kind: surface.CLIValueBool},
	)
	eventsOptions = append(eventsOptions, surfacecli.OutputProjectionOptions()...)

	watchListOptions := append(surfacecli.PaginationOptions(),
		surface.CLIOption{Name: "prev-id", Description: "Cursor ID of the last repository from the previous page (for [username])", Kind: surface.CLIValueInt},
	)
	watchListOptions = append(watchListOptions, surfacecli.OutputProjectionOptions()...)

	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[eventsInput, surfacecli.ProjectedOutput[any]]{
			ID:      "activity.events",
			Summary: "List activity events",
			Path:    []string{"activity", "events"},
			Arguments: []surface.CLIArgument{
				{Name: "username", Description: "Username", Required: false},
			},
			Options: eventsOptions,
			Decode: func(values surface.CLIValues) (eventsInput, error) {
				return eventsInput{
					Username:      surfacecli.Argument(values, "username"),
					Repo:          surfacecli.StringOption(values.Options, "repo"),
					Org:           surfacecli.StringOption(values.Options, "org"),
					Public:        surfacecli.BoolOption(values.Options, "public"),
					Received:      surfacecli.BoolOption(values.Options, "received"),
					Network:       surfacecli.BoolOption(values.Options, "network"),
					PerPage:       surfacecli.IntOption(values.Options, "per-page"),
					PrevID:        surfacecli.IntOption(values.Options, "prev-id"),
					OutputControl: surfacecli.DecodeOutputControl(values),
				}, nil
			},
			Validate: func(input eventsInput) error {
				if err := surfacecli.ValidateOutputControl(input.OutputControl); err != nil {
					return err
				}
				if err := surfacecli.ValidatePagination(0, input.PerPage); err != nil {
					return err
				}
				if input.PrevID < 0 {
					return fmt.Errorf("--prev-id must be non-negative")
				}
				return nil
			},
			Handler: func(input eventsInput, execCtx surface.ExecutionContext) (surfacecli.ProjectedOutput[any], error) {
				perPage := input.PerPage
				if perPage <= 0 {
					perPage = defaultActivityPerPage
				}
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return surfacecli.ProjectedOutput[any]{}, err
				}
				opts := api.ListEventsOptions{PrevID: input.PrevID, Limit: perPage}

				var events []api.Event
				switch {
				case input.Repo != "":
					owner, repoName, err := cmdruntime.ResolveRepo(input.Repo)
					if err != nil {
						return surfacecli.ProjectedOutput[any]{}, err
					}
					if input.Network {
						events, err = client.ListNetworkEvents(owner, repoName, opts)
					} else {
						events, err = client.ListRepoEvents(owner, repoName, opts)
					}
					if err != nil {
						return surfacecli.ProjectedOutput[any]{}, err
					}
				case input.Org != "":
					events, err = client.ListOrgEvents(input.Org, opts)
					if err != nil {
						return surfacecli.ProjectedOutput[any]{}, err
					}
				case input.Username != "":
					if input.Received {
						events, err = client.ListUserReceivedEvents(input.Username, input.Public, opts)
					} else {
						events, err = client.ListUserEvents(input.Username, input.Public, opts)
					}
					if err != nil {
						return surfacecli.ProjectedOutput[any]{}, err
					}
				default:
					return surfacecli.ProjectedOutput[any]{}, fmt.Errorf("specify [username], --repo, or --org")
				}

				nextCursor := ""
				if len(events) > 0 {
					nextCursor = events[len(events)-1].ID
				}
				var result any
				if input.Full {
					result = surfacecli.NewCursorResult(events, perPage, nextCursor)
				} else {
					result = surfacecli.NewCursorResult(cmdruntime.SummarizeEvents(events), perPage, nextCursor)
				}
				return surfacecli.WrapProjectedOutput(result, input.Fields)
			},
			RenderText: func(output surfacecli.ProjectedOutput[any], context surface.CLITextContext) error {
				return renderEventsText(output.Value, context.Writer)
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[watchListInput, surfacecli.ProjectedOutput[any]]{
			ID:      "activity.watch.list",
			Summary: "List watched repositories",
			Path:    []string{"activity", "watch", "list"},
			Arguments: []surface.CLIArgument{
				{Name: "username", Description: "Username", Required: false},
			},
			Options: watchListOptions,
			Decode: func(values surface.CLIValues) (watchListInput, error) {
				return watchListInput{
					Username:      surfacecli.Argument(values, "username"),
					Page:          surfacecli.IntOption(values.Options, "page"),
					PerPage:       surfacecli.IntOption(values.Options, "per-page"),
					PrevID:        surfacecli.IntOption(values.Options, "prev-id"),
					OutputControl: surfacecli.DecodeOutputControl(values),
				}, nil
			},
			Validate: func(input watchListInput) error {
				if err := surfacecli.ValidateOutputControl(input.OutputControl); err != nil {
					return err
				}
				if input.Username != "" && input.Page != 0 {
					return fmt.Errorf("--page is not supported when listing another user's subscriptions (cursor-based pagination); use --prev-id and --per-page instead")
				}
				if input.Username == "" && input.PrevID != 0 {
					return fmt.Errorf("--prev-id is only supported when listing another user's subscriptions; use --page and --per-page instead")
				}
				if err := surfacecli.ValidatePagination(input.Page, input.PerPage); err != nil {
					return err
				}
				if input.PrevID < 0 {
					return fmt.Errorf("--prev-id must be non-negative")
				}
				return nil
			},
			Handler: func(input watchListInput, execCtx surface.ExecutionContext) (surfacecli.ProjectedOutput[any], error) {
				perPage := input.PerPage
				if perPage <= 0 {
					perPage = defaultActivityPerPage
				}
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return surfacecli.ProjectedOutput[any]{}, err
				}
				var result any
				if input.Username != "" {
					repos, err := client.ListUserSubscriptions(input.Username, api.ListUserSubscriptionsOptions{PrevID: input.PrevID, Limit: perPage})
					if err != nil {
						return surfacecli.ProjectedOutput[any]{}, err
					}
					nextCursor := ""
					if len(repos) > 0 && repos[len(repos)-1].ID > 0 {
						nextCursor = strconv.FormatInt(repos[len(repos)-1].ID, 10)
					}
					if input.Full {
						result = surfacecli.NewCursorResult(repos, perPage, nextCursor)
					} else {
						result = surfacecli.NewCursorResult(cmdruntime.SummarizeRepos(repos, input.Compact), perPage, nextCursor)
					}
				} else {
					page := input.Page
					if page <= 0 {
						page = 1
					}
					repos, err := client.ListSubscriptions(api.ListSubscriptionsOptions{Page: page, PerPage: perPage})
					if err != nil {
						return surfacecli.ProjectedOutput[any]{}, err
					}
					if input.Full {
						result = surfacecli.NewPageResult(repos, page, perPage)
					} else {
						result = surfacecli.NewPageResult(cmdruntime.SummarizeRepos(repos, input.Compact), page, perPage)
					}
				}
				return surfacecli.WrapProjectedOutput(result, input.Fields)
			},
			RenderText: func(output surfacecli.ProjectedOutput[any], context surface.CLITextContext) error {
				return renderWatchListText(output.Value, context.Writer)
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
			Validate: func(input subscribersInput) error {
				return surfacecli.ValidatePagination(input.Page, input.PerPage)
			},
			Handler: func(input subscribersInput, execCtx surface.ExecutionContext) ([]api.User, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				users, err := client.ListSubscribers(owner, repoName, api.ListSubscribersOptions{
					Page:    input.Page,
					PerPage: input.PerPage,
				})
				if err != nil {
					return nil, err
				}
				if users == nil {
					users = []api.User{}
				}
				return users, nil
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

func renderEventsText(output any, w io.Writer) error {
	switch typed := output.(type) {
	case surfacecli.CursorResult[cmdruntime.EventSummary]:
		for _, event := range typed.Items {
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\n", event.ID, event.Type, event.CreatedAt); err != nil {
				return err
			}
		}
	case surfacecli.CursorResult[api.Event]:
		for _, event := range typed.Items {
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\n", event.ID, event.Type, event.CreatedAt); err != nil {
				return err
			}
		}
	}
	return nil
}

func renderWatchListText(output any, w io.Writer) error {
	switch typed := output.(type) {
	case surfacecli.PageResult[cmdruntime.RepoSummary]:
		for _, repo := range typed.Items {
			if _, err := fmt.Fprintf(w, "%d\t%s\t%s\n", repo.ID, repo.FullName, repo.Description); err != nil {
				return err
			}
		}
	case surfacecli.PageResult[api.Repository]:
		for _, repo := range typed.Items {
			if _, err := fmt.Fprintf(w, "%d\t%s\t%s\n", repo.ID, repo.FullName, repo.Description); err != nil {
				return err
			}
		}
	case surfacecli.CursorResult[cmdruntime.RepoSummary]:
		for _, repo := range typed.Items {
			if _, err := fmt.Fprintf(w, "%d\t%s\t%s\n", repo.ID, repo.FullName, repo.Description); err != nil {
				return err
			}
		}
	case surfacecli.CursorResult[api.Repository]:
		for _, repo := range typed.Items {
			if _, err := fmt.Fprintf(w, "%d\t%s\t%s\n", repo.ID, repo.FullName, repo.Description); err != nil {
				return err
			}
		}
	}
	return nil
}
