package api

import (
	"fmt"

	"github.com/ricsy/gt/pkg/api/response"
	"github.com/ricsy/gt/pkg/util"
)

// IssueState is an alias for response.IssueState
type IssueState = response.IssueState

const (
	IssueStateOpen        = response.IssueStateOpen
	IssueStateClosed      = response.IssueStateClosed
	IssueStateProgressing = response.IssueStateProgressing
	IssueStateRejected    = response.IssueStateRejected
	IssueStateAll         = response.IssueStateAll
)

// Issue is an alias for response.Issue
type Issue = response.Issue

// Label is an alias for response.Label
type Label = response.Label

// User is an alias for response.UserBasic
type User = response.UserBasic

// IssueComment is an alias for response.IssueComment
type IssueComment = response.IssueComment

// Milestone is an alias for response.Milestone
type Milestone = response.Milestone

// Project is an alias for response.Project
type Project = response.Project

// ListIssuesOptions is an alias for response.ListIssuesOptions
type ListIssuesOptions = response.ListIssuesOptions

// CreateIssueRequest is an alias for response.CreateIssueRequest
type CreateIssueRequest = response.CreateIssueRequest

// UpdateIssueRequest is an alias for response.UpdateIssueRequest
type UpdateIssueRequest = response.UpdateIssueRequest

// ListIssues lists issues in a repository
func (c *Client) ListIssues(owner, repo string, opts ListIssuesOptions) ([]Issue, error) {
	var issues []Issue
	err := c.doFromEndpointWithQuery(Issues.List, []interface{}{owner, repo}, buildQuery(opts), nil, &issues)
	if err != nil {
		return nil, err
	}
	return issues, nil
}

// buildQuery builds query string from ListIssuesOptions
func buildQuery(opts ListIssuesOptions) string {
	params := []string{
		"state", opts.State,
		"labels", opts.Labels,
		"sort", opts.Sort,
		"direction", opts.Direction,
		"milestone", opts.Milestone,
		"assignee", opts.Assignee,
		"creator", opts.Creator,
		"program", opts.Program,
		"q", opts.Q,
	}
	if opts.SecurityHole != nil {
		params = append(params, "security_hole", fmt.Sprintf("%t", *opts.SecurityHole))
	}
	params = append(params, paginationParams(opts.Page, opts.PerPage)...)
	if opts.Since != "" {
		params = append(params, "since", opts.Since)
	}
	if opts.Schedule != "" {
		params = append(params, "schedule", opts.Schedule)
	}
	if opts.Deadline != "" {
		params = append(params, "deadline", opts.Deadline)
	}
	if opts.CreatedAt != "" {
		params = append(params, "created_at", opts.CreatedAt)
	}
	if opts.FinishedAt != "" {
		params = append(params, "finished_at", opts.FinishedAt)
	}
	return util.BuildQuery(params...)
}

// GetIssue gets a single issue
func (c *Client) GetIssue(owner, repo, number string) (*Issue, error) {
	var issue Issue
	err := c.DoFromEndpoint(Issues.Get, []interface{}{owner, repo, number}, nil, &issue)
	if err != nil {
		return nil, err
	}
	return &issue, nil
}

// CreateIssue creates a new issue
func (c *Client) CreateIssue(owner, repo, title, body string) (*Issue, error) {
	return c.CreateIssueWithRequest(owner, repo, CreateIssueRequest{Title: title, Body: body})
}

// CreateIssueWithRequest creates a new issue using a typed CreateIssueRequest.
func (c *Client) CreateIssueWithRequest(owner, repo string, req CreateIssueRequest) (*Issue, error) {
	req.Repo = repo
	var issue Issue
	err := c.DoFromEndpoint(Issues.Create, []interface{}{owner}, req, &issue)
	if err != nil {
		return nil, err
	}
	return &issue, nil
}

// UpdateIssue updates an issue
func (c *Client) UpdateIssue(owner, repo, number string, req UpdateIssueRequest) (*Issue, error) {
	req.Repo = repo
	var issue Issue
	err := c.DoFromEndpoint(Issues.Update, []interface{}{owner, number}, req, &issue)
	if err != nil {
		return nil, err
	}
	return &issue, nil
}

// UpdateIssueState updates an issue's state (open/closed/progressing)
// Note: rejected state is not supported by the API for updates
func (c *Client) UpdateIssueState(owner, repo, number string, state IssueState) (*Issue, error) {
	req := map[string]string{"state": string(state), "repo": repo}
	var issue Issue
	err := c.DoFromEndpoint(Issues.Update, []interface{}{owner, number}, req, &issue)
	if err != nil {
		return nil, err
	}
	return &issue, nil
}

