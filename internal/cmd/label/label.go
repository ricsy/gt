package label

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type labelRepoInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Fields string `json:"fields,omitempty"`
}

type labelNameInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Name  string `json:"name"`
}

type labelCreateInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type labelUpdateInput struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	Name     string `json:"name"`
	NewName  string `json:"new_name,omitempty"`
	NewColor string `json:"new_color,omitempty"`
}

type labelListOutput struct {
	Labels    []api.Label `json:"labels"`
	projected any
}

func (o labelListOutput) MarshalJSON() ([]byte, error) {
	if o.projected != nil {
		return json.Marshal(o.projected)
	}
	labels := o.Labels
	if labels == nil {
		labels = []api.Label{}
	}
	return json.Marshal(struct {
		Labels []api.Label `json:"labels"`
	}{Labels: labels})
}

type enterpriseLabelListInput struct {
	Enterprise string `json:"enterprise"`
	Fields     string `json:"fields,omitempty"`
}

type enterpriseLabelViewInput struct {
	Enterprise string `json:"enterprise"`
	Name       string `json:"name"`
}

func labelNamesOption() surface.CLIOption {
	return surface.CLIOption{
		Name:        "names",
		Shorthand:   "n",
		Description: "Label names (required)",
		Kind:        surface.CLIValueString,
		Repeatable:  true,
		Required:    true,
	}
}

func labelEnterpriseOption() surface.CLIOption {
	return surface.CLIOption{
		Name:        "enterprise",
		Shorthand:   "e",
		Description: "Enterprise name (required)",
		Kind:        surface.CLIValueString,
		Required:    true,
	}
}

func validateLabelFields(fields string) error {
	if fields == "" {
		return nil
	}
	_, err := surfacecli.ParseFields(fields)
	return err
}

func buildLabelListOutput(labels []api.Label, fields string) (labelListOutput, error) {
	out := labelListOutput{Labels: labels}
	if fields != "" {
		items := labels
		if items == nil {
			items = []api.Label{}
		}
		projected, err := surfacecli.ProjectFields(items, fields)
		if err != nil {
			return labelListOutput{}, err
		}
		out.projected = struct {
			Labels any `json:"labels"`
		}{Labels: projected}
	}
	return out, nil
}

func splitLabelNames(raw []string) []string {
	var result []string
	for _, entry := range raw {
		for _, part := range strings.Split(entry, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				result = append(result, trimmed)
			}
		}
	}
	return result
}

func renderLabelDetail(w io.Writer, label *api.Label) error {
	if label == nil {
		return nil
	}
	_, _ = fmt.Fprintf(w, "Name: %s\n", label.Name)
	_, _ = fmt.Fprintf(w, "Color: %s\n", label.Color)
	_, _ = fmt.Fprintf(w, "ID: %d\n", label.ID)
	if label.URL != "" {
		_, _ = fmt.Fprintf(w, "URL: %s\n", label.URL)
	}
	return nil
}

func renderLabelList(w io.Writer, labels []api.Label, emptyMessage string) error {
	if len(labels) == 0 {
		_, err := fmt.Fprintln(w, emptyMessage)
		return err
	}
	for _, l := range labels {
		if _, err := fmt.Fprintf(w, "%s [%s]\n", l.Name, l.Color); err != nil {
			return err
		}
	}
	return nil
}

// SurfaceDeclarations 返回 label 域全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	decls := []surface.Declaration{
		labelListDeclaration(),
		labelViewDeclaration(),
		labelCreateDeclaration(),
		labelUpdateDeclaration(),
		labelDeleteDeclaration(),
	}
	decls = append(decls, issueLabelSurfaceDeclarations()...)
	decls = append(decls, projectLabelSurfaceDeclarations()...)
	decls = append(decls,
		enterpriseLabelListDeclaration(),
		enterpriseLabelViewDeclaration(),
	)
	return decls
}

func labelListDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(), surfacecli.FieldsOption())
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[labelRepoInput, labelListOutput]{
		ID:      "label.list",
		Summary: "List repository labels",
		Path:    []string{"label", "list"},
		Options: options,
		Decode: func(values surface.CLIValues) (labelRepoInput, error) {
			return labelRepoInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Fields: strings.TrimSpace(surfacecli.StringOption(values.Options, "fields")),
			}, nil
		},
		Validate: func(input labelRepoInput) error {
			return validateLabelFields(input.Fields)
		},
		Handler: func(input labelRepoInput, execCtx surface.ExecutionContext) (labelListOutput, error) {
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return labelListOutput{}, err
			}
			labels, err := client.ListLabels(owner, repo)
			if err != nil {
				return labelListOutput{}, fmt.Errorf("failed to list labels: %w", err)
			}
			return buildLabelListOutput(labels, input.Fields)
		},
		RenderText: func(output labelListOutput, context surface.CLITextContext) error {
			return renderLabelList(context.Writer, output.Labels, "No labels found")
		},
	})
}

func labelViewDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[labelNameInput, *api.Label]{
		ID:      "label.view",
		Summary: "View a label",
		Path:    []string{"label", "view"},
		Arguments: []surface.CLIArgument{
			{Name: "name", Description: "Label name", Required: true},
		},
		Options: surfacecli.OwnerRepoOptions(),
		Decode: func(values surface.CLIValues) (labelNameInput, error) {
			return labelNameInput{
				Owner: surfacecli.StringOption(values.Options, "owner"),
				Repo:  surfacecli.StringOption(values.Options, "repo"),
				Name:  surfacecli.Argument(values, "name"),
			}, nil
		},
		Handler: func(input labelNameInput, execCtx surface.ExecutionContext) (*api.Label, error) {
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return nil, err
			}
			label, err := client.GetLabel(owner, repo, input.Name)
			if err != nil {
				return nil, fmt.Errorf("failed to get label: %w", err)
			}
			return label, nil
		},
		RenderText: func(label *api.Label, context surface.CLITextContext) error {
			return renderLabelDetail(context.Writer, label)
		},
	})
}

func labelCreateDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(),
		surface.CLIOption{Name: "name", Shorthand: "n", Description: "Label name (required)", Kind: surface.CLIValueString, Required: true},
		surface.CLIOption{Name: "color", Shorthand: "c", Description: "Label color (6-digit hex, required)", Kind: surface.CLIValueString, Required: true},
	)
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[labelCreateInput, *api.Label]{
		ID:      "label.create",
		Summary: "Create a label",
		Path:    []string{"label", "create"},
		Options: options,
		Decode: func(values surface.CLIValues) (labelCreateInput, error) {
			return labelCreateInput{
				Owner: surfacecli.StringOption(values.Options, "owner"),
				Repo:  surfacecli.StringOption(values.Options, "repo"),
				Name:  surfacecli.StringOption(values.Options, "name"),
				Color: surfacecli.StringOption(values.Options, "color"),
			}, nil
		},
		Validate: func(input labelCreateInput) error {
			return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
		},
		PlanSummary: func(input labelCreateInput) string {
			return fmt.Sprintf("Create label %s in %s", input.Name, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
		},
		Execute: func(input labelCreateInput, execCtx surface.ExecutionContext) (*api.Label, error) {
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return nil, err
			}
			label, err := client.CreateLabel(owner, repo, api.CreateLabelOptions{
				Name:  input.Name,
				Color: input.Color,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to create label: %w", err)
			}
			return label, nil
		},
		RenderText: func(label *api.Label, context surface.CLITextContext) error {
			if label == nil {
				return nil
			}
			_, err := fmt.Fprintf(context.Writer, "Label created: %s [%s]\n", label.Name, label.Color)
			return err
		},
	})
}

func labelUpdateDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(),
		surface.CLIOption{Name: "new-name", Description: "New label name", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "new-color", Description: "New label color", Kind: surface.CLIValueString},
	)
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[labelUpdateInput, *api.Label]{
		ID:      "label.update",
		Summary: "Update a label",
		Path:    []string{"label", "update"},
		Arguments: []surface.CLIArgument{
			{Name: "name", Description: "Original label name", Required: true},
		},
		Options: options,
		Decode: func(values surface.CLIValues) (labelUpdateInput, error) {
			return labelUpdateInput{
				Owner:    surfacecli.StringOption(values.Options, "owner"),
				Repo:     surfacecli.StringOption(values.Options, "repo"),
				Name:     surfacecli.Argument(values, "name"),
				NewName:  surfacecli.StringOption(values.Options, "new-name"),
				NewColor: surfacecli.StringOption(values.Options, "new-color"),
			}, nil
		},
		Validate: func(input labelUpdateInput) error {
			return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
		},
		PlanSummary: func(input labelUpdateInput) string {
			return fmt.Sprintf("Update label %s in %s", input.Name, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
		},
		Execute: func(input labelUpdateInput, execCtx surface.ExecutionContext) (*api.Label, error) {
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return nil, err
			}
			label, err := client.UpdateLabel(owner, repo, input.Name, api.UpdateLabelOptions{
				Name:  input.NewName,
				Color: input.NewColor,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to update label: %w", err)
			}
			return label, nil
		},
		RenderText: func(label *api.Label, context surface.CLITextContext) error {
			if label == nil {
				return nil
			}
			_, err := fmt.Fprintf(context.Writer, "Label updated: %s [%s]\n", label.Name, label.Color)
			return err
		},
	})
}

func labelDeleteDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[labelNameInput, surfacecli.ActionResult]{
		ID:      "label.delete",
		Summary: "Delete a label",
		Path:    []string{"label", "delete"},
		Arguments: []surface.CLIArgument{
			{Name: "name", Description: "Label name", Required: true},
		},
		Options: surfacecli.OwnerRepoOptions(),
		Decode: func(values surface.CLIValues) (labelNameInput, error) {
			return labelNameInput{
				Owner: surfacecli.StringOption(values.Options, "owner"),
				Repo:  surfacecli.StringOption(values.Options, "repo"),
				Name:  surfacecli.Argument(values, "name"),
			}, nil
		},
		Validate: func(input labelNameInput) error {
			return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
		},
		PlanSummary: func(input labelNameInput) string {
			return fmt.Sprintf("Delete label %s from %s", input.Name, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
		},
		Execute: func(input labelNameInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := client.DeleteLabel(owner, repo, input.Name); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to delete label: %w", err)
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Label %s deleted\n", input.Name),
				Data:    map[string]string{"name": input.Name},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func enterpriseLabelListDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[enterpriseLabelListInput, labelListOutput]{
		ID:      "label.enterprise.list",
		Summary: "List enterprise labels",
		Path:    []string{"label", "enterprise", "list"},
		Options: []surface.CLIOption{labelEnterpriseOption(), surfacecli.FieldsOption()},
		Decode: func(values surface.CLIValues) (enterpriseLabelListInput, error) {
			return enterpriseLabelListInput{
				Enterprise: surfacecli.StringOption(values.Options, "enterprise"),
				Fields:     strings.TrimSpace(surfacecli.StringOption(values.Options, "fields")),
			}, nil
		},
		Validate: func(input enterpriseLabelListInput) error {
			return validateLabelFields(input.Fields)
		},
		Handler: func(input enterpriseLabelListInput, execCtx surface.ExecutionContext) (labelListOutput, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return labelListOutput{}, err
			}
			labels, err := client.ListEnterpriseLabels(input.Enterprise)
			if err != nil {
				return labelListOutput{}, fmt.Errorf("failed to list enterprise labels: %w", err)
			}
			return buildLabelListOutput(labels, input.Fields)
		},
		RenderText: func(output labelListOutput, context surface.CLITextContext) error {
			return renderLabelList(context.Writer, output.Labels, "No enterprise labels found")
		},
	})
}

func enterpriseLabelViewDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[enterpriseLabelViewInput, *api.Label]{
		ID:      "label.enterprise.view",
		Summary: "View an enterprise label",
		Path:    []string{"label", "enterprise", "view"},
		Arguments: []surface.CLIArgument{
			{Name: "name", Description: "Label name", Required: true},
		},
		Options: []surface.CLIOption{labelEnterpriseOption()},
		Decode: func(values surface.CLIValues) (enterpriseLabelViewInput, error) {
			return enterpriseLabelViewInput{
				Enterprise: surfacecli.StringOption(values.Options, "enterprise"),
				Name:       surfacecli.Argument(values, "name"),
			}, nil
		},
		Handler: func(input enterpriseLabelViewInput, execCtx surface.ExecutionContext) (*api.Label, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return nil, err
			}
			label, err := client.GetEnterpriseLabel(input.Enterprise, input.Name)
			if err != nil {
				return nil, fmt.Errorf("failed to get enterprise label: %w", err)
			}
			return label, nil
		},
		RenderText: func(label *api.Label, context surface.CLITextContext) error {
			return renderLabelDetail(context.Writer, label)
		},
	})
}
