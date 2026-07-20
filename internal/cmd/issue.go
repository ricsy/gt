package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/ricsy/gt/pkg/api"
	"github.com/spf13/cobra"
)

var (
	issueRepo        string
	issueOwner       string
	issueFilterState string
	issueLimit       int
	issueTitle       string
	issueBody        string
	issueNewState    string
	issueLabels      string
	issueSort        string
	issueDirection   string
	issueMilestone   string
	issueAssignee    string
	issueCreator     string
	issueSearch      string
)

var issueCmd = &cobra.Command{
	Use:   "issue",
	Short: "Manage issues",
	Long:  `Commands for managing Gitee issues`,
}

var issueListCmd = &cobra.Command{
	Use:   "list",
	Short: "List issues",
	RunE:  issueList,
}

var issueViewCmd = &cobra.Command{
	Use:   "view <number>",
	Short: "View an issue",
	Args:  cobra.ExactArgs(1),
	RunE:  issueView,
}

var issueCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an issue",
	RunE:  issueCreate,
}

type issueUpdateOptions struct {
	repo     string
	title    string
	body     string
	bodyFile string
}

var issueUpdateCmd = newIssueUpdateCmd()

var issueStateCmd = &cobra.Command{
	Use:   "state <number>",
	Short: "Set issue state",
	Args:  cobra.ExactArgs(1),
	RunE:  issueState,
}

var issueCommentCmd = &cobra.Command{
	Use:   "comment <number>",
	Short: "Add a comment to an issue",
	Args:  cobra.ExactArgs(1),
	RunE:  issueAddComment,
}

func init() {
	issueCmd.AddCommand(issueListCmd, issueViewCmd, issueCreateCmd, issueUpdateCmd, issueStateCmd, issueCommentCmd)

	issueListCmd.Flags().StringVarP(&issueRepo, "repo", "r", "", "Repository name (required)")
	issueListCmd.Flags().StringVarP(&issueOwner, "owner", "o", "", "Owner name (required)")
	issueListCmd.Flags().StringVar(&issueFilterState, "state", string(api.IssueStateOpen), "Filter by state (open, closed, progressing, rejected, all)")
	issueListCmd.Flags().StringVar(&issueLabels, "labels", "", "Filter by labels (comma-separated)")
	issueListCmd.Flags().StringVar(&issueSort, "sort", "", "Sort by: created, updated")
	issueListCmd.Flags().StringVar(&issueDirection, "direction", "", "Sort direction: asc, desc")
	issueListCmd.Flags().StringVar(&issueMilestone, "milestone", "", "Filter by milestone")
	issueListCmd.Flags().StringVar(&issueAssignee, "assignee", "", "Filter by assignee")
	issueListCmd.Flags().StringVar(&issueCreator, "creator", "", "Filter by creator")
	issueListCmd.Flags().StringVar(&issueSearch, "search", "", "Search keyword")
	issueListCmd.Flags().IntVarP(&issueLimit, "limit", "l", 10, "Maximum number of issues to list")
	_ = issueListCmd.MarkFlagRequired("repo")
	_ = issueListCmd.MarkFlagRequired("owner")

	issueViewCmd.Flags().StringVarP(&issueRepo, "repo", "r", "", "Repository name (required)")
	issueViewCmd.Flags().StringVarP(&issueOwner, "owner", "o", "", "Owner name (required)")
	_ = issueViewCmd.MarkFlagRequired("repo")
	_ = issueViewCmd.MarkFlagRequired("owner")

	issueCreateCmd.Flags().StringVarP(&issueRepo, "repo", "r", "", "Repository name (required)")
	issueCreateCmd.Flags().StringVarP(&issueOwner, "owner", "o", "", "Owner name (required)")
	issueCreateCmd.Flags().StringVarP(&issueTitle, "title", "t", "", "Issue title (required)")
	issueCreateCmd.Flags().StringVarP(&issueBody, "body", "b", "", "Issue body")
	_ = issueCreateCmd.MarkFlagRequired("repo")
	_ = issueCreateCmd.MarkFlagRequired("owner")
	_ = issueCreateCmd.MarkFlagRequired("title")

	issueStateCmd.Flags().StringVarP(&issueRepo, "repo", "r", "", "Repository name (required)")
	issueStateCmd.Flags().StringVarP(&issueOwner, "owner", "o", "", "Owner name (required)")
	issueStateCmd.Flags().StringVarP(&issueNewState, "state", "s", "", "Target state (open, closed, progressing, rejected)")
	_ = issueStateCmd.MarkFlagRequired("repo")
	_ = issueStateCmd.MarkFlagRequired("owner")
	_ = issueStateCmd.MarkFlagRequired("state")

	issueCommentCmd.Flags().StringVarP(&issueRepo, "repo", "r", "", "Repository name (required)")
	issueCommentCmd.Flags().StringVarP(&issueOwner, "owner", "o", "", "Owner name (required)")
	issueCommentCmd.Flags().StringVarP(&issueBody, "body", "b", "", "Comment body (required)")
	_ = issueCommentCmd.MarkFlagRequired("repo")
	_ = issueCommentCmd.MarkFlagRequired("owner")
	_ = issueCommentCmd.MarkFlagRequired("body")

	rootCmd.AddCommand(issueCmd)
}

func newIssueUpdateCmd() *cobra.Command {
	opts := &issueUpdateOptions{}
	cmd := &cobra.Command{
		Use:   "update <number>",
		Short: "Update an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return issueUpdate(cmd, args[0], opts)
		},
	}

	cmd.Flags().StringVarP(&opts.repo, "repo", "r", "", "Repository (owner/repo); defaults to the current repository")
	cmd.Flags().StringVarP(&opts.title, "title", "t", "", "New issue title")
	cmd.Flags().StringVarP(&opts.body, "body", "b", "", "New issue body")
	cmd.Flags().StringVarP(&opts.bodyFile, "body-file", "F", "", "Read the new issue body from a file (use - for stdin)")
	cmd.MarkFlagsMutuallyExclusive("body", "body-file")

	return cmd
}

