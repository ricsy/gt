package api

import (
	"strconv"

	"github.com/ricsy/gt/pkg/api/response"
)

// ListLicenses lists available licenses
func (c *Client) ListLicenses() ([]string, error) {
	var licenses []string
	err := c.DoFromEndpoint(Miscellaneous.ListLicenses, nil, nil, &licenses)
	if err != nil {
		return nil, err
	}
	return licenses, nil
}

// GetLicense gets a license by key
func (c *Client) GetLicense(license string) (*response.License, error) {
	var l response.License
	err := c.DoFromEndpoint(Miscellaneous.GetLicense, []interface{}{license}, nil, &l)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

// GetLicenseRaw gets a license raw content
func (c *Client) GetLicenseRaw(license string) (string, error) {
	var result string
	err := c.DoFromEndpoint(Miscellaneous.GetLicenseRaw, []interface{}{license}, nil, &result)
	if err != nil {
		return "", err
	}
	return result, nil
}

// GetRepoLicense gets the license key for a repo
func (c *Client) GetRepoLicense(owner, repo string) (string, error) {
	var result map[string]string
	err := c.DoFromEndpoint(Miscellaneous.GetRepoLicense, []interface{}{owner, repo}, nil, &result)
	if err != nil {
		return "", err
	}
	return result["license"], nil
}

// ListGitignoreTemplates lists available gitignore templates
func (c *Client) ListGitignoreTemplates() ([]string, error) {
	var templates []string
	err := c.DoFromEndpoint(Miscellaneous.ListGitignoreTemplates, nil, nil, &templates)
	if err != nil {
		return nil, err
	}
	return templates, nil
}

// GetGitignoreTemplate gets a gitignore template by name
func (c *Client) GetGitignoreTemplate(name string) (*response.GitignoreTemplate, error) {
	var t response.GitignoreTemplate
	err := c.DoFromEndpoint(Miscellaneous.GetGitignoreTemplate, []interface{}{name}, nil, &t)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// GetGitignoreTemplateRaw gets a gitignore template raw content
func (c *Client) GetGitignoreTemplateRaw(name string) (string, error) {
	var result string
	err := c.DoFromEndpoint(Miscellaneous.GetGitignoreTemplateRaw, []interface{}{name}, nil, &result)
	if err != nil {
		return "", err
	}
	return result, nil
}

// RenderMarkdown renders Markdown text
func (c *Client) RenderMarkdown(text string) (string, error) {
	var result string
	err := c.DoFromEndpoint(Miscellaneous.RenderMarkdown, nil, response.MarkdownRenderRequest{Text: text}, &result)
	if err != nil {
		return "", err
	}
	return result, nil
}

// SearchReposOptions is an alias for response.SearchReposOptions
type SearchReposOptions = response.SearchReposOptions

// SearchIssuesOptions is an alias for response.SearchIssuesOptions
type SearchIssuesOptions = response.SearchIssuesOptions

// SearchUsersOptions is an alias for response.SearchUsersOptions
type SearchUsersOptions = response.SearchUsersOptions

// SearchRepos searches repositories
func (c *Client) SearchRepos(opts SearchReposOptions) ([]Repository, error) {
	query := buildSearchQuery("q", opts.Q, opts.Sort, opts.Order, opts.Page, opts.PerPage,
		"owner", opts.Owner,
		"fork", opts.Fork,
		"language", opts.Language)
	var repos []Repository
	err := c.doFromEndpointWithQuery(Search.SearchRepos, nil, query, nil, &repos)
	if err != nil {
		return nil, err
	}
	return repos, nil
}

// SearchIssues searches issues
func (c *Client) SearchIssues(opts SearchIssuesOptions) ([]Issue, error) {
	query := buildSearchQuery("q", opts.Q, opts.Sort, opts.Order, opts.Page, opts.PerPage,
		"repo", opts.Repo,
		"language", opts.Language,
		"label", opts.Label,
		"state", opts.State,
		"author", opts.Author,
		"assignee", opts.Assignee)
	var issues []Issue
	err := c.doFromEndpointWithQuery(Search.SearchIssues, nil, query, nil, &issues)
	if err != nil {
		return nil, err
	}
	return issues, nil
}

// SearchUsers searches users
func (c *Client) SearchUsers(opts SearchUsersOptions) ([]User, error) {
	query := buildSearchQuery("q", opts.Q, opts.Sort, opts.Order, opts.Page, opts.PerPage)
	var users []User
	err := c.doFromEndpointWithQuery(Search.SearchUsers, nil, query, nil, &users)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func buildSearchQuery(qKey, qVal, sort, order string, page, perPage int, kvPairs ...interface{}) string {
	params := []string{qKey, qVal}
	for i := 0; i < len(kvPairs); i += 2 {
		if i+1 < len(kvPairs) {
			switch v := kvPairs[i+1].(type) {
			case string:
				if v != "" {
					params = append(params, kvPairs[i].(string), v)
				}
			case *bool:
				if v != nil {
					params = append(params, kvPairs[i].(string), strconv.FormatBool(*v))
				}
			}
		}
	}
	if sort != "" {
		params = append(params, "sort", sort)
	}
	if order != "" {
		params = append(params, "order", order)
	}
	params = append(params, paginationParams(page, perPage)...)
	return buildOptionalQuery(params...)
}

// CreateGistOptions is an alias for response.CreateGistOptions
type CreateGistOptions = response.CreateGistOptions

// UpdateGistOptions is an alias for response.UpdateGistOptions
type UpdateGistOptions = response.UpdateGistOptions

// CreateGistCommentOptions is an alias for response.CreateGistCommentOptions
type CreateGistCommentOptions = response.CreateGistCommentOptions

// UpdateGistCommentOptions is an alias for response.UpdateGistCommentOptions
type UpdateGistCommentOptions = response.UpdateGistCommentOptions

// ListGistsOptions is an alias for response.ListGistsOptions
type ListGistsOptions = response.ListGistsOptions

// ListGists lists gists for the authenticated user
func (c *Client) ListGists(opts *ListGistsOptions) ([]response.Gist, error) {
	var gists []response.Gist
	err := c.DoFromEndpoint(Gists.List, nil, opts, &gists)
	if err != nil {
		return nil, err
	}
	return gists, nil
}

// CreateGist creates a new gist
func (c *Client) CreateGist(opts response.CreateGistOptions) (*response.Gist, error) {
	var gist response.Gist
	err := c.DoFromEndpoint(Gists.Create, nil, opts, &gist)
	if err != nil {
		return nil, err
	}
	return &gist, nil
}

// GetGist gets a single gist
func (c *Client) GetGist(id string) (*response.Gist, error) {
	var gist response.Gist
	err := c.DoFromEndpoint(Gists.Get, []interface{}{id}, nil, &gist)
	if err != nil {
		return nil, err
	}
	return &gist, nil
}

// UpdateGist updates a gist
func (c *Client) UpdateGist(id string, opts response.UpdateGistOptions) (*response.Gist, error) {
	var gist response.Gist
	err := c.DoFromEndpoint(Gists.Update, []interface{}{id}, opts, &gist)
	if err != nil {
		return nil, err
	}
	return &gist, nil
}

// DeleteGist deletes a gist
func (c *Client) DeleteGist(id string) error {
	return c.DoFromEndpoint(Gists.Delete, []interface{}{id}, nil, nil)
}

// ListStarredGists lists starred gists for the authenticated user
func (c *Client) ListStarredGists(opts *ListGistsOptions) ([]response.Gist, error) {
	var gists []response.Gist
	err := c.DoFromEndpoint(Gists.Starred, nil, opts, &gists)
	if err != nil {
		return nil, err
	}
	return gists, nil
}

// IsGistStarred checks if a gist is starred
func (c *Client) IsGistStarred(id string) (bool, error) {
	err := c.DoFromEndpoint(Gists.Star, []interface{}{id}, nil, nil)
	if err != nil {
		return false, err
	}
	return true, nil
}

// StarGist stars a gist
func (c *Client) StarGist(id string) error {
	return c.DoFromEndpoint(Gists.StarPut, []interface{}{id}, nil, nil)
}

// UnstarGist unstars a gist
func (c *Client) UnstarGist(id string) error {
	return c.DoFromEndpoint(Gists.StarDel, []interface{}{id}, nil, nil)
}

// ListGistForks lists forks of a gist
func (c *Client) ListGistForks(id string) ([]response.Gist, error) {
	var gists []response.Gist
	err := c.DoFromEndpoint(Gists.Forks, []interface{}{id}, nil, &gists)
	if err != nil {
		return nil, err
	}
	return gists, nil
}

// ForkGist forks a gist
func (c *Client) ForkGist(id string) (*response.Gist, error) {
	var gist response.Gist
	err := c.DoFromEndpoint(Gists.Fork, []interface{}{id}, nil, &gist)
	if err != nil {
		return nil, err
	}
	return &gist, nil
}

// ListGistCommits lists commits of a gist
func (c *Client) ListGistCommits(id string) (*response.Gist, error) {
	var gist response.Gist
	err := c.DoFromEndpoint(Gists.Commits, []interface{}{id}, nil, &gist)
	if err != nil {
		return nil, err
	}
	return &gist, nil
}

// ListGistComments lists comments on a gist
func (c *Client) ListGistComments(gistID string) ([]response.GistComment, error) {
	var comments []response.GistComment
	err := c.DoFromEndpoint(Gists.Comments, []interface{}{gistID}, nil, &comments)
	if err != nil {
		return nil, err
	}
	return comments, nil
}

// GetGistComment gets a single comment on a gist
func (c *Client) GetGistComment(gistID string, commentID int64) (*response.GistComment, error) {
	var comment response.GistComment
	err := c.DoFromEndpoint(Gists.Comment, []interface{}{gistID, commentID}, nil, &comment)
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// CreateGistComment creates a comment on a gist
func (c *Client) CreateGistComment(gistID string, opts response.CreateGistCommentOptions) (*response.GistComment, error) {
	var comment response.GistComment
	err := c.DoFromEndpoint(Gists.CreateComment, []interface{}{gistID}, opts, &comment)
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// UpdateGistComment updates a comment on a gist
func (c *Client) UpdateGistComment(gistID string, commentID int64, opts response.UpdateGistCommentOptions) (*response.GistComment, error) {
	var comment response.GistComment
	err := c.DoFromEndpoint(Gists.UpdateComment, []interface{}{gistID, commentID}, opts, &comment)
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// DeleteGistComment deletes a comment from a gist
func (c *Client) DeleteGistComment(gistID string, commentID int64) error {
	return c.DoFromEndpoint(Gists.DeleteComment, []interface{}{gistID, commentID}, nil, nil)
}
