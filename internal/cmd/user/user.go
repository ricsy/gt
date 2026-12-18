package user

import (
	"fmt"
	"io"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/api/response"
)

type meInput struct{}

type targetInput struct {
	Username string `json:"username"`
}

type updateInput struct {
	Name  *string `json:"name,omitempty"`
	Blog  *string `json:"blog,omitempty"`
	Weibo *string `json:"weibo,omitempty"`
	Bio   *string `json:"bio,omitempty"`
}

type listInput struct {
	Username string `json:"username,omitempty"`
	Page     int    `json:"page,omitempty"`
	PerPage  int    `json:"per_page,omitempty"`
}

func usernameArgs(required bool) []surface.CLIArgument {
	return []surface.CLIArgument{
		{Name: "username", Description: "Username", Required: required},
	}
}

func decodeTarget(values surface.CLIValues) (targetInput, error) {
	return targetInput{Username: surfacecli.Argument(values, "username")}, nil
}

func decodeListInput(values surface.CLIValues) (listInput, error) {
	return listInput{
		Username: surfacecli.Argument(values, "username"),
		Page:     surfacecli.IntOption(values.Options, "page"),
		PerPage:  surfacecli.IntOption(values.Options, "per-page"),
	}, nil
}

func defineRelationListCommand(
	id, summary, subcommand string,
	listSelf func(*api.Client, api.ListUsersOptions) ([]api.User, error),
	listUser func(*api.Client, string, api.ListUsersOptions) ([]api.User, error),
) surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[listInput, []api.User]{
		ID:        id,
		Summary:   summary,
		Path:      []string{"user", subcommand},
		Arguments: usernameArgs(false),
		Options:   surfacecli.PaginationOptions(),
		Decode:    decodeListInput,
		Handler: func(input listInput, execCtx surface.ExecutionContext) ([]api.User, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return nil, err
			}
			opts := api.ListUsersOptions{Page: input.Page, PerPage: input.PerPage}
			if input.Username != "" {
				return listUser(client, input.Username, opts)
			}
			return listSelf(client, opts)
		},
		RenderText: func(users []api.User, context surface.CLITextContext) error {
			return renderUsers(context.Writer, users)
		},
	})
}

