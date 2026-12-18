package api

import (
	"github.com/ricsy/gt/pkg/api/response"
	"github.com/ricsy/gt/pkg/util"
)

// CreateCheckRunOptions is an alias for response.CreateCheckRunOptions
type CreateCheckRunOptions = response.CreateCheckRunOptions

// UpdateCheckRunOptions is an alias for response.UpdateCheckRunOptions
type UpdateCheckRunOptions = response.UpdateCheckRunOptions

// ListCheckRunsOptions is an alias for response.ListCheckRunsOptions
type ListCheckRunsOptions = response.ListCheckRunsOptions

// CreateCheckRun creates a new check run
func (c *Client) CreateCheckRun(owner, repo string, opts CreateCheckRunOptions) (*response.CheckRun, error) {
	var checkRun response.CheckRun
	err := c.DoFromEndpoint(CheckRuns.Create, []interface{}{owner, repo}, opts, &checkRun)
	if err != nil {
		return nil, err
	}
	return &checkRun, nil
}

// GetCheckRun gets a single check run
func (c *Client) GetCheckRun(owner, repo string, checkRunID int64) (*response.CheckRun, error) {
	var checkRun response.CheckRun
	err := c.DoFromEndpoint(CheckRuns.Get, []interface{}{owner, repo, checkRunID}, nil, &checkRun)
	if err != nil {
		return nil, err
	}
	return &checkRun, nil
}

// UpdateCheckRun updates a check run
func (c *Client) UpdateCheckRun(owner, repo string, checkRunID int64, opts UpdateCheckRunOptions) (*response.CheckRun, error) {
	var checkRun response.CheckRun
	err := c.DoFromEndpoint(CheckRuns.Update, []interface{}{owner, repo, checkRunID}, opts, &checkRun)
	if err != nil {
		return nil, err
	}
	return &checkRun, nil
}

// GetCheckRunAnnotations gets annotations for a check run
func (c *Client) GetCheckRunAnnotations(owner, repo string, checkRunID int64, opts ListCheckRunsOptions) ([]response.CheckAnnotation, error) {
	var annotations []response.CheckAnnotation
	query := util.BuildQuery(paginationParams(opts.Page, opts.PerPage)...)
	err := c.doFromEndpointWithQuery(CheckRuns.GetAnnotations, []interface{}{owner, repo, checkRunID}, query, nil, &annotations)
	if err != nil {
		return nil, err
	}
	return annotations, nil
}

// ListCommitCheckRuns lists check runs for a commit
func (c *Client) ListCommitCheckRuns(owner, repo, ref string, opts ListCheckRunsOptions) ([]response.CheckRun, error) {
	var result response.CheckRunList
	err := c.DoFromEndpoint(CheckRuns.GetCommitCheckRuns, []interface{}{owner, repo, ref}, opts, &result)
	if err != nil {
		return nil, err
	}
	return result.CheckRuns, nil
}
