package response

import "time"

// License represents a license template
type License struct {
	License string `json:"license"`
	Source  string `json:"source"`
}

// GitignoreTemplate represents a gitignore template
type GitignoreTemplate struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

// MarkdownRenderRequest is the request body for rendering Markdown
type MarkdownRenderRequest struct {
	Text string `json:"text"`
}

// SearchReposOptions contains optional parameters for SearchRepos
type SearchReposOptions struct {
	Q        string
	Owner    string
	Fork     *bool
	Language string
	Sort     string // last_push_at, stars_count, forks_count, watches_count
	Order    string // asc, desc
	Page     int
	PerPage  int
}

// SearchIssuesOptions contains optional parameters for SearchIssues
type SearchIssuesOptions struct {
	Q        string
	Repo     string
	Language string
	Label    string
	State    string // open, progressing, closed, rejected
	Author   string
	Assignee string
	Sort     string // created_at, updated_at, notes_count
	Order    string // asc, desc
	Page     int
	PerPage  int
}

// SearchUsersOptions contains optional parameters for SearchUsers
type SearchUsersOptions struct {
	Q       string
	Sort    string // joined_at
	Order   string // asc, desc
	Page    int
	PerPage int
}

// Gist represents a Gitee gist
type Gist struct {
	URL         string     `json:"url"`
	ForksURL    string     `json:"forks_url"`
	CommitsURL  string     `json:"commits_url"`
	ID          string     `json:"id"`
	Description string     `json:"description"`
	Public      bool       `json:"public"`
	Owner       *UserBasic `json:"owner"`
	User        *UserBasic `json:"user"`
	Files       any        `json:"files"`
	Truncated   bool       `json:"truncated"`
	HTMLURL     string     `json:"html_url"`
	Comments    int        `json:"comments"`
	CommentsURL string     `json:"comments_url"`
	GitPullURL  string     `json:"git_pull_url"`
	GitPushURL  string     `json:"git_push_url"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Forks       any        `json:"forks"`
	History     any        `json:"history"`
}

// GistComment represents a comment on a gist
type GistComment struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateGistOptions is the request body for creating a gist
type CreateGistOptions struct {
	Files       any    `json:"files"`
	Description string `json:"description"`
	Public      bool   `json:"public"`
}

// UpdateGistOptions is the request body for updating a gist
type UpdateGistOptions struct {
	Files       any    `json:"files,omitempty"`
	Description string `json:"description,omitempty"`
}

// CreateGistCommentOptions is the request body for creating a gist comment
type CreateGistCommentOptions struct {
	Body string `json:"body"`
}

// UpdateGistCommentOptions is the request body for updating a gist comment
type UpdateGistCommentOptions struct {
	Body string `json:"body"`
}

// ListGistsOptions contains the optional parameters for ListGists
type ListGistsOptions struct {
	Since   string `json:"since,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
}
