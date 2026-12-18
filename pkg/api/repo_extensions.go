package api

import (
	"fmt"
	"strconv"

	"github.com/ricsy/gt/pkg/api/response"
	"github.com/ricsy/gt/pkg/util"
)

// Release is an alias for response.Release
type Release = response.Release

// CreateReleaseOptions is an alias for response.CreateReleaseOptions
type CreateReleaseOptions = response.CreateReleaseOptions

// UpdateReleaseOptions is an alias for response.UpdateReleaseOptions
type UpdateReleaseOptions = response.UpdateReleaseOptions

// ListReleases lists releases for a repository
func (c *Client) ListReleases(owner, repo string) ([]Release, error) {
	return c.ListReleasesWithPagination(owner, repo, 0, 0)
}

// ListReleasesWithPagination lists releases for a repository with optional pagination.
func (c *Client) ListReleasesWithPagination(owner, repo string, page, perPage int) ([]Release, error) {
	var releases []Release
	query := buildOptionalQuery(paginationParams(page, perPage)...)
	err := c.doFromEndpointWithQuery(Releases.List, []interface{}{owner, repo}, query, nil, &releases)
	if err != nil {
		return nil, err
	}
	return releases, nil
}

// GetRelease gets a release by tag
func (c *Client) GetRelease(owner, repo, tag string) (*Release, error) {
	var release Release
	err := c.DoFromEndpoint(Releases.Get, []interface{}{owner, repo, tag}, nil, &release)
	if err != nil {
		return nil, err
	}
	return &release, nil
}

// GetReleaseByID gets a release by ID
func (c *Client) GetReleaseByID(owner, repo string, id int64) (*Release, error) {
	var release Release
	err := c.DoFromEndpoint(Releases.GetByID, []interface{}{owner, repo, id}, nil, &release)
	if err != nil {
		return nil, err
	}
	return &release, nil
}

// CreateRelease creates a new release
func (c *Client) CreateRelease(owner, repo string, opts CreateReleaseOptions) (*Release, error) {
	var release Release
	err := c.DoFromEndpoint(Releases.Create, []interface{}{owner, repo}, opts, &release)
	if err != nil {
		return nil, err
	}
	return &release, nil
}

// DeleteRelease deletes a release by tag
func (c *Client) DeleteRelease(owner, repo, tag string) error {
	release, err := c.GetRelease(owner, repo, tag)
	if err != nil {
		return err
	}
	if release == nil || release.ID <= 0 {
		var id int64
		if release != nil {
			id = release.ID
		}
		return fmt.Errorf("release for tag %q has invalid id %d", tag, id)
	}
	return c.DoFromEndpoint(Releases.Delete, []interface{}{owner, repo, release.ID}, nil, nil)
}

// UpdateRelease updates a release
func (c *Client) UpdateRelease(owner, repo string, releaseID int64, opts UpdateReleaseOptions) (*Release, error) {
	var release Release
	err := c.DoFromEndpoint(Releases.Update, []interface{}{owner, repo, releaseID}, opts, &release)
	if err != nil {
		return nil, err
	}
	return &release, nil
}

// GetLatestRelease gets the latest release for a repository
func (c *Client) GetLatestRelease(owner, repo string) (*Release, error) {
	var release Release
	err := c.DoFromEndpoint(Releases.Latest, []interface{}{owner, repo}, nil, &release)
	if err != nil {
		return nil, err
	}
	return &release, nil
}

// GetTrafficDataOptions is an alias for response.GetTrafficDataOptions
type GetTrafficDataOptions = response.GetTrafficDataOptions

// GetTrafficData gets repository traffic data
func (c *Client) GetTrafficData(owner, repo string, opts GetTrafficDataOptions) (*response.TrafficData, error) {
	var trafficData response.TrafficData
	err := c.DoFromEndpoint(RepoStats.Get, []interface{}{owner, repo}, opts, &trafficData)
	if err != nil {
		return nil, err
	}
	return &trafficData, nil
}

// GetRepoLanguages gets repository language statistics
func (c *Client) GetRepoLanguages(owner, repo string) (*response.Languages, error) {
	var languages response.Languages
	err := c.DoFromEndpoint(RepoLanguages.Get, []interface{}{owner, repo}, nil, &languages)
	if err != nil {
		return nil, err
	}
	return &languages, nil
}

// GetRepoContributors gets repository contributors
func (c *Client) GetRepoContributors(owner, repo string) ([]response.Contributor, error) {
	var contributors []response.Contributor
	err := c.DoFromEndpoint(RepoContributors.Get, []interface{}{owner, repo}, nil, &contributors)
	if err != nil {
		return nil, err
	}
	return contributors, nil
}

// Webhook is an alias for response.Webhook
type Webhook = response.Webhook

// CreateWebhookOptions is an alias for response.CreateWebhookOptions
type CreateWebhookOptions = response.CreateWebhookOptions

// UpdateWebhookOptions is an alias for response.UpdateWebhookOptions
type UpdateWebhookOptions = response.UpdateWebhookOptions

// ListWebhooksOptions is an alias for response.ListWebhooksOptions
type ListWebhooksOptions = response.ListWebhooksOptions

// ListWebhooks lists webhooks for a repository
func (c *Client) ListWebhooks(owner, repo string, opts ListWebhooksOptions) ([]Webhook, error) {
	query := buildWebhookQuery(opts)
	var webhooks []Webhook
	err := c.doFromEndpointWithQuery(Webhooks.List, []interface{}{owner, repo}, query, nil, &webhooks)
	if err != nil {
		return nil, err
	}
	return webhooks, nil
}

func buildWebhookQuery(opts ListWebhooksOptions) string {
	var params []string
	if opts.Page > 0 {
		params = append(params, "page", strconv.Itoa(opts.Page))
	}
	if opts.PerPage > 0 {
		params = append(params, "per_page", strconv.Itoa(opts.PerPage))
	}
	return util.BuildQuery(params...)
}

// GetWebhook gets a single webhook
func (c *Client) GetWebhook(owner, repo string, id int64) (*Webhook, error) {
	var webhook Webhook
	err := c.DoFromEndpoint(Webhooks.Get, []interface{}{owner, repo, id}, nil, &webhook)
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

// CreateWebhook creates a new webhook
func (c *Client) CreateWebhook(owner, repo string, opts CreateWebhookOptions) (*Webhook, error) {
	var webhook Webhook
	err := c.DoFromEndpoint(Webhooks.Create, []interface{}{owner, repo}, opts, &webhook)
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

// UpdateWebhook updates a webhook
func (c *Client) UpdateWebhook(owner, repo string, id int64, opts UpdateWebhookOptions) (*Webhook, error) {
	var webhook Webhook
	err := c.DoFromEndpoint(Webhooks.Update, []interface{}{owner, repo, id}, opts, &webhook)
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

// DeleteWebhook deletes a webhook
func (c *Client) DeleteWebhook(owner, repo string, id int64) error {
	return c.DoFromEndpoint(Webhooks.Delete, []interface{}{owner, repo, id}, nil, nil)
}

// TestWebhook tests a webhook
func (c *Client) TestWebhook(owner, repo string, id int64) error {
	return c.DoFromEndpoint(Webhooks.Test, []interface{}{owner, repo, id}, nil, nil)
}
