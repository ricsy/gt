package org

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type listInput struct{}

type targetInput struct {
	Org string `json:"org"`
}

var orgArgList = surfacecli.RequiredArguments("org", "Organization login")

func decodeTarget(values surface.CLIValues) (targetInput, error) {
	return targetInput{Org: surfacecli.Argument(values, "org")}, nil
}

func defineTargetReadCommand[Output any](
	id, summary, subcommand string,
	fetch func(*api.Client, string) (Output, error),
	render surface.CLITextRenderer[Output],
) surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[targetInput, Output]{
		ID:        id,
		Summary:   summary,
		Path:      []string{"org", subcommand},
		Arguments: orgArgList,
		Decode:    decodeTarget,
		Handler: func(input targetInput, execCtx surface.ExecutionContext) (Output, error) {
			var zero Output
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return zero, err
			}
			return fetch(client, input.Org)
		},
		RenderText: render,
	})
}

// SurfaceDeclarations 返回 org 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[listInput, []api.Org]{
			ID:      "org.list",
			Summary: "List organizations for the current user",
			Path:    []string{"org", "list"},
			Decode: func(_ surface.CLIValues) (listInput, error) {
				return listInput{}, nil
			},
			Handler: func(_ listInput, execCtx surface.ExecutionContext) ([]api.Org, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.ListOrgs(api.ListOrgsOptions{})
			},
			RenderText: func(orgs []api.Org, context surface.CLITextContext) error {
				for _, o := range orgs {
					if _, err := fmt.Fprintf(context.Writer, "%s - %s\n", o.Login, o.Name); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		defineTargetReadCommand(
			"org.view",
			"View organization details",
			"view",
			func(client *api.Client, name string) (*api.Org, error) {
				return client.GetOrg(name)
			},
			func(o *api.Org, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Login: %s\nName: %s\nLocation: %s\nBlog: %s\nEmail: %s\nURL: %s\n",
					o.Login, o.Name, o.Location, o.Blog, o.Email, o.HtmlUrl)
				return err
			},
		),
		defineTargetReadCommand(
			"org.members",
			"List organization members",
			"members",
			func(client *api.Client, name string) ([]api.OrgMember, error) {
				return client.ListOrgMembers(name, api.ListOrgMembersOptions{})
			},
			func(members []api.OrgMember, context surface.CLITextContext) error {
				for _, m := range members {
					if _, err := fmt.Fprintf(context.Writer, "%s (%s)\n", m.Login, m.Name); err != nil {
						return err
					}
				}
				return nil
			},
		),
		defineTargetReadCommand(
			"org.repos",
			"List organization repositories",
			"repos",
			func(client *api.Client, name string) ([]api.Repository, error) {
				return client.ListOrgRepos(name, api.ListOrgReposOptions{})
			},
			func(repos []api.Repository, context surface.CLITextContext) error {
				for _, r := range repos {
					if _, err := fmt.Fprintf(context.Writer, "%s\n", r.FullName); err != nil {
						return err
					}
				}
				return nil
			},
		),
	}
}
