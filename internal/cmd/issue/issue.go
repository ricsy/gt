package issue

import (
	"fmt"
	"io"
	"os"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type issueListInput struct {
	Owner     string `json:"owner,omitempty"`
	Repo      string `json:"repo,omitempty"`
	State     string `json:"state,omitempty"`
	Labels    string `json:"labels,omitempty"`
	Sort      string `json:"sort,omitempty"`
	Direction string `json:"direction,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Assignee  string `json:"assignee,omitempty"`
	Creator   string `json:"creator,omitempty"`
	Search    string `json:"search,omitempty"`
	Page      int    `json:"page,omitempty"`
	PerPage   int    `json:"per_page,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	surfacecli.OutputControl
}

type issueViewInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number string `json:"number"`
}

type issueViewOutput struct {
	Issue           *api.Issue         `json:"issue"`
	Comments        []api.IssueComment `json:"comments,omitempty"`
	CommentsWarning string             `json:"comments_warning,omitempty"`
}

type issueCreateInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
}

type issueUpdateInput struct {
	Number           string `json:"number"`
	Repo             string `json:"repo,omitempty"`
	Title            string `json:"title,omitempty"`
	Body             string `json:"body,omitempty"`
	BodyFile         string `json:"body_file,omitempty"`
	TitleProvided    bool   `json:"title_provided,omitempty"`
	BodyProvided     bool   `json:"body_provided,omitempty"`
	BodyFileProvided bool   `json:"body_file_provided,omitempty"`
}

type issueStateInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number string `json:"number"`
	State  string `json:"state"`
}

type issueCommentInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number string `json:"number"`
	Body   string `json:"body"`
}

// SurfaceDeclarations 返回 issue 域全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		issueListDeclaration(),
		issueViewDeclaration(),
		issueCreateDeclaration(),
		issueUpdateDeclaration(),
		issueStateDeclaration(),
		issueCommentDeclaration(),
	}
}

func issueListDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(),
		surface.CLIOption{Name: "state", Description: "Filter by state (open, closed, progressing, rejected, all)", Kind: surface.CLIValueString, Default: string(api.IssueStateOpen)},
		surface.CLIOption{Name: "labels", Description: "Filter by labels (comma-separated)", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "sort", Description: "Sort by: created, updated", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "direction", Description: "Sort direction: asc, desc", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "milestone", Description: "Filter by milestone", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "assignee", Description: "Filter by assignee", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "creator", Description: "Filter by creator", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "search", Description: "Search keyword", Kind: surface.CLIValueString},
		surface.CLIOption{Name: "limit", Shorthand: "l", Description: "Alias for --per-page (default 10)", Kind: surface.CLIValueInt},
	)
	options = append(options, surfacecli.PaginationOptions()...)
	options = append(options, surfacecli.OutputProjectionOptions()...)
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[issueListInput, surfacecli.ProjectedOutput[any]]{
		ID:      "issue.list",
		Summary: "List issues",
		Path:    []string{"issue", "list"},
		Options: options,
		Decode: func(values surface.CLIValues) (issueListInput, error) {
			return issueListInput{
				Owner:         surfacecli.StringOption(values.Options, "owner"),
				Repo:          surfacecli.StringOption(values.Options, "repo"),
				State:         surfacecli.StringOption(values.Options, "state"),
				Labels:        surfacecli.StringOption(values.Options, "labels"),
				Sort:          surfacecli.StringOption(values.Options, "sort"),
				Direction:     surfacecli.StringOption(values.Options, "direction"),
				Milestone:     surfacecli.StringOption(values.Options, "milestone"),
				Assignee:      surfacecli.StringOption(values.Options, "assignee"),
				Creator:       surfacecli.StringOption(values.Options, "creator"),
				Search:        surfacecli.StringOption(values.Options, "search"),
				Page:          surfacecli.IntOption(values.Options, "page"),
				PerPage:       surfacecli.IntOption(values.Options, "per-page"),
				Limit:         surfacecli.IntOption(values.Options, "limit"),
				OutputControl: surfacecli.DecodeOutputControl(values),
			}, nil
		},
		Validate: func(input issueListInput) error {
			if err := surfacecli.ValidateOutputControl(input.OutputControl); err != nil {
				return err
			}
			if err := surfacecli.ValidatePagination(input.Page, input.PerPage); err != nil {
				return err
			}
			_, err := surfacecli.ResolvePerPage(input.PerPage, input.Limit, 10)
			return err
		},
		Handler: func(input issueListInput, execCtx surface.ExecutionContext) (surfacecli.ProjectedOutput[any], error) {
			perPage, err := surfacecli.ResolvePerPage(input.PerPage, input.Limit, 10)
			if err != nil {
				return surfacecli.ProjectedOutput[any]{}, err
			}
			page := input.Page
			if page <= 0 {
				page = 1
			}
			owner, repoName, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return surfacecli.ProjectedOutput[any]{}, err
			}
			issues, err := client.ListIssues(owner, repoName, api.ListIssuesOptions{
				State:     input.State,
				Labels:    input.Labels,
				Sort:      input.Sort,
				Direction: input.Direction,
				Milestone: input.Milestone,
				Assignee:  input.Assignee,
				Creator:   input.Creator,
				Q:         input.Search,
				Page:      page,
				PerPage:   perPage,
			})
			if err != nil {
				return surfacecli.ProjectedOutput[any]{}, fmt.Errorf("failed to list issues: %w", err)
			}
			var result any
			if input.Full {
				result = surfacecli.NewPageResult(issues, page, perPage)
			} else {
				result = surfacecli.NewPageResult(cmdruntime.SummarizeIssues(issues, input.Compact), page, perPage)
			}
			return surfacecli.WrapProjectedOutput(result, input.Fields)
		},
		RenderText: func(output surfacecli.ProjectedOutput[any], context surface.CLITextContext) error {
			return renderIssueListText(output.Value, context.Writer)
		},
	})
}

func renderIssueListText(output any, w io.Writer) error {
	switch typed := output.(type) {
	case surfacecli.PageResult[cmdruntime.IssueSummary]:
		if len(typed.Items) == 0 {
			_, err := fmt.Fprintln(w, "No issues found")
			return err
		}
		for _, issue := range typed.Items {
			if _, err := fmt.Fprintf(w, "#%s [%s] %s (by %s)\n", issue.Number, issue.State, issue.Title, issue.User); err != nil {
				return err
			}
		}
		return nil
	case surfacecli.PageResult[api.Issue]:
		if len(typed.Items) == 0 {
			_, err := fmt.Fprintln(w, "No issues found")
			return err
		}
		for _, issue := range typed.Items {
			if _, err := fmt.Fprintf(w, "#%s [%s] %s (by %s)\n", issue.Number, issue.State, issue.Title, issue.User.Login); err != nil {
				return err
			}
		}
		return nil
	default:
		_, err := fmt.Fprintln(w, "No issues found")
		return err
	}
}

func issueViewDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[issueViewInput, issueViewOutput]{
		ID:      "issue.view",
		Summary: "View an issue",
		Path:    []string{"issue", "view"},
		Arguments: []surface.CLIArgument{
			{Name: "number", Description: "Issue number", Required: true},
		},
		Options: surfacecli.OwnerRepoOptions(),
		Decode: func(values surface.CLIValues) (issueViewInput, error) {
			return issueViewInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
			}, nil
		},
		Handler: func(input issueViewInput, execCtx surface.ExecutionContext) (issueViewOutput, error) {
			owner, repoName, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return issueViewOutput{}, err
			}
			issue, err := client.GetIssue(owner, repoName, input.Number)
			if err != nil {
				return issueViewOutput{}, fmt.Errorf("failed to get issue: %w", err)
			}
			var comments []api.IssueComment
			var commentsWarning string
			if issue.Comments > 0 {
				loaded, err := client.ListIssueComments(owner, repoName, input.Number)
				if err != nil {
					commentsWarning = err.Error()
				} else if len(loaded) > 0 {
					comments = loaded
				}
			}
			return issueViewOutput{Issue: issue, Comments: comments, CommentsWarning: commentsWarning}, nil
		},
		RenderText: func(output issueViewOutput, context surface.CLITextContext) error {
			issue := output.Issue
			if issue == nil {
				return nil
			}
			w := context.Writer
			_, _ = fmt.Fprintf(w, "#%s %s\n", issue.Number, issue.Title)
			_, _ = fmt.Fprintf(w, "State: %s | Comments: %d\n", issue.State, issue.Comments)
			_, _ = fmt.Fprintf(w, "Author: %s | Created: %s\n", issue.User.Login, issue.CreatedAt)
			_, _ = fmt.Fprintln(w, "\n--- Body ---")
			if issue.Body != "" {
				_, _ = fmt.Fprintln(w, issue.Body)
			} else {
				_, _ = fmt.Fprintln(w, "(No description)")
			}
			if len(output.Comments) > 0 {
				_, _ = fmt.Fprintln(w, "--- Comments ---")
				for _, c := range output.Comments {
					_, _ = fmt.Fprintf(w, "[%s] %s: %s\n", c.CreatedAt, c.User.Login, strings.TrimRight(c.Body, "\r\n"))
				}
			}
			if output.CommentsWarning != "" && context.ErrWriter != nil {
				_, _ = fmt.Fprintf(context.ErrWriter, "Warning: failed to load issue comments: %s\n", output.CommentsWarning)
			}
			return nil
		},
	})
}

func issueCreateDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(),
		surface.CLIOption{Name: "title", Shorthand: "t", Description: "Issue title (required)", Kind: surface.CLIValueString, Required: true},
		surface.CLIOption{Name: "body", Shorthand: "b", Description: "Issue body", Kind: surface.CLIValueString},
	)
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[issueCreateInput, *api.Issue]{
		ID:      "issue.create",
		Summary: "Create an issue",
		Path:    []string{"issue", "create"},
		Options: options,
		Decode: func(values surface.CLIValues) (issueCreateInput, error) {
			return issueCreateInput{
				Owner: surfacecli.StringOption(values.Options, "owner"),
				Repo:  surfacecli.StringOption(values.Options, "repo"),
				Title: surfacecli.StringOption(values.Options, "title"),
				Body:  surfacecli.StringOption(values.Options, "body"),
			}, nil
		},
		Validate: func(input issueCreateInput) error {
			return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
		},
		PlanSummary: func(input issueCreateInput) string {
			return fmt.Sprintf("Create issue %q in %s", input.Title, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
		},
		Execute: func(input issueCreateInput, execCtx surface.ExecutionContext) (*api.Issue, error) {
			owner, repoName, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return nil, err
			}
			issue, err := client.CreateIssue(owner, repoName, input.Title, input.Body)
			if err != nil {
				return nil, fmt.Errorf("failed to create issue: %w", err)
			}
			return issue, nil
		},
		RenderText: func(issue *api.Issue, context surface.CLITextContext) error {
			if issue == nil {
				return nil
			}
			_, _ = fmt.Fprintf(context.Writer, "Issue created successfully: #%s %s\n", issue.Number, issue.Title)
			_, err := fmt.Fprintf(context.Writer, "URL: %s\n", issue.HTMLURL)
			return err
		},
	})
}

func issueUpdateDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[issueUpdateInput, *api.Issue]{
		ID:      "issue.update",
		Summary: "Update an issue",
		Path:    []string{"issue", "update"},
		Arguments: []surface.CLIArgument{
			{Name: "number", Description: "Issue number", Required: true},
		},
		Options: []surface.CLIOption{
			{Name: "repo", Shorthand: "r", Description: "Repository (owner/repo); defaults to the current repository", Kind: surface.CLIValueString},
			{Name: "title", Shorthand: "t", Description: "New issue title", Kind: surface.CLIValueString},
			{Name: "body", Shorthand: "b", Description: "New issue body", Kind: surface.CLIValueString},
			{Name: "body-file", Shorthand: "F", Description: "Read the new issue body from a file (use - for stdin)", Kind: surface.CLIValueString},
		},
		Decode: func(values surface.CLIValues) (issueUpdateInput, error) {
			return issueUpdateInput{
				Number:           surfacecli.Argument(values, "number"),
				Repo:             surfacecli.StringOption(values.Options, "repo"),
				Title:            surfacecli.StringOption(values.Options, "title"),
				Body:             surfacecli.StringOption(values.Options, "body"),
				BodyFile:         surfacecli.StringOption(values.Options, "body-file"),
				TitleProvided:    surfacecli.Provided(values, "title"),
				BodyProvided:     surfacecli.Provided(values, "body"),
				BodyFileProvided: surfacecli.Provided(values, "body-file"),
			}, nil
		},
		Validate: validateIssueUpdateInput,
		PlanSummary: func(input issueUpdateInput) string {
			return fmt.Sprintf("Update issue #%s", input.Number)
		},
		Execute: func(input issueUpdateInput, execCtx surface.ExecutionContext) (*api.Issue, error) {
			stdin, _, _ := surfacecli.ExecutionStreams(execCtx)
			req, err := buildIssueUpdateRequest(input, stdin)
			if err != nil {
				return nil, err
			}
			owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return nil, err
			}
			issue, err := client.UpdateIssue(owner, repoName, input.Number, req)
			if err != nil {
				return nil, fmt.Errorf("failed to update issue: %w", err)
			}
			return issue, nil
		},
		RenderText: func(issue *api.Issue, context surface.CLITextContext) error {
			if issue == nil {
				return nil
			}
			_, _ = fmt.Fprintf(context.Writer, "Issue updated successfully: #%s %s\n", issue.Number, issue.Title)
			_, err := fmt.Fprintf(context.Writer, "URL: %s\n", issue.HTMLURL)
			return err
		},
	})
}

func validateIssueUpdateInput(input issueUpdateInput) error {
	if input.BodyProvided && input.BodyFileProvided {
		return fmt.Errorf("--body and --body-file are mutually exclusive")
	}
	if !input.TitleProvided && !input.BodyProvided && !input.BodyFileProvided {
		return fmt.Errorf("at least one of --title, --body, or --body-file must be provided")
	}
	return nil
}

func buildIssueUpdateRequest(input issueUpdateInput, stdin io.Reader) (api.UpdateIssueRequest, error) {
	if err := validateIssueUpdateInput(input); err != nil {
		return api.UpdateIssueRequest{}, err
	}
	req := api.UpdateIssueRequest{}
	if input.TitleProvided {
		req.Title = api.StringPtr(input.Title)
	}
	if input.BodyProvided {
		req.Body = api.StringPtr(input.Body)
	}
	if input.BodyFileProvided {
		body, err := readIssueBody(stdin, input.BodyFile)
		if err != nil {
			return api.UpdateIssueRequest{}, err
		}
		req.Body = api.StringPtr(body)
	}
	return req, nil
}

func readIssueBody(stdin io.Reader, path string) (string, error) {
	var (
		body []byte
		err  error
	)
	if path == "-" {
		if stdin == nil {
			stdin = os.Stdin
		}
		body, err = io.ReadAll(stdin)
	} else {
		body, err = os.ReadFile(path) // #nosec G304 -- user explicitly specifies --body-file path on the CLI
	}
	if err != nil {
		return "", fmt.Errorf("failed to read issue body from %q: %w", path, err)
	}
	return string(body), nil
}