func issueList(cmd *cobra.Command, args []string) error {
	client, err := getClient()
	if err != nil {
		return err
	}

	issues, err := client.ListIssues(issueOwner, issueRepo, api.ListIssuesOptions{
		State:     issueFilterState,
		Labels:    issueLabels,
		Sort:      issueSort,
		Direction: issueDirection,
		Milestone: issueMilestone,
		Assignee:  issueAssignee,
		Creator:   issueCreator,
		Q:         issueSearch,
		Page:      1,
		PerPage:   issueLimit,
	})
	if err != nil {
		return fmt.Errorf("failed to list issues: %w", err)
	}

	if len(issues) == 0 {
		fmt.Println("No issues found")
		return nil
	}

	for _, issue := range issues {
		fmt.Printf("#%s [%s] %s (by %s)\n", issue.Number, issue.State, issue.Title, issue.User.Login)
	}
	return nil
}

func issueView(cmd *cobra.Command, args []string) error {
	number := args[0]

	client, err := getClient()
	if err != nil {
		return err
	}

	issue, err := client.GetIssue(issueOwner, issueRepo, number)
	if err != nil {
		return fmt.Errorf("failed to get issue: %w", err)
	}

	fmt.Printf("#%s %s\n", issue.Number, issue.Title)
	fmt.Printf("State: %s | Comments: %d\n", issue.State, issue.Comments)
	fmt.Printf("Author: %s | Created: %s\n", issue.User.Login, issue.CreatedAt)
	fmt.Println("\n--- Body ---")
	if issue.Body != "" {
		fmt.Println(issue.Body)
	} else {
		fmt.Println("(No description)")
	}

	if issue.Comments > 0 {
		comments, err := client.ListIssueComments(issueOwner, issueRepo, number)
		if err == nil && len(comments) > 0 {
			fmt.Println("--- Comments ---")
			for _, c := range comments {
				fmt.Printf("[%s] %s: %s", c.CreatedAt, c.User.Login, c.Body)
			}
		}
	}

	return nil
}

func issueCreate(cmd *cobra.Command, args []string) error {
	client, err := getClient()
	if err != nil {
		return err
	}

	issue, err := client.CreateIssue(issueOwner, issueRepo, issueTitle, issueBody)
	if err != nil {
		return fmt.Errorf("failed to create issue: %w", err)
	}

	fmt.Printf("Issue created successfully: #%s %s\n", issue.Number, issue.Title)
	fmt.Printf("URL: %s\n", issue.HTMLURL)
	return nil
}

func issueUpdate(cmd *cobra.Command, number string, opts *issueUpdateOptions) error {
	req, err := buildIssueUpdateRequest(cmd, opts)
	if err != nil {
		return err
	}

	owner, repoName, client, err := resolveRepoClient(opts.repo)
	if err != nil {
		return err
	}

	issue, err := client.UpdateIssue(owner, repoName, number, req)
	if err != nil {
		return fmt.Errorf("failed to update issue: %w", err)
	}

	fmt.Printf("Issue updated successfully: #%s %s\n", issue.Number, issue.Title)
	fmt.Printf("URL: %s\n", issue.HTMLURL)
	return nil
}

func buildIssueUpdateRequest(cmd *cobra.Command, opts *issueUpdateOptions) (api.UpdateIssueRequest, error) {
	titleChanged := cmd.Flags().Changed("title")
	bodyChanged := cmd.Flags().Changed("body")
	bodyFileChanged := cmd.Flags().Changed("body-file")
	if !titleChanged && !bodyChanged && !bodyFileChanged {
		return api.UpdateIssueRequest{}, fmt.Errorf("at least one of --title, --body, or --body-file must be provided")
	}

	req := api.UpdateIssueRequest{}
	if titleChanged {
		req.Title = api.StringPtr(opts.title)
	}
	if bodyChanged {
		req.Body = api.StringPtr(opts.body)
	}
	if bodyFileChanged {
		body, err := readIssueBody(cmd, opts.bodyFile)
		if err != nil {
			return api.UpdateIssueRequest{}, err
		}
		req.Body = api.StringPtr(body)
	}

	return req, nil
}

func readIssueBody(cmd *cobra.Command, path string) (string, error) {
	var (
		body []byte
		err  error
	)
	if path == "-" {
		body, err = io.ReadAll(cmd.InOrStdin())
	} else {
		body, err = os.ReadFile(path)
	}
	if err != nil {
		return "", fmt.Errorf("failed to read issue body from %q: %w", path, err)
	}
	return string(body), nil
}

func issueState(cmd *cobra.Command, args []string) error {
	number := args[0]

	client, err := getClient()
	if err != nil {
		return err
	}

	issue, err := client.UpdateIssueState(issueOwner, issueRepo, number, api.IssueState(issueNewState))
	if err != nil {
		return fmt.Errorf("failed to update issue state: %w", err)
	}

	fmt.Printf("Issue #%s state set to %s\n", issue.Number, issue.State)
	return nil
}

func issueAddComment(cmd *cobra.Command, args []string) error {
	number := args[0]

	client, err := getClient()
	if err != nil {
		return err
	}

	comment, err := client.CreateIssueComment(issueOwner, issueRepo, number, issueBody)
	if err != nil {
		return fmt.Errorf("failed to add comment: %w", err)
	}

	fmt.Printf("Comment added successfully (ID: %d)\n", comment.ID)
	return nil
}
