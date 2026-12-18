package response

// IssueState represents the state of an issue.
type IssueState string

const (
	IssueStateOpen        IssueState = "open"
	IssueStateClosed      IssueState = "closed"
	IssueStateProgressing IssueState = "progressing"
	IssueStateRejected    IssueState = "rejected"
	IssueStateAll         IssueState = "all"
)

// Issue represents a Gitee issue
type Issue struct {
	ID              int64       `json:"id"`
	Number          string      `json:"number"`
	State           string      `json:"state"`
	Title           string      `json:"title"`
	Body            string      `json:"body"`
	BodyHTML        string      `json:"body_html"`
	HTMLURL         string      `json:"html_url"`
	URL             string      `json:"url"`
	RepositoryURL   string      `json:"repository_url"`
	LabelsURL       string      `json:"labels_url"`
	CommentsURL     string      `json:"comments_url"`
	ParentURL       string      `json:"parent_url"`
	ParentID        int64       `json:"parent_id"`
	Depth           int         `json:"depth"`
	User            UserBasic   `json:"user"`
	Labels          []Label     `json:"labels"`
	Assignee        *UserBasic  `json:"assignee"`
	Assignees       []UserBasic `json:"assignees"`
	Collaborators   []UserBasic `json:"collaborators"`
	Milestone       *Milestone  `json:"milestone"`
	Repository      *Project    `json:"repository"`
	Comments        int         `json:"comments"`
	CreatedAt       string      `json:"created_at"`
	UpdatedAt       string      `json:"updated_at"`
	ClosedAt        string      `json:"closed_at"`
	Priority        int         `json:"priority,omitempty"`
	PlanStartedAt   string      `json:"plan_started_at,omitempty"`
	ScheduledTime   int64       `json:"scheduled_time,omitempty"`
	IssueTypeDetail *IssueType  `json:"issue_type_detail,omitempty"`
	FinishedAt      string      `json:"finished_at,omitempty"`
	PullRequest     *struct {
		URL     string `json:"url"`
		HTMLURL string `json:"html_url"`
	} `json:"pull_request"`
}

// IssueType represents issue type detail
type IssueType struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Color        string `json:"color"`
	RepositoryID int64  `json:"repository_id"`
}

// Milestone represents a Gitee milestone
type Milestone struct {
	URL          string `json:"url"`
	HTMLURL      string `json:"html_url"`
	Number       int    `json:"number"`
	RepositoryID int64  `json:"repository_id"`
	State        string `json:"state"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	OpenIssues   int    `json:"open_issues"`
	ClosedIssues int    `json:"closed_issues"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	DueOn        string `json:"due_on"`
}

// BasicComment represents the shared fields returned by issue and pull request comments.
type BasicComment struct {
	ID          int64     `json:"id"`
	Body        string    `json:"body"`
	BodyHTML    string    `json:"body_html"`
	CreatedAt   string    `json:"created_at"`
	UpdatedAt   string    `json:"updated_at"`
	User        UserBasic `json:"user"`
	InReplyToID int64     `json:"in_reply_to_id,omitempty"`
}

// IssueComment represents a comment on an issue (uses Note schema)
type IssueComment struct {
	BasicComment
	Source any `json:"source,omitempty"`
	Target any `json:"target,omitempty"`
}

// ListIssuesOptions contains the optional parameters for ListIssues
type ListIssuesOptions struct {
	State        string
	Labels       string
	Sort         string // created, updated
	Direction    string // asc, desc
	Milestone    string
	Assignee     string
	Creator      string
	Program      string
	Q            string
	SecurityHole *bool
	Page         int
	PerPage      int
	Since        string // ISO 8601 format
	Schedule     string
	Deadline     string
	CreatedAt    string
	FinishedAt   string
}

// ListIssueCommentsOptions contains the optional parameters for ListIssueComments
type ListIssueCommentsOptions struct {
	Since   string
	Page    int
	PerPage int
	Order   string // asc, desc
}

// CreateIssueRequest is the request body for creating an issue
type CreateIssueRequest struct {
	Title         string `json:"title"`
	Body          string `json:"body,omitempty"`
	Repo          string `json:"repo,omitempty"`
	IssueType     string `json:"issue_type,omitempty"`
	Assignee      string `json:"assignee,omitempty"`
	Collaborators string `json:"collaborators,omitempty"`
	Milestone     int    `json:"milestone,omitempty"`
	Labels        string `json:"labels,omitempty"`
	Program       string `json:"program,omitempty"`
	SecurityHole  bool   `json:"security_hole,omitempty"`
	CVEID         string `json:"cve_id,omitempty"`
	Branch        string `json:"branch,omitempty"`
	ParentID      int    `json:"parent_id,omitempty"`
}

// UpdateIssueRequest is the request body for updating an issue
type UpdateIssueRequest struct {
	Repo          string  `json:"repo,omitempty"`
	Title         *string `json:"title,omitempty"`
	Body          *string `json:"body,omitempty"`
	State         string  `json:"state,omitempty"`
	Assignee      string  `json:"assignee,omitempty"`
	Collaborators string  `json:"collaborators,omitempty"`
	Milestone     int     `json:"milestone,omitempty"`
	Labels        string  `json:"labels,omitempty"`
	Program       string  `json:"program,omitempty"`
	SecurityHole  bool    `json:"security_hole,omitempty"`
	CVEID         string  `json:"cve_id,omitempty"`
	Branch        string  `json:"branch,omitempty"`
	ParentID      int     `json:"parent_id,omitempty"`
}

// Label represents a Gitee label
type Label struct {
	ID           int64  `json:"id"`
	Color        string `json:"color"`
	Name         string `json:"name"`
	RepositoryID int64  `json:"repository_id"`
	URL          string `json:"url"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// ProjectLabel represents a Gitee project label
type ProjectLabel struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Ident string `json:"ident"`
}

// CreateLabelOptions is the request body for creating a label
type CreateLabelOptions struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// UpdateLabelOptions is the request body for updating a label
type UpdateLabelOptions struct {
	Name  string `json:"name,omitempty"`
	Color string `json:"color,omitempty"`
}

// ListMilestonesOptions contains optional parameters for ListMilestones
type ListMilestonesOptions struct {
	State     string // open, closed, all
	Sort      string // due_on
	Direction string // asc, desc
	Page      int
	PerPage   int
}

// CreateMilestoneOptions is the request body for creating a milestone
type CreateMilestoneOptions struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	State       string `json:"state,omitempty"`
	DueOn       string `json:"due_on"`
}

// UpdateMilestoneOptions is the request body for updating a milestone
type UpdateMilestoneOptions struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	State       string `json:"state,omitempty"`
	DueOn       string `json:"due_on,omitempty"`
}
