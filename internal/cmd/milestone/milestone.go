package milestone

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type milestoneListInput struct {
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	State     string `json:"state,omitempty"`
	Sort      string `json:"sort,omitempty"`
	Direction string `json:"direction,omitempty"`
	Page      int    `json:"page,omitempty"`
	PerPage   int    `json:"per_page,omitempty"`
	Fields    string `json:"fields,omitempty"`
}

type milestoneListOutput struct {
	Milestones []api.Milestone `json:"milestones"`
	projected  any
}

func (o milestoneListOutput) MarshalJSON() ([]byte, error) {
	if o.projected != nil {
		return json.Marshal(o.projected)
	}
	milestones := o.Milestones
	if milestones == nil {
		milestones = []api.Milestone{}
	}
	return json.Marshal(struct {
		Milestones []api.Milestone `json:"milestones"`
	}{Milestones: milestones})
}

type milestoneNumberInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number string `json:"number"`
}

type milestoneCreateInput struct {
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	Title       string `json:"title"`
	State       string `json:"state,omitempty"`
	Description string `json:"description,omitempty"`
	DueOn       string `json:"due_on"`
}

type milestoneUpdateInput struct {
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	Number      string `json:"number"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	State       string `json:"state,omitempty"`
	DueOn       string `json:"due_on,omitempty"`
}

var milestoneNumberArg = surfacecli.RequiredArgument("number", "Milestone number")

// SurfaceDeclarations 返回 milestone 域全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		milestoneListDeclaration(),
		milestoneViewDeclaration(),
		milestoneCreateDeclaration(),
		milestoneUpdateDeclaration(),
		milestoneDeleteDeclaration(),
	}
}

func milestoneListDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(),
		surface.CLIOption{Name: "state", Description: "Filter by state (open, closed, all)", Kind: surface.CLIValueString, Default: "open"},
		surface.CLIOption{Name: "sort", Description: "Sort by: due_on", Kind: surface.CLIValueString, Default: "due_on"},
		surface.CLIOption{Name: "direction", Description: "Sort direction: asc, desc", Kind: surface.CLIValueString, Default: "asc"},
	)
	options = append(options, surfacecli.PaginationOptions()...)
	options = append(options, surfacecli.FieldsOption())
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[milestoneListInput, milestoneListOutput]{
		ID:      "milestone.list",
		Summary: "List milestones",
		Path:    []string{"milestone", "list"},
		Options: options,
		Decode: func(values surface.CLIValues) (milestoneListInput, error) {
			return milestoneListInput{
				Owner:     surfacecli.StringOption(values.Options, "owner"),
				Repo:      surfacecli.StringOption(values.Options, "repo"),
				State:     surfacecli.StringOption(values.Options, "state"),
				Sort:      surfacecli.StringOption(values.Options, "sort"),
				Direction: surfacecli.StringOption(values.Options, "direction"),
				Page:      surfacecli.IntOption(values.Options, "page"),
				PerPage:   surfacecli.IntOption(values.Options, "per-page"),
				Fields:    strings.TrimSpace(surfacecli.StringOption(values.Options, "fields")),
			}, nil
		},
		Validate: func(input milestoneListInput) error {
			if err := surfacecli.ValidatePagination(input.Page, input.PerPage); err != nil {
				return err
			}
			if input.Fields == "" {
				return nil
			}
			_, err := surfacecli.ParseFields(input.Fields)
			return err
		},
		Handler: func(input milestoneListInput, execCtx surface.ExecutionContext) (milestoneListOutput, error) {
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return milestoneListOutput{}, err
			}
			milestones, err := client.ListMilestones(owner, repo, api.ListMilestonesOptions{
				State:     input.State,
				Sort:      input.Sort,
				Direction: input.Direction,
				Page:      input.Page,
				PerPage:   input.PerPage,
			})
			if err != nil {
				return milestoneListOutput{}, fmt.Errorf("failed to list milestones: %w", err)
			}
			out := milestoneListOutput{Milestones: milestones}
			if input.Fields != "" {
				items := milestones
				if items == nil {
					items = []api.Milestone{}
				}
				projected, err := surfacecli.ProjectFields(items, input.Fields)
				if err != nil {
					return milestoneListOutput{}, err
				}
				out.projected = struct {
					Milestones any `json:"milestones"`
				}{Milestones: projected}
			}
			return out, nil
		},
		RenderText: func(output milestoneListOutput, context surface.CLITextContext) error {
			if len(output.Milestones) == 0 {
				_, err := fmt.Fprintln(context.Writer, "No milestones found")
				return err
			}
			for _, m := range output.Milestones {
				if _, err := fmt.Fprintf(context.Writer, "#%d [%s] %s (due: %s)\n", m.Number, m.State, m.Title, m.DueOn); err != nil {
					return err
				}
			}
			return nil
		},
	})
}

func milestoneViewDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[milestoneNumberInput, *api.Milestone]{
		ID:        "milestone.view",
		Summary:   "View a milestone",
		Path:      []string{"milestone", "view"},
		Arguments: []surface.CLIArgument{milestoneNumberArg},
		Options:   surfacecli.OwnerRepoOptions(),
		Decode: func(values surface.CLIValues) (milestoneNumberInput, error) {
			return milestoneNumberInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
			}, nil
		},
		Handler: func(input milestoneNumberInput, execCtx surface.ExecutionContext) (*api.Milestone, error) {
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return nil, fmt.Errorf("invalid milestone number: %w", err)
			}
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return nil, err
			}
			milestone, err := client.GetMilestone(owner, repo, number)
			if err != nil {
				return nil, fmt.Errorf("failed to get milestone: %w", err)
			}
			return milestone, nil
		},
		RenderText: func(milestone *api.Milestone, context surface.CLITextContext) error {
			if milestone == nil {
				return nil
			}
			w := context.Writer
			_, _ = fmt.Fprintf(w, "#%d %s\n", milestone.Number, milestone.Title)
			_, _ = fmt.Fprintf(w, "State: %s | Due: %s\n", milestone.State, milestone.DueOn)
			_, _ = fmt.Fprintf(w, "Open issues: %d | Closed issues: %d\n", milestone.OpenIssues, milestone.ClosedIssues)
			if milestone.Description != "" {
				_, _ = fmt.Fprintf(w, "\n--- Description ---\n%s\n", milestone.Description)
			}
			return nil
		},
	})
}

func milestoneCreateDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(),
		surface.CLIOption{Name: "title", Shorthand: "t", Description: "Milestone title (required)", Kind: surface.CLIValueString, Required: true},
		surface.CLIOption{Name: "state", Description: "Filter by state (open, closed, all)", Kind: surface.CLIValueString, Default: "open"},
		surface.CLIOption{Name: "description", Shorthand: "d", Description: "Milestone description", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "due_on", Description: "Due date (YYYY-MM-DD)", Kind: surface.CLIValueString, Required: true},
	)
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[milestoneCreateInput, *api.Milestone]{
		ID:      "milestone.create",
		Summary: "Create a milestone",
		Path:    []string{"milestone", "create"},
		Options: options,
		Decode: func(values surface.CLIValues) (milestoneCreateInput, error) {
			return milestoneCreateInput{
				Owner:       surfacecli.StringOption(values.Options, "owner"),
				Repo:        surfacecli.StringOption(values.Options, "repo"),
				Title:       surfacecli.StringOption(values.Options, "title"),
				State:       surfacecli.StringOption(values.Options, "state"),
				Description: surfacecli.StringOption(values.Options, "description"),
				DueOn:       surfacecli.StringOption(values.Options, "due_on"),
			}, nil
		},
		Validate: func(input milestoneCreateInput) error {
			return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
		},
		PlanSummary: func(input milestoneCreateInput) string {
			return fmt.Sprintf("Create milestone %q in %s", input.Title, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
		},
		Execute: func(input milestoneCreateInput, execCtx surface.ExecutionContext) (*api.Milestone, error) {
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return nil, err
			}
			milestone, err := client.CreateMilestone(owner, repo, api.CreateMilestoneOptions{
				Title:       input.Title,
				State:       input.State,
				Description: input.Description,
				DueOn:       input.DueOn,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to create milestone: %w", err)
			}
			return milestone, nil
		},
		RenderText: func(milestone *api.Milestone, context surface.CLITextContext) error {
			if milestone == nil {
				return nil
			}
			_, err := fmt.Fprintf(context.Writer, "Milestone created successfully: #%d %s\n", milestone.Number, milestone.Title)
			return err
		},
	})
}

func milestoneUpdateDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(),
		surface.CLIOption{Name: "title", Shorthand: "t", Description: "Milestone title", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "description", Shorthand: "d", Description: "Milestone description", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "state", Description: "Milestone state (open, closed)", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "due_on", Description: "Due date (YYYY-MM-DD)", Kind: surface.CLIValueString},
	)
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[milestoneUpdateInput, *api.Milestone]{
		ID:        "milestone.update",
		Summary:   "Update a milestone",
		Path:      []string{"milestone", "update"},
		Arguments: []surface.CLIArgument{milestoneNumberArg},
		Options:   options,
		Decode: func(values surface.CLIValues) (milestoneUpdateInput, error) {
			return milestoneUpdateInput{
				Owner:       surfacecli.StringOption(values.Options, "owner"),
				Repo:        surfacecli.StringOption(values.Options, "repo"),
				Number:      surfacecli.Argument(values, "number"),
				Title:       surfacecli.StringOption(values.Options, "title"),
				Description: surfacecli.StringOption(values.Options, "description"),
				State:       surfacecli.StringOption(values.Options, "state"),
				DueOn:       surfacecli.StringOption(values.Options, "due_on"),
			}, nil
		},
		Validate: func(input milestoneUpdateInput) error {
			return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
		},
		PlanSummary: func(input milestoneUpdateInput) string {
			return fmt.Sprintf("Update milestone #%s in %s", input.Number, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
		},
		Execute: func(input milestoneUpdateInput, execCtx surface.ExecutionContext) (*api.Milestone, error) {
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return nil, fmt.Errorf("invalid milestone number: %w", err)
			}
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return nil, err
			}
			// Gitee 更新里程碑接口仍要求携带 title/due_on，未提供时从当前里程碑补齐。
			current, err := client.GetMilestone(owner, repo, number)
			if err != nil {
				return nil, fmt.Errorf("failed to load current milestone: %w", err)
			}
			title := input.Title
			if title == "" {
				title = current.Title
			}
			dueOn := input.DueOn
			if dueOn == "" {
				dueOn = current.DueOn
			}
			milestone, err := client.UpdateMilestone(owner, repo, number, api.UpdateMilestoneOptions{
				Title:       title,
				Description: input.Description,
				State:       input.State,
				DueOn:       dueOn,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to update milestone: %w", err)
			}
			return milestone, nil
		},
		RenderText: func(milestone *api.Milestone, context surface.CLITextContext) error {
			if milestone == nil {
				return nil
			}
			_, err := fmt.Fprintf(context.Writer, "Milestone #%d updated successfully\n", milestone.Number)
			return err
		},
	})
}

func milestoneDeleteDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[milestoneNumberInput, surfacecli.ActionResult]{
		ID:        "milestone.delete",
		Summary:   "Delete a milestone",
		Path:      []string{"milestone", "delete"},
		Arguments: []surface.CLIArgument{milestoneNumberArg},
		Options:   surfacecli.OwnerRepoOptions(),
		Decode: func(values surface.CLIValues) (milestoneNumberInput, error) {
			return milestoneNumberInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
			}, nil
		},
		Validate: func(input milestoneNumberInput) error {
			return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
		},
		PlanSummary: func(input milestoneNumberInput) string {
			return fmt.Sprintf("Delete milestone #%s from %s", input.Number, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
		},
		Execute: func(input milestoneNumberInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("invalid milestone number: %w", err)
			}
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := client.DeleteMilestone(owner, repo, number); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to delete milestone: %w", err)
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Milestone #%d deleted successfully\n", number),
				Data:    map[string]any{"number": number, "deleted": true},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}
