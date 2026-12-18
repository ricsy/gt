// Package check 提供提交检查项（check run）管理命令的声明与执行逻辑。
package check

import (
	"fmt"
	"strconv"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/api/response"
)

type checkCreateInput struct {
	Owner         string `json:"owner"`
	Repo          string `json:"repo"`
	Name          string `json:"name"`
	HeadSHA       string `json:"head_sha"`
	DetailsURL    string `json:"details_url,omitempty"`
	Status        string `json:"status,omitempty"`
	OutputTitle   string `json:"output_title"`
	OutputSummary string `json:"output_summary"`
	OutputText    string `json:"output_text,omitempty"`
}

type checkIDInput struct {
	Owner      string `json:"owner"`
	Repo       string `json:"repo"`
	CheckRunID string `json:"check_run_id"`
}

type checkUpdateInput struct {
	Owner         string `json:"owner"`
	Repo          string `json:"repo"`
	CheckRunID    string `json:"check_run_id"`
	DetailsURL    string `json:"details_url,omitempty"`
	Status        string `json:"status,omitempty"`
	StartedAt     string `json:"started_at,omitempty"`
	Conclusion    string `json:"conclusion,omitempty"`
	CompletedAt   string `json:"completed_at,omitempty"`
	OutputTitle   string `json:"output_title,omitempty"`
	OutputSummary string `json:"output_summary,omitempty"`
	OutputText    string `json:"output_text,omitempty"`
}

type checkAnnotationsInput struct {
	Owner      string `json:"owner"`
	Repo       string `json:"repo"`
	CheckRunID string `json:"check_run_id"`
	Page       int    `json:"page,omitempty"`
	PerPage    int    `json:"per_page,omitempty"`
	Fields     string `json:"fields,omitempty"`
}