// ListIssueComments lists comments for an issue
func (c *Client) ListIssueComments(owner, repo, number string) ([]IssueComment, error) {
	var comments []IssueComment
	err := c.DoFromEndpoint(IssueComments.List, []interface{}{owner, repo, number}, nil, &comments)
	if err != nil {
		return nil, err
	}
	return comments, nil
}

// CreateIssueComment creates a comment on an issue
func (c *Client) CreateIssueComment(owner, repo, number, body string) (*IssueComment, error) {
	req := map[string]string{"body": body}
	var comment IssueComment
	err := c.DoFromEndpoint(IssueComments.Create, []interface{}{owner, repo, number}, req, &comment)
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// CreateLabelOptions is an alias for response.CreateLabelOptions
type CreateLabelOptions = response.CreateLabelOptions

// UpdateLabelOptions is an alias for response.UpdateLabelOptions
type UpdateLabelOptions = response.UpdateLabelOptions

// ListLabels lists labels for a repo
func (c *Client) ListLabels(owner, repo string) ([]response.Label, error) {
	var labels []response.Label
	err := c.DoFromEndpoint(Labels.List, []interface{}{owner, repo}, nil, &labels)
	if err != nil {
		return nil, err
	}
	return labels, nil
}

// GetLabel gets a single label
func (c *Client) GetLabel(owner, repo, name string) (*response.Label, error) {
	var label response.Label
	err := c.DoFromEndpoint(Labels.Get, []interface{}{owner, repo, name}, nil, &label)
	if err != nil {
		return nil, err
	}
	return &label, nil
}

// CreateLabel creates a new label
func (c *Client) CreateLabel(owner, repo string, opts response.CreateLabelOptions) (*response.Label, error) {
	var label response.Label
	err := c.DoFromEndpoint(Labels.Create, []interface{}{owner, repo}, opts, &label)
	if err != nil {
		return nil, err
	}
	return &label, nil
}

// UpdateLabel updates a label
func (c *Client) UpdateLabel(owner, repo, originalName string, opts response.UpdateLabelOptions) (*response.Label, error) {
	var label response.Label
	err := c.DoFromEndpoint(Labels.Update, []interface{}{owner, repo, originalName}, opts, &label)
	if err != nil {
		return nil, err
	}
	return &label, nil
}

// DeleteLabel deletes a label
func (c *Client) DeleteLabel(owner, repo, name string) error {
	return c.DoFromEndpoint(Labels.Delete, []interface{}{owner, repo, name}, nil, nil)
}

// ListIssueLabels lists labels for an issue
func (c *Client) ListIssueLabels(owner, repo, number string) ([]response.Label, error) {
	var labels []response.Label
	err := c.DoFromEndpoint(IssueLabels.List, []interface{}{owner, repo, number}, nil, &labels)
	if err != nil {
		return nil, err
	}
	return labels, nil
}

// AddIssueLabels adds labels to an issue
func (c *Client) AddIssueLabels(owner, repo, number string, names []string) ([]response.Label, error) {
	var labels []response.Label
	err := c.DoFromEndpoint(IssueLabels.Create, []interface{}{owner, repo, number}, names, &labels)
	if err != nil {
		return nil, err
	}
	return labels, nil
}

// ReplaceIssueLabels replaces all labels for an issue
func (c *Client) ReplaceIssueLabels(owner, repo, number string, names []string) ([]response.Label, error) {
	var labels []response.Label
	err := c.DoFromEndpoint(IssueLabels.Replace, []interface{}{owner, repo, number}, names, &labels)
	if err != nil {
		return nil, err
	}
	return labels, nil
}

// DeleteAllIssueLabels deletes all labels from an issue
func (c *Client) DeleteAllIssueLabels(owner, repo, number string) error {
	return c.DoFromEndpoint(IssueLabels.Delete, []interface{}{owner, repo, number}, nil, nil)
}

// DeleteIssueLabel deletes a specific label from an issue
func (c *Client) DeleteIssueLabel(owner, repo, number, name string) error {
	return c.DoFromEndpoint(IssueLabels.Remove, []interface{}{owner, repo, number, name}, nil, nil)
}

// ListProjectLabels lists project labels for a repo
func (c *Client) ListProjectLabels(owner, repo string) ([]response.ProjectLabel, error) {
	var labels []response.ProjectLabel
	err := c.DoFromEndpoint(ProjectLabels.List, []interface{}{owner, repo}, nil, &labels)
	if err != nil {
		return nil, err
	}
	return labels, nil
}

// AddProjectLabels adds labels to a project
func (c *Client) AddProjectLabels(owner, repo string, names []string) ([]response.ProjectLabel, error) {
	var labels []response.ProjectLabel
	err := c.DoFromEndpoint(ProjectLabels.Create, []interface{}{owner, repo}, names, &labels)
	if err != nil {
		return nil, err
	}
	return labels, nil
}

// ReplaceProjectLabels replaces all project labels
func (c *Client) ReplaceProjectLabels(owner, repo string, names []string) ([]response.ProjectLabel, error) {
	var labels []response.ProjectLabel
	err := c.DoFromEndpoint(ProjectLabels.Replace, []interface{}{owner, repo}, names, &labels)
	if err != nil {
		return nil, err
	}
	return labels, nil
}

// DeleteProjectLabels deletes project labels
func (c *Client) DeleteProjectLabels(owner, repo string, names []string) error {
	return c.DoFromEndpoint(ProjectLabels.Delete, []interface{}{owner, repo}, names, nil)
}

// ListEnterpriseLabels lists labels for an enterprise
func (c *Client) ListEnterpriseLabels(enterprise string) ([]response.Label, error) {
	var labels []response.Label
	err := c.DoFromEndpoint(EnterpriseLabels.List, []interface{}{enterprise}, nil, &labels)
	if err != nil {
		return nil, err
	}
	return labels, nil
}

// GetEnterpriseLabel gets a single enterprise label
func (c *Client) GetEnterpriseLabel(enterprise, name string) (*response.Label, error) {
	var label response.Label
	err := c.DoFromEndpoint(EnterpriseLabels.Get, []interface{}{enterprise, name}, nil, &label)
	if err != nil {
		return nil, err
	}
	return &label, nil
}

// ListMilestonesOptions is an alias for response.ListMilestonesOptions
type ListMilestonesOptions = response.ListMilestonesOptions

// CreateMilestoneOptions is an alias for response.CreateMilestoneOptions
type CreateMilestoneOptions = response.CreateMilestoneOptions

// UpdateMilestoneOptions is an alias for response.UpdateMilestoneOptions
type UpdateMilestoneOptions = response.UpdateMilestoneOptions

// ListMilestones lists milestones for a repo
func (c *Client) ListMilestones(owner, repo string, opts ListMilestonesOptions) ([]response.Milestone, error) {
	var milestones []response.Milestone
	query := buildMilestonesQuery(opts)
	err := c.doFromEndpointWithQuery(Milestones.List, []interface{}{owner, repo}, query, nil, &milestones)
	if err != nil {
		return nil, err
	}
	return milestones, nil
}

// GetMilestone gets a single milestone
func (c *Client) GetMilestone(owner, repo string, number int) (*response.Milestone, error) {
	var milestone response.Milestone
	err := c.DoFromEndpoint(Milestones.Get, []interface{}{owner, repo, number}, nil, &milestone)
	if err != nil {
		return nil, err
	}
	return &milestone, nil
}

// CreateMilestone creates a new milestone
func (c *Client) CreateMilestone(owner, repo string, opts CreateMilestoneOptions) (*response.Milestone, error) {
	var milestone response.Milestone
	err := c.DoFromEndpoint(Milestones.Create, []interface{}{owner, repo}, opts, &milestone)
	if err != nil {
		return nil, err
	}
	return &milestone, nil
}

// UpdateMilestone updates a milestone
func (c *Client) UpdateMilestone(owner, repo string, number int, opts UpdateMilestoneOptions) (*response.Milestone, error) {
	var milestone response.Milestone
	err := c.DoFromEndpoint(Milestones.Update, []interface{}{owner, repo, number}, opts, &milestone)
	if err != nil {
		return nil, err
	}
	return &milestone, nil
}

// DeleteMilestone deletes a milestone
func (c *Client) DeleteMilestone(owner, repo string, number int) error {
	return c.DoFromEndpoint(Milestones.Delete, []interface{}{owner, repo, number}, nil, nil)
}

func buildMilestonesQuery(opts ListMilestonesOptions) string {
	var params []string
	if opts.State != "" {
		params = append(params, "state", opts.State)
	}
	if opts.Sort != "" {
		params = append(params, "sort", opts.Sort)
	}
	if opts.Direction != "" {
		params = append(params, "direction", opts.Direction)
	}
	params = append(params, paginationParams(opts.Page, opts.PerPage)...)
	return buildOptionalQuery(params...)
}
