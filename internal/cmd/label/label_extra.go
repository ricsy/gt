package label

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api/response"
)

type issueLabelNumberInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number string `json:"number"`
}

type issueLabelNamesInput struct {
	Owner  string   `json:"owner"`
	Repo   string   `json:"repo"`
	Number string   `json:"number"`
	Names  []string `json:"names"`
}

type issueLabelRemoveInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number string `json:"number"`
	Name   string `json:"name"`
}

type projectLabelNamesInput struct {
	Owner string   `json:"owner"`
	Repo  string   `json:"repo"`
	Names []string `json:"names"`
}

type projectLabelListOutput struct {
	Labels []response.ProjectLabel `json:"labels"`
}

func issueLabelSurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		issueLabelListDeclaration(),
		issueLabelAddDeclaration(),
		issueLabelReplaceDeclaration(),
		issueLabelRemoveAllDeclaration(),
		issueLabelRemoveDeclaration(),
	}
}

func projectLabelSurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		projectLabelListDeclaration(),
		projectLabelAddDeclaration(),
		projectLabelReplaceDeclaration(),
		projectLabelRemoveDeclaration(),
	}
}

func issueLabelListDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[issueLabelNumberInput, labelListOutput]{
		ID:      "label.issue.list",
		Summary: "List labels for an issue",
		Path:    []string{"label", "issue", "list"},
		Arguments: []surface.CLIArgument{
			{Name: "number", Description: "Issue number", Required: true},
		},
		Options: surfacecli.OwnerRepoOptions(),
		Decode: func(values surface.CLIValues) (issueLabelNumberInput, error) {
			return issueLabelNumberInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
			}, nil
		},
		Handler: func(input issueLabelNumberInput, execCtx surface.ExecutionContext) (labelListOutput, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return labelListOutput{}, err
			}
			labels, err := client.ListIssueLabels(input.Owner, input.Repo, input.Number)
			if err != nil {
				return labelListOutput{}, fmt.Errorf("failed to list issue labels: %w", err)
			}
			return labelListOutput{Labels: labels}, nil
		},
		RenderText: func(output labelListOutput, context surface.CLITextContext) error {
			return renderLabelList(context.Writer, output.Labels, "No labels found")
		},
	})
}

func issueLabelAddDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(), labelNamesOption())
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[issueLabelNamesInput, labelListOutput]{
		ID:      "label.issue.add",
		Summary: "Add labels to an issue",
		Path:    []string{"label", "issue", "add"},
		Arguments: []surface.CLIArgument{
			{Name: "number", Description: "Issue number", Required: true},
		},
		Options: options,
		Decode: func(values surface.CLIValues) (issueLabelNamesInput, error) {
			return issueLabelNamesInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
				Names:  splitLabelNames(surfacecli.StringSliceOption(values.Options, "names")),
			}, nil
		},
		PlanSummary: func(input issueLabelNamesInput) string {
			return fmt.Sprintf("Add labels to issue #%s", input.Number)
		},
		Execute: func(input issueLabelNamesInput, execCtx surface.ExecutionContext) (labelListOutput, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return labelListOutput{}, err
			}
			labels, err := client.AddIssueLabels(input.Owner, input.Repo, input.Number, input.Names)
			if err != nil {
				return labelListOutput{}, fmt.Errorf("failed to add issue labels: %w", err)
			}
			return labelListOutput{Labels: labels}, nil
		},
		RenderText: func(output labelListOutput, context surface.CLITextContext) error {
			_, _ = fmt.Fprintln(context.Writer, "Labels added:")
			for _, l := range output.Labels {
				_, _ = fmt.Fprintf(context.Writer, "  %s\n", l.Name)
			}
			return nil
		},
	})
}

func issueLabelReplaceDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(), labelNamesOption())
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[issueLabelNamesInput, labelListOutput]{
		ID:      "label.issue.replace",
		Summary: "Replace all labels for an issue",
		Path:    []string{"label", "issue", "replace"},
		Arguments: []surface.CLIArgument{
			{Name: "number", Description: "Issue number", Required: true},
		},
		Options: options,
		Decode: func(values surface.CLIValues) (issueLabelNamesInput, error) {
			return issueLabelNamesInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
				Names:  splitLabelNames(surfacecli.StringSliceOption(values.Options, "names")),
			}, nil
		},
		PlanSummary: func(input issueLabelNamesInput) string {
			return fmt.Sprintf("Replace all labels on issue #%s", input.Number)
		},
		Execute: func(input issueLabelNamesInput, execCtx surface.ExecutionContext) (labelListOutput, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return labelListOutput{}, err
			}
			labels, err := client.ReplaceIssueLabels(input.Owner, input.Repo, input.Number, input.Names)
			if err != nil {
				return labelListOutput{}, fmt.Errorf("failed to replace issue labels: %w", err)
			}
			return labelListOutput{Labels: labels}, nil
		},
		RenderText: func(output labelListOutput, context surface.CLITextContext) error {
			_, _ = fmt.Fprintln(context.Writer, "Labels replaced:")
			for _, l := range output.Labels {
				_, _ = fmt.Fprintf(context.Writer, "  %s\n", l.Name)
			}
			return nil
		},
	})
}

func issueLabelRemoveAllDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[issueLabelNumberInput, surfacecli.ActionResult]{
		ID:      "label.issue.remove-all",
		Summary: "Remove all labels from an issue",
		Path:    []string{"label", "issue", "remove-all"},
		Arguments: []surface.CLIArgument{
			{Name: "number", Description: "Issue number", Required: true},
		},
		Options: surfacecli.OwnerRepoOptions(),
		Decode: func(values surface.CLIValues) (issueLabelNumberInput, error) {
			return issueLabelNumberInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
			}, nil
		},
		PlanSummary: func(input issueLabelNumberInput) string {
			return fmt.Sprintf("Remove all labels from issue #%s", input.Number)
		},
		Execute: func(input issueLabelNumberInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := client.DeleteAllIssueLabels(input.Owner, input.Repo, input.Number); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to delete all issue labels: %w", err)
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("All labels removed from issue #%s\n", input.Number),
				Data:    map[string]string{"number": input.Number},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func issueLabelRemoveDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[issueLabelRemoveInput, surfacecli.ActionResult]{
		ID:      "label.issue.remove",
		Summary: "Remove a label from an issue",
		Path:    []string{"label", "issue", "remove"},
		Arguments: []surface.CLIArgument{
			{Name: "number", Description: "Issue number", Required: true},
			{Name: "name", Description: "Label name", Required: true},
		},
		Options: surfacecli.OwnerRepoOptions(),
		Decode: func(values surface.CLIValues) (issueLabelRemoveInput, error) {
			return issueLabelRemoveInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
				Name:   surfacecli.Argument(values, "name"),
			}, nil
		},
		PlanSummary: func(input issueLabelRemoveInput) string {
			return fmt.Sprintf("Remove label %q from issue #%s", input.Name, input.Number)
		},
		Execute: func(input issueLabelRemoveInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := client.DeleteIssueLabel(input.Owner, input.Repo, input.Number, input.Name); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to delete issue label: %w", err)
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Label '%s' removed from issue #%s\n", input.Name, input.Number),
				Data:    map[string]string{"number": input.Number, "name": input.Name},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func projectLabelListDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[labelRepoInput, projectLabelListOutput]{
		ID:      "label.project.list",
		Summary: "List project labels",
		Path:    []string{"label", "project", "list"},
		Options: surfacecli.OwnerRepoOptions(),
		Decode: func(values surface.CLIValues) (labelRepoInput, error) {
			return labelRepoInput{
				Owner: surfacecli.StringOption(values.Options, "owner"),
				Repo:  surfacecli.StringOption(values.Options, "repo"),
			}, nil
		},
		Handler: func(input labelRepoInput, execCtx surface.ExecutionContext) (projectLabelListOutput, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return projectLabelListOutput{}, err
			}
			labels, err := client.ListProjectLabels(input.Owner, input.Repo)
			if err != nil {
				return projectLabelListOutput{}, fmt.Errorf("failed to list project labels: %w", err)
			}
			return projectLabelListOutput{Labels: labels}, nil
		},
		RenderText: func(output projectLabelListOutput, context surface.CLITextContext) error {
			if len(output.Labels) == 0 {
				_, err := fmt.Fprintln(context.Writer, "No project labels found")
				return err
			}
			for _, l := range output.Labels {
				if _, err := fmt.Fprintf(context.Writer, "%s (id: %d)\n", l.Name, l.ID); err != nil {
					return err
				}
			}
			return nil
		},
	})
}

func projectLabelAddDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(), labelNamesOption())
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[projectLabelNamesInput, projectLabelListOutput]{
		ID:      "label.project.add",
		Summary: "Add labels to project",
		Path:    []string{"label", "project", "add"},
		Options: options,
		Decode: func(values surface.CLIValues) (projectLabelNamesInput, error) {
			return projectLabelNamesInput{
				Owner: surfacecli.StringOption(values.Options, "owner"),
				Repo:  surfacecli.StringOption(values.Options, "repo"),
				Names: splitLabelNames(surfacecli.StringSliceOption(values.Options, "names")),
			}, nil
		},
		PlanSummary: func(input projectLabelNamesInput) string {
			return fmt.Sprintf("Add project labels to %s/%s", input.Owner, input.Repo)
		},
		Execute: func(input projectLabelNamesInput, execCtx surface.ExecutionContext) (projectLabelListOutput, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return projectLabelListOutput{}, err
			}
			labels, err := client.AddProjectLabels(input.Owner, input.Repo, input.Names)
			if err != nil {
				return projectLabelListOutput{}, fmt.Errorf("failed to add project labels: %w", err)
			}
			return projectLabelListOutput{Labels: labels}, nil
		},
		RenderText: func(output projectLabelListOutput, context surface.CLITextContext) error {
			_, _ = fmt.Fprintln(context.Writer, "Labels added:")
			for _, l := range output.Labels {
				_, _ = fmt.Fprintf(context.Writer, "  %s (id: %d)\n", l.Name, l.ID)
			}
			return nil
		},
	})
}

func projectLabelReplaceDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(), labelNamesOption())
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[projectLabelNamesInput, projectLabelListOutput]{
		ID:      "label.project.replace",
		Summary: "Replace all project labels",
		Path:    []string{"label", "project", "replace"},
		Options: options,
		Decode: func(values surface.CLIValues) (projectLabelNamesInput, error) {
			return projectLabelNamesInput{
				Owner: surfacecli.StringOption(values.Options, "owner"),
				Repo:  surfacecli.StringOption(values.Options, "repo"),
				Names: splitLabelNames(surfacecli.StringSliceOption(values.Options, "names")),
			}, nil
		},
		PlanSummary: func(input projectLabelNamesInput) string {
			return fmt.Sprintf("Replace all project labels on %s/%s", input.Owner, input.Repo)
		},
		Execute: func(input projectLabelNamesInput, execCtx surface.ExecutionContext) (projectLabelListOutput, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return projectLabelListOutput{}, err
			}
			labels, err := client.ReplaceProjectLabels(input.Owner, input.Repo, input.Names)
			if err != nil {
				return projectLabelListOutput{}, fmt.Errorf("failed to replace project labels: %w", err)
			}
			return projectLabelListOutput{Labels: labels}, nil
		},
		RenderText: func(output projectLabelListOutput, context surface.CLITextContext) error {
			_, _ = fmt.Fprintln(context.Writer, "Labels replaced:")
			for _, l := range output.Labels {
				_, _ = fmt.Fprintf(context.Writer, "  %s (id: %d)\n", l.Name, l.ID)
			}
			return nil
		},
	})
}

func projectLabelRemoveDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(), labelNamesOption())
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[projectLabelNamesInput, surfacecli.ActionResult]{
		ID:      "label.project.remove",
		Summary: "Remove project labels",
		Path:    []string{"label", "project", "remove"},
		Options: options,
		Decode: func(values surface.CLIValues) (projectLabelNamesInput, error) {
			return projectLabelNamesInput{
				Owner: surfacecli.StringOption(values.Options, "owner"),
				Repo:  surfacecli.StringOption(values.Options, "repo"),
				Names: splitLabelNames(surfacecli.StringSliceOption(values.Options, "names")),
			}, nil
		},
		PlanSummary: func(input projectLabelNamesInput) string {
			return fmt.Sprintf("Remove project labels from %s/%s", input.Owner, input.Repo)
		},
		Execute: func(input projectLabelNamesInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := client.DeleteProjectLabels(input.Owner, input.Repo, input.Names); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to delete project labels: %w", err)
			}
			return surfacecli.ActionResult{
				Message: "Labels removed\n",
				Data:    map[string]any{"names": input.Names},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}