type checkCommitsInput struct {
	Owner   string `json:"owner"`
	Repo    string `json:"repo"`
	Ref     string `json:"ref"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
	Fields  string `json:"fields,omitempty"`
}

func parseCheckRunID(raw string) (int64, error) {
	checkRunID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid check run ID: %w", err)
	}
	return checkRunID, nil
}

// SurfaceDeclarations 返回 check 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[checkCreateInput, *response.CheckRun]{
			ID:      "check.create",
			Summary: "Create a check run",
			Path:    []string{"check", "create"},
			Effects: []surface.Effect{surface.EffectExecute},
			Options: append(surfacecli.OwnerRepoOptions(),
				surface.CLIOption{Name: "name", Shorthand: "n", Description: "Check run name (required)", Kind: surface.CLIValueString, Required: true},
				surface.CLIOption{Name: "head_sha", Shorthand: "s", Description: "Commit SHA (required)", Kind: surface.CLIValueString, Required: true},
				surface.CLIOption{Name: "details_url", Description: "Details URL", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "status", Description: "Status (queued, in_progress, completed)", Kind: surface.CLIValueString, Default: "queued"},
				surface.CLIOption{Name: "output_title", Shorthand: "t", Description: "Output title (required)", Kind: surface.CLIValueString, Required: true},
				surface.CLIOption{Name: "output_summary", Shorthand: "m", Description: "Output summary (required)", Kind: surface.CLIValueString, Required: true},
				surface.CLIOption{Name: "output_text", Description: "Output text", Kind: surface.CLIValueString},
			),
			Decode: func(values surface.CLIValues) (checkCreateInput, error) {
				return checkCreateInput{
					Owner:         surfacecli.StringOption(values.Options, "owner"),
					Repo:          surfacecli.StringOption(values.Options, "repo"),
					Name:          surfacecli.StringOption(values.Options, "name"),
					HeadSHA:       surfacecli.StringOption(values.Options, "head_sha"),
					DetailsURL:    surfacecli.StringOption(values.Options, "details_url"),
					Status:        surfacecli.StringOption(values.Options, "status"),
					OutputTitle:   surfacecli.StringOption(values.Options, "output_title"),
					OutputSummary: surfacecli.StringOption(values.Options, "output_summary"),
					OutputText:    surfacecli.StringOption(values.Options, "output_text"),
				}, nil
			},
			Validate: func(input checkCreateInput) error {
				return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
			},
			PlanSummary: func(input checkCreateInput) string {
				return fmt.Sprintf("Create check run %q on %s", input.Name, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
			},
			Execute: func(input checkCreateInput, execCtx surface.ExecutionContext) (*response.CheckRun, error) {
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return nil, err
				}
				checkRun, err := client.CreateCheckRun(owner, repo, api.CreateCheckRunOptions{
					Name:          input.Name,
					HeadSHA:       input.HeadSHA,
					DetailsURL:    input.DetailsURL,
					Status:        input.Status,
					OutputTitle:   input.OutputTitle,
					OutputSummary: input.OutputSummary,
					OutputText:    input.OutputText,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to create check run: %w", err)
				}
				return checkRun, nil
			},
			RenderText: func(checkRun *response.CheckRun, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Check run created successfully: #%d %s\n", checkRun.ID, checkRun.Name)
				return err
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[checkIDInput, *response.CheckRun]{
			ID:      "check.view",
			Summary: "View a check run",
			Path:    []string{"check", "view"},
			Arguments: []surface.CLIArgument{
				{Name: "check_run_id", Description: "Check run ID", Required: true},
			},
			Options: surfacecli.OwnerRepoOptions(),
			Decode: func(values surface.CLIValues) (checkIDInput, error) {
				return checkIDInput{
					Owner:      surfacecli.StringOption(values.Options, "owner"),
					Repo:       surfacecli.StringOption(values.Options, "repo"),
					CheckRunID: surfacecli.Argument(values, "check_run_id"),
				}, nil
			},
			Handler: func(input checkIDInput, execCtx surface.ExecutionContext) (*response.CheckRun, error) {
				checkRunID, err := parseCheckRunID(input.CheckRunID)
				if err != nil {
					return nil, err
				}
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return nil, err
				}
				checkRun, err := client.GetCheckRun(owner, repo, checkRunID)
				if err != nil {
					return nil, fmt.Errorf("failed to get check run: %w", err)
				}
				return checkRun, nil
			},
			RenderText: func(checkRun *response.CheckRun, context surface.CLITextContext) error {
				_, _ = fmt.Fprintf(context.Writer, "#%d %s\n", checkRun.ID, checkRun.Name)
				_, _ = fmt.Fprintf(context.Writer, "Status: %s | Conclusion: %s\n", checkRun.Status, checkRun.Conclusion)
				_, _ = fmt.Fprintf(context.Writer, "Head SHA: %s\n", checkRun.HeadSHA)
				if checkRun.Output != nil {
					_, _ = fmt.Fprintf(context.Writer, "\n--- Output ---\n%s\n", checkRun.Output.Summary)
				}
				return nil
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[checkUpdateInput, *response.CheckRun]{
			ID:      "check.update",
			Summary: "Update a check run",
			Path:    []string{"check", "update"},
			Effects: []surface.Effect{surface.EffectExecute},
			Arguments: []surface.CLIArgument{
				{Name: "check_run_id", Description: "Check run ID", Required: true},
			},
			Options: append(surfacecli.OwnerRepoOptions(),
				surface.CLIOption{Name: "details_url", Description: "Details URL", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "status", Description: "Status (queued, in_progress, completed)", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "started_at", Description: "Started at (RFC3339 format)", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "conclusion", Description: "Conclusion (neutral, success, failure, cancelled, action_required, timed_out, skipped)", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "completed_at", Description: "Completed at (RFC3339 format)", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "output_title", Description: "Output title", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "output_summary", Description: "Output summary", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "output_text", Description: "Output text", Kind: surface.CLIValueString},
			),
			Decode: func(values surface.CLIValues) (checkUpdateInput, error) {
				return checkUpdateInput{
					Owner:         surfacecli.StringOption(values.Options, "owner"),
					Repo:          surfacecli.StringOption(values.Options, "repo"),
					CheckRunID:    surfacecli.Argument(values, "check_run_id"),
					DetailsURL:    surfacecli.StringOption(values.Options, "details_url"),
					Status:        surfacecli.StringOption(values.Options, "status"),
					StartedAt:     surfacecli.StringOption(values.Options, "started_at"),
					Conclusion:    surfacecli.StringOption(values.Options, "conclusion"),
					CompletedAt:   surfacecli.StringOption(values.Options, "completed_at"),
					OutputTitle:   surfacecli.StringOption(values.Options, "output_title"),
					OutputSummary: surfacecli.StringOption(values.Options, "output_summary"),
					OutputText:    surfacecli.StringOption(values.Options, "output_text"),
				}, nil
			},
			Validate: func(input checkUpdateInput) error {
				return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
			},
			PlanSummary: func(input checkUpdateInput) string {
				return fmt.Sprintf("Update check run #%s on %s", input.CheckRunID, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
			},
			Execute: func(input checkUpdateInput, execCtx surface.ExecutionContext) (*response.CheckRun, error) {
				checkRunID, err := parseCheckRunID(input.CheckRunID)
				if err != nil {
					return nil, err
				}
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return nil, err
				}
				checkRun, err := client.UpdateCheckRun(owner, repo, checkRunID, api.UpdateCheckRunOptions{
					DetailsURL:    input.DetailsURL,
					Status:        input.Status,
					StartedAt:     input.StartedAt,
					Conclusion:    input.Conclusion,
					CompletedAt:   input.CompletedAt,
					OutputTitle:   input.OutputTitle,
					OutputSummary: input.OutputSummary,
					OutputText:    input.OutputText,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to update check run: %w", err)
				}
				return checkRun, nil
			},
			RenderText: func(checkRun *response.CheckRun, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Check run #%d updated successfully\n", checkRun.ID)
				return err
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[checkAnnotationsInput, surfacecli.ProjectedOutput[[]response.CheckAnnotation]]{
			ID:      "check.annotations",
			Summary: "Get check run annotations",
			Path:    []string{"check", "annotations"},
			Arguments: []surface.CLIArgument{
				{Name: "check_run_id", Description: "Check run ID", Required: true},
			},
			Options: append(append(surfacecli.OwnerRepoOptions(), surfacecli.PaginationOptions()...), surfacecli.FieldsOption()),
			Decode: func(values surface.CLIValues) (checkAnnotationsInput, error) {
				return checkAnnotationsInput{
					Owner:      surfacecli.StringOption(values.Options, "owner"),
					Repo:       surfacecli.StringOption(values.Options, "repo"),
					CheckRunID: surfacecli.Argument(values, "check_run_id"),
					Page:       surfacecli.IntOption(values.Options, "page"),
					PerPage:    surfacecli.IntOption(values.Options, "per-page"),
					Fields:     strings.TrimSpace(surfacecli.StringOption(values.Options, "fields")),
				}, nil
			},
			Validate: func(input checkAnnotationsInput) error {
				if err := surfacecli.ValidatePagination(input.Page, input.PerPage); err != nil {
					return err
				}
				return surfacecli.ValidateFields(input.Fields)
			},
			Handler: func(input checkAnnotationsInput, execCtx surface.ExecutionContext) (surfacecli.ProjectedOutput[[]response.CheckAnnotation], error) {
				checkRunID, err := parseCheckRunID(input.CheckRunID)
				if err != nil {
					return surfacecli.ProjectedOutput[[]response.CheckAnnotation]{}, err
				}
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return surfacecli.ProjectedOutput[[]response.CheckAnnotation]{}, err
				}
				annotations, err := client.GetCheckRunAnnotations(owner, repo, checkRunID, api.ListCheckRunAnnotationsOptions{
					Page:    input.Page,
					PerPage: input.PerPage,
				})
				if err != nil {
					return surfacecli.ProjectedOutput[[]response.CheckAnnotation]{}, fmt.Errorf("failed to get check run annotations: %w", err)
				}
				if annotations == nil {
					annotations = []response.CheckAnnotation{}
				}
				return surfacecli.WrapProjectedOutput(annotations, input.Fields)
			},
			RenderText: func(output surfacecli.ProjectedOutput[[]response.CheckAnnotation], context surface.CLITextContext) error {
				if len(output.Value) == 0 {
					_, err := fmt.Fprintln(context.Writer, "No annotations found")
					return err
				}
				for _, a := range output.Value {
					_, _ = fmt.Fprintf(context.Writer, "[%s] %s:%d-%d %s\n", a.AnnotationLevel, a.Path, a.StartLine, a.EndLine, a.Message)
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[checkCommitsInput, surfacecli.ProjectedOutput[[]response.CheckRun]]{
			ID:      "check.commits",
			Summary: "List check runs for a commit",
			Path:    []string{"check", "commits"},
			Arguments: []surface.CLIArgument{
				{Name: "ref", Description: "Commit reference", Required: true},
			},
			Options: append(append(surfacecli.OwnerRepoOptions(), surfacecli.PaginationOptions()...), surfacecli.FieldsOption()),
			Decode: func(values surface.CLIValues) (checkCommitsInput, error) {
				return checkCommitsInput{
					Owner:   surfacecli.StringOption(values.Options, "owner"),
					Repo:    surfacecli.StringOption(values.Options, "repo"),
					Ref:     surfacecli.Argument(values, "ref"),
					Page:    surfacecli.IntOption(values.Options, "page"),
					PerPage: surfacecli.IntOption(values.Options, "per-page"),
					Fields:  strings.TrimSpace(surfacecli.StringOption(values.Options, "fields")),
				}, nil
			},
			Validate: func(input checkCommitsInput) error {
				if err := surfacecli.ValidatePagination(input.Page, input.PerPage); err != nil {
					return err
				}
				return surfacecli.ValidateFields(input.Fields)
			},
			Handler: func(input checkCommitsInput, execCtx surface.ExecutionContext) (surfacecli.ProjectedOutput[[]response.CheckRun], error) {
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return surfacecli.ProjectedOutput[[]response.CheckRun]{}, err
				}
				checkRuns, err := client.ListCommitCheckRuns(owner, repo, input.Ref, api.ListCheckRunsOptions{
					Page:    input.Page,
					PerPage: input.PerPage,
				})
				if err != nil {
					return surfacecli.ProjectedOutput[[]response.CheckRun]{}, fmt.Errorf("failed to list commit check runs: %w", err)
				}
				if checkRuns == nil {
					checkRuns = []response.CheckRun{}
				}
				return surfacecli.WrapProjectedOutput(checkRuns, input.Fields)
			},
			RenderText: func(output surfacecli.ProjectedOutput[[]response.CheckRun], context surface.CLITextContext) error {
				if len(output.Value) == 0 {
					_, err := fmt.Fprintln(context.Writer, "No check runs found")
					return err
				}
				for _, cr := range output.Value {
					_, _ = fmt.Fprintf(context.Writer, "#%d [%s] %s (%s)\n", cr.ID, cr.Status, cr.Name, cr.HeadSHA)
				}
				return nil
			},
		}),
	}
}