func defineFollowActionCommand(
	id, summary, subcommand, planVerb, pastTense string,
	action func(*api.Client, string) error,
) surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[targetInput, surfacecli.ActionResult]{
		ID:        id,
		Summary:   summary,
		Path:      []string{"user", subcommand},
		Effects:   []surface.Effect{surface.EffectExecute},
		Arguments: usernameArgs(true),
		Decode:    decodeTarget,
		PlanSummary: func(input targetInput) string {
			return fmt.Sprintf("%s user %s", planVerb, input.Username)
		},
		Execute: func(input targetInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := action(client, input.Username); err != nil {
				return surfacecli.ActionResult{}, err
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("%s %s\n", pastTense, input.Username),
				Data:    map[string]string{"username": input.Username},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

// SurfaceDeclarations 返回 user 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	declarations := []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[meInput, *api.UserDetail]{
			ID:      "user.me",
			Summary: "Show authenticated user",
			Path:    []string{"user", "me"},
			Decode: func(_ surface.CLIValues) (meInput, error) {
				return meInput{}, nil
			},
			Handler: func(_ meInput, execCtx surface.ExecutionContext) (*api.UserDetail, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.GetAuthenticatedUser()
			},
			RenderText: func(u *api.UserDetail, context surface.CLITextContext) error {
				return renderUserBasic(context.Writer, u.UserBasic)
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[targetInput, *response.UserInfo]{
			ID:        "user.view",
			Summary:   "Show user profile",
			Path:      []string{"user", "view"},
			Arguments: usernameArgs(true),
			Decode:    decodeTarget,
			Handler: func(input targetInput, execCtx surface.ExecutionContext) (*response.UserInfo, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.GetUser(input.Username)
			},
			RenderText: func(u *response.UserInfo, context surface.CLITextContext) error {
				return renderUserBasic(context.Writer, u.UserBasic)
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[updateInput, *api.User]{
			ID:      "user.update",
			Summary: "Update authenticated user profile",
			Path:    []string{"user", "update"},
			Effects: []surface.Effect{surface.EffectExecute},
			Options: []surface.CLIOption{
				{Name: "name", Description: "Display name", Kind: surface.CLIValueString},
				{Name: "blog", Description: "Blog URL", Kind: surface.CLIValueString},
				{Name: "weibo", Description: "Weibo URL", Kind: surface.CLIValueString},
				{Name: "bio", Description: "Bio", Kind: surface.CLIValueString},
			},
			Decode: func(values surface.CLIValues) (updateInput, error) {
				input := updateInput{}
				if surfacecli.Provided(values, "name") {
					input.Name = api.StringPtr(surfacecli.StringOption(values.Options, "name"))
				}
				if surfacecli.Provided(values, "blog") {
					input.Blog = api.StringPtr(surfacecli.StringOption(values.Options, "blog"))
				}
				if surfacecli.Provided(values, "weibo") {
					input.Weibo = api.StringPtr(surfacecli.StringOption(values.Options, "weibo"))
				}
				if surfacecli.Provided(values, "bio") {
					input.Bio = api.StringPtr(surfacecli.StringOption(values.Options, "bio"))
				}
				return input, nil
			},
			PlanSummary: func(_ updateInput) string {
				return "Update authenticated user profile"
			},
			Execute: func(input updateInput, execCtx surface.ExecutionContext) (*api.User, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.UpdateAuthenticatedUser(api.UpdateUserOptions{
					Name:  input.Name,
					Blog:  input.Blog,
					Weibo: input.Weibo,
					Bio:   input.Bio,
				})
			},
			RenderText: func(u *api.User, context surface.CLITextContext) error {
				return renderUserBasic(context.Writer, *u)
			},
		}),
		defineRelationListCommand(
			"user.followers",
			"List user followers",
			"followers",
			func(client *api.Client, opts api.ListUsersOptions) ([]api.User, error) {
				return client.ListFollowers(opts)
			},
			func(client *api.Client, username string, opts api.ListUsersOptions) ([]api.User, error) {
				return client.ListUserFollowers(username, opts)
			},
		),
		defineRelationListCommand(
			"user.following",
			"List users followed by a user",
			"following",
			func(client *api.Client, opts api.ListUsersOptions) ([]api.User, error) {
				return client.ListFollowing(opts)
			},
			func(client *api.Client, username string, opts api.ListUsersOptions) ([]api.User, error) {
				return client.ListUserFollowing(username, opts)
			},
		),
		defineFollowActionCommand(
			"user.follow",
			"Follow a user",
			"follow",
			"Follow",
			"Followed",
			func(client *api.Client, username string) error {
				return client.FollowUser(username)
			},
		),
		defineFollowActionCommand(
			"user.unfollow",
			"Unfollow a user",
			"unfollow",
			"Unfollow",
			"Unfollowed",
			func(client *api.Client, username string) error {
				return client.UnfollowUser(username)
			},
		),
	}
	declarations = append(declarations, keyDeclarations()...)
	declarations = append(declarations, namespaceDeclarations()...)
	return declarations
}

func renderUserBasic(w io.Writer, u response.UserBasic) error {
	if _, err := fmt.Fprintf(w, "%s (%s)\n", u.Login, u.Name); err != nil {
		return err
	}
	if u.Email != "" {
		if _, err := fmt.Fprintf(w, "Email: %s\n", u.Email); err != nil {
			return err
		}
	}
	if u.HTMLURL != "" {
		if _, err := fmt.Fprintf(w, "URL: %s\n", u.HTMLURL); err != nil {
			return err
		}
	}
	return nil
}

func renderUsers(w io.Writer, users []api.User) error {
	for _, u := range users {
		if _, err := fmt.Fprintf(w, "%s\t%s\n", u.Login, u.Name); err != nil {
			return err
		}
	}
	return nil
}