func validateIssueStateInput(input issueStateInput) error {
	if err := cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo); err != nil {
		return err
	}
	if strings.TrimSpace(input.Number) == "" {
		return fmt.Errorf("issue number cannot be empty")
	}
	switch api.IssueState(input.State) {
	case api.IssueStateOpen, api.IssueStateClosed, api.IssueStateProgressing, api.IssueStateRejected:
		return nil
	default:
		return fmt.Errorf("invalid issue state %q: expected open, closed, progressing, or rejected", input.State)
	}
}

func issueStateDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(),
		surface.CLIOption{Name: "state", Shorthand: "s", Description: "Target state (open, closed, progressing, rejected)", Kind: surface.CLIValueString, Required: true},
	)
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[issueStateInput, *api.Issue]{
		ID:      "issue.state",
		Summary: "Set issue state",
		Path:    []string{"issue", "state"},
		Arguments: []surface.CLIArgument{
			{Name: "number", Description: "Issue number", Required: true},
		},
		Options: options,
		Decode: func(values surface.CLIValues) (issueStateInput, error) {
			return issueStateInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
				State:  surfacecli.StringOption(values.Options, "state"),
			}, nil
		},
		Validate: validateIssueStateInput,
		PlanSummary: func(input issueStateInput) string {
			return fmt.Sprintf("Set issue #%s state to %s in %s", input.Number, input.State, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
		},
		Execute: func(input issueStateInput, execCtx surface.ExecutionContext) (*api.Issue, error) {
			owner, repoName, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return nil, err
			}
			issue, err := client.UpdateIssueState(owner, repoName, input.Number, api.IssueState(input.State))
			if err != nil {
				return nil, fmt.Errorf("failed to update issue state: %w", err)
			}
			return issue, nil
		},
		RenderText: func(issue *api.Issue, context surface.CLITextContext) error {
			if issue == nil {
				return nil
			}
			_, err := fmt.Fprintf(context.Writer, "Issue #%s state set to %s\n", issue.Number, issue.State)
			return err
		},
	})
}

func issueCommentDeclaration() surface.Declaration {
	options := append(surfacecli.OwnerRepoOptions(),
		surface.CLIOption{Name: "body", Shorthand: "b", Description: "Comment body (required)", Kind: surface.CLIValueString, Required: true},
	)
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[issueCommentInput, *api.IssueComment]{
		ID:      "issue.comment",
		Summary: "Add a comment to an issue",
		Path:    []string{"issue", "comment"},
		Arguments: []surface.CLIArgument{
			{Name: "number", Description: "Issue number", Required: true},
		},
		Options: options,
		Decode: func(values surface.CLIValues) (issueCommentInput, error) {
			return issueCommentInput{
				Owner:  surfacecli.StringOption(values.Options, "owner"),
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Number: surfacecli.Argument(values, "number"),
				Body:   surfacecli.StringOption(values.Options, "body"),
			}, nil
		},
		Validate: func(input issueCommentInput) error {
			return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
		},
		PlanSummary: func(input issueCommentInput) string {
			return fmt.Sprintf("Add comment to issue #%s in %s", input.Number, cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
		},
		Execute: func(input issueCommentInput, execCtx surface.ExecutionContext) (*api.IssueComment, error) {
			owner, repoName, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
			if err != nil {
				return nil, err
			}
			comment, err := client.CreateIssueComment(owner, repoName, input.Number, input.Body)
			if err != nil {
				return nil, fmt.Errorf("failed to add comment: %w", err)
			}
			return comment, nil
		},
		RenderText: func(comment *api.IssueComment, context surface.CLITextContext) error {
			if comment == nil {
				return nil
			}
			_, err := fmt.Fprintf(context.Writer, "Comment added successfully (ID: %d)\n", comment.ID)
			return err
		},
	})
}
