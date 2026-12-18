package enterprise

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type memberListInput struct {
	Enterprise string `json:"enterprise"`
	Role       string `json:"role,omitempty"`
	Page       int    `json:"page,omitempty"`
	PerPage    int    `json:"per_page,omitempty"`
}

type memberSearchInput struct {
	Enterprise string `json:"enterprise"`
	QueryType  string `json:"query_type"`
	QueryValue string `json:"query_value"`
}

type memberTargetInput struct {
	Enterprise string `json:"enterprise"`
	Username   string `json:"username"`
}

type memberAddInput struct {
	Enterprise string `json:"enterprise"`
	Username   string `json:"username,omitempty"`
	Email      string `json:"email,omitempty"`
	Role       string `json:"role,omitempty"`
	Name       string `json:"name,omitempty"`
}

type memberUpdateInput struct {
	Enterprise string `json:"enterprise"`
	Username   string `json:"username"`
	Role       string `json:"role,omitempty"`
	Name       string `json:"name,omitempty"`
	Active     *bool  `json:"active,omitempty"`
}

func memberArgs() []surface.CLIArgument {
	return []surface.CLIArgument{
		{Name: "enterprise", Description: "Enterprise path", Required: true},
		{Name: "username", Description: "Member username", Required: true},
	}
}

func decodeMemberTarget(values surface.CLIValues) (memberTargetInput, error) {
	return memberTargetInput{
		Enterprise: surfacecli.Argument(values, "enterprise"),
		Username:   surfacecli.Argument(values, "username"),
	}, nil
}

func memberWriteOptions() []surface.CLIOption {
	return []surface.CLIOption{
		{Name: "role", Description: "Enterprise role: admin, member, outsourced", Kind: surface.CLIValueString},
		{Name: "name", Description: "Member display name or remark", Kind: surface.CLIValueString},
	}
}

func memberDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[memberListInput, []api.EnterpriseMember]{
			ID:        "enterprise.member.list",
			Summary:   "List enterprise members",
			Path:      []string{"enterprise", "member", "list"},
			Arguments: enterpriseArgList,
			Options: append(surfacecli.PaginationOptions(),
				surface.CLIOption{Name: "role", Description: "Filter members by role: all, admin, member", Kind: surface.CLIValueString},
			),
			Decode: func(values surface.CLIValues) (memberListInput, error) {
				return memberListInput{
					Enterprise: surfacecli.Argument(values, "enterprise"),
					Role:       surfacecli.StringOption(values.Options, "role"),
					Page:       surfacecli.IntOption(values.Options, "page"),
					PerPage:    surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Handler: func(input memberListInput, execCtx surface.ExecutionContext) ([]api.EnterpriseMember, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.ListEnterpriseMembers(input.Enterprise, api.ListEnterpriseMembersOptions{
					Role:    input.Role,
					Page:    input.Page,
					PerPage: input.PerPage,
				})
			},
			RenderText: func(members []api.EnterpriseMember, context surface.CLITextContext) error {
				for _, member := range members {
					if err := renderEnterpriseMember(context.Writer, member); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[memberSearchInput, *api.EnterpriseMember]{
			ID:        "enterprise.member.search",
			Summary:   "Search an enterprise member",
			Path:      []string{"enterprise", "member", "search"},
			Arguments: enterpriseArgList,
			Options: []surface.CLIOption{
				{Name: "query-type", Description: "Search type: username or email", Kind: surface.CLIValueString, Required: true},
				{Name: "query-value", Description: "Search value", Kind: surface.CLIValueString, Required: true},
			},
			Decode: func(values surface.CLIValues) (memberSearchInput, error) {
				return memberSearchInput{
					Enterprise: surfacecli.Argument(values, "enterprise"),
					QueryType:  surfacecli.StringOption(values.Options, "query-type"),
					QueryValue: surfacecli.StringOption(values.Options, "query-value"),
				}, nil
			},
			Handler: func(input memberSearchInput, execCtx surface.ExecutionContext) (*api.EnterpriseMember, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.SearchEnterpriseMember(input.Enterprise, api.SearchEnterpriseMemberOptions{
					QueryType:  input.QueryType,
					QueryValue: input.QueryValue,
				})
			},
			RenderText: func(member *api.EnterpriseMember, context surface.CLITextContext) error {
				return renderEnterpriseMember(context.Writer, *member)
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[memberTargetInput, *api.EnterpriseMember]{
			ID:        "enterprise.member.view",
			Summary:   "Show enterprise member details",
			Path:      []string{"enterprise", "member", "view"},
			Arguments: memberArgs(),
			Decode:    decodeMemberTarget,
			Handler: func(input memberTargetInput, execCtx surface.ExecutionContext) (*api.EnterpriseMember, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.GetEnterpriseMember(input.Enterprise, input.Username)
			},
			RenderText: func(member *api.EnterpriseMember, context surface.CLITextContext) error {
				return renderEnterpriseMember(context.Writer, *member)
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[memberAddInput, surfacecli.ActionResult]{
			ID:        "enterprise.member.add",
			Summary:   "Add or invite an enterprise member",
			Path:      []string{"enterprise", "member", "add"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: enterpriseArgList,
			Options: append(memberWriteOptions(),
				surface.CLIOption{Name: "email", Description: "Member email", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "username", Description: "Member username", Kind: surface.CLIValueString},
			),
			Decode: func(values surface.CLIValues) (memberAddInput, error) {
				return memberAddInput{
					Enterprise: surfacecli.Argument(values, "enterprise"),
					Username:   surfacecli.StringOption(values.Options, "username"),
					Email:      surfacecli.StringOption(values.Options, "email"),
					Role:       surfacecli.StringOption(values.Options, "role"),
					Name:       surfacecli.StringOption(values.Options, "name"),
				}, nil
			},
			PlanSummary: func(input memberAddInput) string {
				return fmt.Sprintf("Add or invite member to enterprise %s", input.Enterprise)
			},
			Execute: func(input memberAddInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				if err := client.AddEnterpriseMember(input.Enterprise, api.AddEnterpriseMemberOptions{
					Username: input.Username,
					Email:    input.Email,
					Role:     input.Role,
					Name:     input.Name,
				}); err != nil {
					return surfacecli.ActionResult{}, err
				}
				return surfacecli.ActionResult{
					Message: "Enterprise member invitation submitted\n",
					Data:    map[string]string{"enterprise": input.Enterprise, "username": input.Username, "email": input.Email},
				}, nil
			},
			RenderText: surfacecli.RenderMessageText,
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[memberUpdateInput, *api.EnterpriseMember]{
			ID:        "enterprise.member.update",
			Summary:   "Update an enterprise member",
			Path:      []string{"enterprise", "member", "update"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: memberArgs(),
			Options: append(memberWriteOptions(),
				surface.CLIOption{Name: "active", Description: "Allow member to access enterprise resources", Kind: surface.CLIValueBool},
			),
			Decode: func(values surface.CLIValues) (memberUpdateInput, error) {
				input := memberUpdateInput{
					Enterprise: surfacecli.Argument(values, "enterprise"),
					Username:   surfacecli.Argument(values, "username"),
					Role:       surfacecli.StringOption(values.Options, "role"),
					Name:       surfacecli.StringOption(values.Options, "name"),
				}
				if surfacecli.Provided(values, "active") {
					input.Active = api.BoolPtr(surfacecli.BoolOption(values.Options, "active"))
				}
				return input, nil
			},
			PlanSummary: func(input memberUpdateInput) string {
				return fmt.Sprintf("Update enterprise member %s in %s", input.Username, input.Enterprise)
			},
			Execute: func(input memberUpdateInput, execCtx surface.ExecutionContext) (*api.EnterpriseMember, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.UpdateEnterpriseMember(input.Enterprise, input.Username, api.UpdateEnterpriseMemberOptions{
					Role:   input.Role,
					Name:   input.Name,
					Active: input.Active,
				})
			},
			RenderText: func(member *api.EnterpriseMember, context surface.CLITextContext) error {
				return renderEnterpriseMember(context.Writer, *member)
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[memberTargetInput, surfacecli.ActionResult]{
			ID:        "enterprise.member.remove",
			Summary:   "Remove an enterprise member",
			Path:      []string{"enterprise", "member", "remove"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: memberArgs(),
			Decode:    decodeMemberTarget,
			PlanSummary: func(input memberTargetInput) string {
				return fmt.Sprintf("Remove enterprise member %s from %s", input.Username, input.Enterprise)
			},
			Execute: func(input memberTargetInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				if err := client.RemoveEnterpriseMember(input.Enterprise, input.Username); err != nil {
					return surfacecli.ActionResult{}, err
				}
				return surfacecli.ActionResult{
					Message: fmt.Sprintf("Removed enterprise member: %s\n", input.Username),
					Data:    map[string]string{"enterprise": input.Enterprise, "username": input.Username},
				}, nil
			},
			RenderText: surfacecli.RenderMessageText,
		}),
	}
}
