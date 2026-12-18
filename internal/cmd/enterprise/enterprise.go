package enterprise

import (
	"fmt"
	"io"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type listInput struct {
	Page    int   `json:"page,omitempty"`
	PerPage int   `json:"per_page,omitempty"`
	Admin   *bool `json:"admin,omitempty"`
}

type targetInput struct {
	Enterprise string `json:"enterprise"`
}

type repoInput struct {
	Enterprise string `json:"enterprise"`
	Search     string `json:"search,omitempty"`
	Type       string `json:"type,omitempty"`
	Direct     *bool  `json:"direct,omitempty"`
	Page       int    `json:"page,omitempty"`
	PerPage    int    `json:"per_page,omitempty"`
}

type prInput struct {
	Enterprise      string `json:"enterprise"`
	State           string `json:"state,omitempty"`
	Repo            string `json:"repo,omitempty"`
	IssueNumber     string `json:"issue_number,omitempty"`
	Head            string `json:"head,omitempty"`
	Base            string `json:"base,omitempty"`
	Since           string `json:"since,omitempty"`
	Labels          string `json:"labels,omitempty"`
	Sort            string `json:"sort,omitempty"`
	Direction       string `json:"direction,omitempty"`
	ProgramID       int    `json:"program_id,omitempty"`
	MilestoneNumber int    `json:"milestone_number,omitempty"`
	Page            int    `json:"page,omitempty"`
	PerPage         int    `json:"per_page,omitempty"`
}

var enterpriseArgList = surfacecli.RequiredArguments("enterprise", "Enterprise path")

// SurfaceDeclarations 返回 enterprise 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	declarations := []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[listInput, []api.EnterpriseBasic]{
			ID:      "enterprise.list",
			Summary: "List authenticated user's enterprises",
			Path:    []string{"enterprise", "list"},
			Options: append(surfacecli.PaginationOptions(),
				surface.CLIOption{Name: "admin", Description: "Only list enterprises administered by the authenticated user", Kind: surface.CLIValueBool},
			),
			Decode: func(values surface.CLIValues) (listInput, error) {
				input := listInput{
					Page:    surfacecli.IntOption(values.Options, "page"),
					PerPage: surfacecli.IntOption(values.Options, "per-page"),
				}
				if surfacecli.Provided(values, "admin") {
					input.Admin = api.BoolPtr(surfacecli.BoolOption(values.Options, "admin"))
				}
				return input, nil
			},
			Handler: func(input listInput, execCtx surface.ExecutionContext) ([]api.EnterpriseBasic, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.ListEnterprises(api.ListEnterprisesOptions{
					Page:    input.Page,
					PerPage: input.PerPage,
					Admin:   input.Admin,
				})
			},
			RenderText: func(enterprises []api.EnterpriseBasic, context surface.CLITextContext) error {
				for _, ent := range enterprises {
					if err := renderEnterprise(context.Writer, ent); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[targetInput, *api.EnterpriseBasic]{
			ID:        "enterprise.view",
			Summary:   "Show enterprise details",
			Path:      []string{"enterprise", "view"},
			Arguments: enterpriseArgList,
			Decode: func(values surface.CLIValues) (targetInput, error) {
				return targetInput{Enterprise: surfacecli.Argument(values, "enterprise")}, nil
			},
			Handler: func(input targetInput, execCtx surface.ExecutionContext) (*api.EnterpriseBasic, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.GetEnterprise(input.Enterprise)
			},
			RenderText: func(ent *api.EnterpriseBasic, context surface.CLITextContext) error {
				return renderEnterprise(context.Writer, *ent)
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoInput, []api.Repository]{
			ID:        "enterprise.repo",
			Summary:   "List enterprise repositories",
			Path:      []string{"enterprise", "repo"},
			Arguments: enterpriseArgList,
			Options: append(surfacecli.PaginationOptions(),
				surface.CLIOption{Name: "search", Description: "Repository search string", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "type", Description: "Repository type: all, public, internal, private", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "direct", Description: "Only list direct enterprise repositories", Kind: surface.CLIValueBool},
			),
			Decode: func(values surface.CLIValues) (repoInput, error) {
				input := repoInput{
					Enterprise: surfacecli.Argument(values, "enterprise"),
					Search:     surfacecli.StringOption(values.Options, "search"),
					Type:       surfacecli.StringOption(values.Options, "type"),
					Page:       surfacecli.IntOption(values.Options, "page"),
					PerPage:    surfacecli.IntOption(values.Options, "per-page"),
				}
				if surfacecli.Provided(values, "direct") {
					input.Direct = api.BoolPtr(surfacecli.BoolOption(values.Options, "direct"))
				}
				return input, nil
			},
			Handler: func(input repoInput, execCtx surface.ExecutionContext) ([]api.Repository, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.ListEnterpriseRepos(input.Enterprise, api.ListEnterpriseReposOptions{
					Search:  input.Search,
					Type:    input.Type,
					Direct:  input.Direct,
					Page:    input.Page,
					PerPage: input.PerPage,
				})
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
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[prInput, []api.PullRequest]{
			ID:        "enterprise.pr",
			Summary:   "List enterprise pull requests",
			Path:      []string{"enterprise", "pr"},
			Arguments: enterpriseArgList,
			Options: append(surfacecli.PaginationOptions(),
				surface.CLIOption{Name: "state", Description: "Pull request state: open, closed, merged, all", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "repo", Description: "Repository path", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "issue-number", Description: "Issue number", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "head", Description: "Source branch or username:branch", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "base", Description: "Target branch", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "since", Description: "Updated after this time (ISO 8601)", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "labels", Description: "Comma-separated labels", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "sort", Description: "Sort field", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "direction", Description: "Sort direction: asc or desc", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "program-id", Description: "Program ID", Kind: surface.CLIValueInt},
				surface.CLIOption{Name: "milestone-number", Description: "Milestone number", Kind: surface.CLIValueInt},
			),
			Decode: func(values surface.CLIValues) (prInput, error) {
				return prInput{
					Enterprise:      surfacecli.Argument(values, "enterprise"),
					State:           surfacecli.StringOption(values.Options, "state"),
					Repo:            surfacecli.StringOption(values.Options, "repo"),
					IssueNumber:     surfacecli.StringOption(values.Options, "issue-number"),
					Head:            surfacecli.StringOption(values.Options, "head"),
					Base:            surfacecli.StringOption(values.Options, "base"),
					Since:           surfacecli.StringOption(values.Options, "since"),
					Labels:          surfacecli.StringOption(values.Options, "labels"),
					Sort:            surfacecli.StringOption(values.Options, "sort"),
					Direction:       surfacecli.StringOption(values.Options, "direction"),
					ProgramID:       surfacecli.IntOption(values.Options, "program-id"),
					MilestoneNumber: surfacecli.IntOption(values.Options, "milestone-number"),
					Page:            surfacecli.IntOption(values.Options, "page"),
					PerPage:         surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Handler: func(input prInput, execCtx surface.ExecutionContext) ([]api.PullRequest, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.ListEnterprisePullRequests(input.Enterprise, api.ListEnterprisePullRequestsOptions{
					IssueNumber:     input.IssueNumber,
					Repo:            input.Repo,
					ProgramID:       input.ProgramID,
					State:           input.State,
					Head:            input.Head,
					Base:            input.Base,
					Sort:            input.Sort,
					Since:           input.Since,
					Direction:       input.Direction,
					MilestoneNumber: input.MilestoneNumber,
					Labels:          input.Labels,
					Page:            input.Page,
					PerPage:         input.PerPage,
				})
			},
			RenderText: func(prs []api.PullRequest, context surface.CLITextContext) error {
				for _, pr := range prs {
					if _, err := fmt.Fprintf(context.Writer, "#%d\t%s\t%s\n", pr.Number, pr.State, pr.Title); err != nil {
						return err
					}
				}
				return nil
			},
		}),
	}
	declarations = append(declarations, memberDeclarations()...)
	return declarations
}

func renderEnterprise(w io.Writer, ent api.EnterpriseBasic) error {
	_, err := fmt.Fprintf(w, "%s\t%s\n", ent.Path, ent.Name)
	return err
}

func renderEnterpriseMember(w io.Writer, member api.EnterpriseMember) error {
	username := ""
	name := ""
	if member.User != nil {
		username = member.User.Login
		name = member.User.Name
	}
	_, err := fmt.Fprintf(w, "%s\t%s\t%s\tactive=%t\n", username, name, member.Role, member.Active)
	return err
}
