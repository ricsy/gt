package pr

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

func validatePRNumber(raw string) error {
	number, err := strconv.Atoi(raw)
	if err != nil {
		return fmt.Errorf("invalid PR number: %w", err)
	}
	if number <= 0 {
		return fmt.Errorf("invalid PR number: %d must be positive", number)
	}
	return nil
}

func validatePRTargetState(state string) error {
	switch api.PRState(state) {
	case api.PRStateOpen, api.PRStateClosed:
		return nil
	default:
		return fmt.Errorf("invalid PR state %q: expected open or closed", state)
	}
}

type prListInput struct {
	Repo    string `json:"repo,omitempty"`
	State   string `json:"state,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
	surfacecli.OutputControl
}

type prNumberInput struct {
	Repo   string `json:"repo,omitempty"`
	Number string `json:"number"`
}

type prCreateInput struct {
	Repo  string `json:"repo,omitempty"`
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	Head  string `json:"head,omitempty"`
	Base  string `json:"base,omitempty"`
}

type prMergeInput struct {
	Repo      string `json:"repo,omitempty"`
	Number    string `json:"number"`
	PassGates bool   `json:"pass_gates,omitempty"`
	Force     bool   `json:"force,omitempty"`
}

type prGateInput struct {
	Repo   string `json:"repo,omitempty"`
	Number string `json:"number"`
	Force  bool   `json:"force,omitempty"`
}

type prCommentInput struct {
	Repo   string `json:"repo,omitempty"`
	Number string `json:"number"`
	Body   string `json:"body"`
}

type prStateInput struct {
	Repo   string `json:"repo,omitempty"`
	Number string `json:"number"`
	State  string `json:"state"`
}

var prNumberArg = surfacecli.RequiredArgument("number", "Pull request number")

// SurfaceDeclarations 返回 pr 域全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		prListDeclaration(),
		prViewDeclaration(),
		prCreateDeclaration(),
		prMergeDeclaration(),
		prReviewDeclaration(),
		prTestDeclaration(),
		prCloseDeclaration(),
		prCommentDeclaration(),
		prStateDeclaration(),
	}
}

func prListDeclaration() surface.Declaration {
	options := []surface.CLIOption{
		surfacecli.RepoOption("owner/repo"),
		{Name: "state", Description: "Filter by state: open, closed, merged, all", Kind: surface.CLIValueString, Default: string(api.PRStateOpen)},
	}
	options = append(options, surfacecli.PaginationOptions()...)
	options = append(options, surfacecli.OutputProjectionOptions()...)
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[prListInput, surfacecli.ProjectedOutput[any]]{
		ID:      "pr.list",
		Summary: "List pull requests",
		Path:    []string{"pr", "list"},
		Options: options,
		Decode: func(values surface.CLIValues) (prListInput, error) {
			return prListInput{
				Repo:          surfacecli.StringOption(values.Options, "repo"),
				State:         surfacecli.StringOption(values.Options, "state"),
				Page:          surfacecli.IntOption(values.Options, "page"),
				PerPage:       surfacecli.IntOption(values.Options, "per-page"),
				OutputControl: surfacecli.DecodeOutputControl(values),
			}, nil
		},
		Validate: func(input prListInput) error {
			if err := surfacecli.ValidateOutputControl(input.OutputControl); err != nil {
				return err
			}
			return surfacecli.ValidatePagination(input.Page, input.PerPage)
		},
		Handler: func(input prListInput, execCtx surface.ExecutionContext) (surfacecli.ProjectedOutput[any], error) {
			page := input.Page
			if page <= 0 {
				page = 1
			}
			perPage := input.PerPage
			if perPage <= 0 {
				perPage = 20
			}
			owner, repo, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return surfacecli.ProjectedOutput[any]{}, err
			}
			prs, err := client.ListPRs(owner, repo, api.ListPRsOptions{
				State:   input.State,
				Page:    page,
				PerPage: perPage,
			})
			if err != nil {
				return surfacecli.ProjectedOutput[any]{}, err
			}
			var result any
			if input.Full {
				result = surfacecli.NewPageResult(prs, page, perPage)
			} else {
				result = surfacecli.NewPageResult(cmdruntime.SummarizePRs(prs, input.Compact), page, perPage)
			}
			return surfacecli.WrapProjectedOutput(result, input.Fields)
		},
		RenderText: func(output surfacecli.ProjectedOutput[any], context surface.CLITextContext) error {
			return renderPRListText(output.Value, context.Writer)
		},
	})
}

func renderPRListText(output any, w io.Writer) error {
	switch typed := output.(type) {
	case surfacecli.PageResult[cmdruntime.PRSummary]:
		if len(typed.Items) == 0 {
			_, err := fmt.Fprintln(w, "No pull requests found")
			return err
		}
		for _, pr := range typed.Items {
			if _, err := fmt.Fprintf(w, "#%d\t%s\t[%s]\n", pr.Number, pr.Title, pr.State); err != nil {
				return err
			}
		}
		return nil
	case surfacecli.PageResult[api.PullRequest]:
		if len(typed.Items) == 0 {
			_, err := fmt.Fprintln(w, "No pull requests found")
			return err
		}
		for _, pr := range typed.Items {
			if _, err := fmt.Fprintf(w, "#%d\t%s\t[%s]\n", pr.Number, pr.Title, pr.State); err != nil {
				return err
			}
		}
		return nil
	default:
		_, err := fmt.Fprintln(w, "No pull requests found")
		return err
	}
}

func prViewDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[prNumberInput, *api.PullRequest]{
		ID:        "pr.view",
		Summary:   "View a pull request",
		Path:      []string{"pr", "view"},
		Arguments: []surface.CLIArgument{prNumberArg},
		Options:   []surface.CLIOption{surfacecli.RepoOption("owner/repo")},
		Decode: func(values surface.CLIValues) (prNumberInput, error) {
			return prNumberInput{
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
			}, nil
		},
		Validate: func(input prNumberInput) error {
			return validatePRNumber(input.Number)
		},
		Handler: func(input prNumberInput, execCtx surface.ExecutionContext) (*api.PullRequest, error) {
			owner, repo, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return nil, err
			}
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return nil, fmt.Errorf("invalid PR number: %w", err)
			}
			return client.GetPR(owner, repo, number)
		},
		RenderText: func(pr *api.PullRequest, context surface.CLITextContext) error {
			if pr == nil {
				return nil
			}
			w := context.Writer
			_, _ = fmt.Fprintf(w, "Title: %s\n", pr.Title)
			_, _ = fmt.Fprintf(w, "State: %s\n", pr.State)
			_, _ = fmt.Fprintf(w, "Author: %s\n", pr.User.Login)
			_, _ = fmt.Fprintf(w, "URL: %s\n", pr.HTMLURL)
			_, err := fmt.Fprintf(w, "\n%s\n", pr.Body)
			return err
		},
	})
}

func prCreateDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[prCreateInput, *api.PullRequest]{
		ID:      "pr.create",
		Summary: "Create a pull request",
		Path:    []string{"pr", "create"},
		Options: []surface.CLIOption{
			surfacecli.RepoOption("owner/repo"),
			{Name: "title", Description: "PR title", Kind: surface.CLIValueString},
			{Name: "body", Description: "PR body", Kind: surface.CLIValueString},
			{Name: "head", Description: "Head branch", Kind: surface.CLIValueString},
			{Name: "base", Description: "Base branch", Kind: surface.CLIValueString, Default: "main"},
		},
		Decode: func(values surface.CLIValues) (prCreateInput, error) {
			return prCreateInput{
				Repo:  surfacecli.StringOption(values.Options, "repo"),
				Title: surfacecli.StringOption(values.Options, "title"),
				Body:  surfacecli.StringOption(values.Options, "body"),
				Head:  surfacecli.StringOption(values.Options, "head"),
				Base:  surfacecli.StringOption(values.Options, "base"),
			}, nil
		},
		Validate: func(input prCreateInput) error {
			if strings.TrimSpace(input.Title) == "" {
				return fmt.Errorf("title is required: use --title")
			}
			return nil
		},
		PlanSummary: func(input prCreateInput) string {
			return fmt.Sprintf("Create pull request %q", input.Title)
		},
		Execute: func(input prCreateInput, execCtx surface.ExecutionContext) (*api.PullRequest, error) {
			owner, repo, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return nil, err
			}
			if input.Title == "" {
				return nil, fmt.Errorf("title is required: use --title")
			}
			return client.CreatePR(owner, repo, input.Title, input.Body, input.Head, input.Base)
		},
		RenderText: func(pr *api.PullRequest, context surface.CLITextContext) error {
			if pr == nil {
				return nil
			}
			_, err := fmt.Fprintf(context.Writer, "Created PR #%d: %s\n", pr.Number, pr.HTMLURL)
			return err
		},
	})
}

func prMergeDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[prMergeInput, surfacecli.ActionResult]{
		ID:        "pr.merge",
		Summary:   "Merge a pull request",
		Path:      []string{"pr", "merge"},
		Arguments: []surface.CLIArgument{prNumberArg},
		Options: []surface.CLIOption{
			surfacecli.RepoOption("owner/repo"),
			{Name: "pass-gates", Description: "Pass review and test gates before merge", Kind: surface.CLIValueBool},
			{Name: "force", Description: "Force gate pass when supported for administrators", Kind: surface.CLIValueBool},
		},
		Decode: func(values surface.CLIValues) (prMergeInput, error) {
			return prMergeInput{
				Repo:      surfacecli.StringOption(values.Options, "repo"),
				Number:    surfacecli.Argument(values, "number"),
				PassGates: surfacecli.BoolOption(values.Options, "pass-gates"),
				Force:     surfacecli.BoolOption(values.Options, "force"),
			}, nil
		},
		Validate: func(input prMergeInput) error {
			return validatePRNumber(input.Number)
		},
		PlanSummary: func(input prMergeInput) string {
			return fmt.Sprintf("Merge pull request #%s", input.Number)
		},
		Execute: func(input prMergeInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			owner, repo, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("invalid PR number: %w", err)
			}
			if input.PassGates {
				if err := client.ReviewPR(owner, repo, number, api.ReviewPRRequest{Force: input.Force}); err != nil {
					return surfacecli.ActionResult{}, fmt.Errorf("pass review gate: %w", err)
				}
				if err := client.TestPR(owner, repo, number, api.TestPRRequest{Force: input.Force}); err != nil {
					return surfacecli.ActionResult{}, fmt.Errorf("pass test gate: %w", err)
				}
			}
			if err := client.MergePR(owner, repo, number, api.MergePRRequest{}); err != nil {
				return surfacecli.ActionResult{}, err
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Merged PR #%d\n", number),
				Data:    map[string]any{"number": number, "merged": true},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func prReviewDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[prGateInput, surfacecli.ActionResult]{
		ID:        "pr.review",
		Summary:   "Pass pull request review",
		Path:      []string{"pr", "review"},
		Arguments: []surface.CLIArgument{prNumberArg},
		Options: []surface.CLIOption{
			surfacecli.RepoOption("owner/repo"),
			{Name: "force", Description: "Force review pass when supported for administrators", Kind: surface.CLIValueBool},
		},
		Decode: func(values surface.CLIValues) (prGateInput, error) {
			return prGateInput{
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
				Force:  surfacecli.BoolOption(values.Options, "force"),
			}, nil
		},
		Validate: func(input prGateInput) error {
			return validatePRNumber(input.Number)
		},
		PlanSummary: func(input prGateInput) string {
			return fmt.Sprintf("Pass review for PR #%s", input.Number)
		},
		Execute: func(input prGateInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			owner, repo, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("invalid PR number: %w", err)
			}
			if err := client.ReviewPR(owner, repo, number, api.ReviewPRRequest{Force: input.Force}); err != nil {
				return surfacecli.ActionResult{}, err
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Passed review for PR #%d\n", number),
				Data:    map[string]any{"number": number, "review_passed": true},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func prTestDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[prGateInput, surfacecli.ActionResult]{
		ID:        "pr.test",
		Summary:   "Pass pull request test",
		Path:      []string{"pr", "test"},
		Arguments: []surface.CLIArgument{prNumberArg},
		Options: []surface.CLIOption{
			surfacecli.RepoOption("owner/repo"),
			{Name: "force", Description: "Force test pass when supported for administrators", Kind: surface.CLIValueBool},
		},
		Decode: func(values surface.CLIValues) (prGateInput, error) {
			return prGateInput{
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
				Force:  surfacecli.BoolOption(values.Options, "force"),
			}, nil
		},
		Validate: func(input prGateInput) error {
			return validatePRNumber(input.Number)
		},
		PlanSummary: func(input prGateInput) string {
			return fmt.Sprintf("Pass test for PR #%s", input.Number)
		},
		Execute: func(input prGateInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			owner, repo, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("invalid PR number: %w", err)
			}
			if err := client.TestPR(owner, repo, number, api.TestPRRequest{Force: input.Force}); err != nil {
				return surfacecli.ActionResult{}, err
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Passed test for PR #%d\n", number),
				Data:    map[string]any{"number": number, "test_passed": true},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func prCloseDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[prNumberInput, surfacecli.ActionResult]{
		ID:        "pr.close",
		Summary:   "Close a pull request",
		Path:      []string{"pr", "close"},
		Arguments: []surface.CLIArgument{prNumberArg},
		Options:   []surface.CLIOption{surfacecli.RepoOption("owner/repo")},
		Decode: func(values surface.CLIValues) (prNumberInput, error) {
			return prNumberInput{
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
			}, nil
		},
		Validate: func(input prNumberInput) error {
			return validatePRNumber(input.Number)
		},
		PlanSummary: func(input prNumberInput) string {
			return fmt.Sprintf("Close pull request #%s", input.Number)
		},
		Execute: func(input prNumberInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			owner, repo, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("invalid PR number: %w", err)
			}
			if _, err := client.UpdatePRState(owner, repo, number, api.PRStateClosed); err != nil {
				return surfacecli.ActionResult{}, err
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Closed PR #%d\n", number),
				Data:    map[string]any{"number": number, "state": string(api.PRStateClosed)},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func prCommentDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[prCommentInput, surfacecli.ActionResult]{
		ID:        "pr.comment",
		Summary:   "Comment on a pull request",
		Path:      []string{"pr", "comment"},
		Arguments: []surface.CLIArgument{prNumberArg},
		Options: []surface.CLIOption{
			surfacecli.RepoOption("owner/repo"),
			{Name: "body", Description: "Comment body", Kind: surface.CLIValueString},
		},
		Decode: func(values surface.CLIValues) (prCommentInput, error) {
			return prCommentInput{
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
				Body:   surfacecli.StringOption(values.Options, "body"),
			}, nil
		},
		Validate: func(input prCommentInput) error {
			if err := validatePRNumber(input.Number); err != nil {
				return err
			}
			if strings.TrimSpace(input.Body) == "" {
				return fmt.Errorf("body is required: use --body")
			}
			return nil
		},
		PlanSummary: func(input prCommentInput) string {
			return fmt.Sprintf("Comment on pull request #%s", input.Number)
		},
		Execute: func(input prCommentInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			owner, repo, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if input.Body == "" {
				return surfacecli.ActionResult{}, fmt.Errorf("body is required: use --body")
			}
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("invalid PR number: %w", err)
			}
			if err := client.CreatePRComment(owner, repo, number, input.Body); err != nil {
				return surfacecli.ActionResult{}, err
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Comment added to PR #%d\n", number),
				Data:    map[string]any{"number": number, "commented": true},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func prStateDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[prStateInput, *api.PullRequest]{
		ID:        "pr.state",
		Summary:   "Set PR state",
		Path:      []string{"pr", "state"},
		Arguments: []surface.CLIArgument{prNumberArg},
		Options: []surface.CLIOption{
			surfacecli.RepoOption("owner/repo"),
			{Name: "state", Description: "Target state (open, closed)", Kind: surface.CLIValueString},
		},
		Decode: func(values surface.CLIValues) (prStateInput, error) {
			return prStateInput{
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
				State:  surfacecli.StringOption(values.Options, "state"),
			}, nil
		},
		Validate: func(input prStateInput) error {
			if err := validatePRNumber(input.Number); err != nil {
				return err
			}
			return validatePRTargetState(input.State)
		},
		PlanSummary: func(input prStateInput) string {
			return fmt.Sprintf("Set pull request #%s state to %s", input.Number, input.State)
		},
		Execute: func(input prStateInput, execCtx surface.ExecutionContext) (*api.PullRequest, error) {
			owner, repo, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return nil, err
			}
			number, err := strconv.Atoi(input.Number)
			if err != nil {
				return nil, fmt.Errorf("invalid PR number: %w", err)
			}
			return client.UpdatePRState(owner, repo, number, api.PRState(input.State))
		},
		RenderText: func(pr *api.PullRequest, context surface.CLITextContext) error {
			if pr == nil {
				return nil
			}
			_, err := fmt.Fprintf(context.Writer, "PR #%d state set to %s\n", pr.Number, pr.State)
			return err
		},
	})
}
