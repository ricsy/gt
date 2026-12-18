package cmdruntime

import "github.com/ricsy/gt/pkg/api"

// RepoSummary 是面向 Agent 与管道的高密度仓库摘要 DTO（裁剪 20 个 *_url 与冗余字段）。
type RepoSummary struct {
	ID            int64  `json:"id"`
	FullName      string `json:"full_name"`
	Name          string `json:"name,omitempty"`
	Owner         string `json:"owner,omitempty"`
	Private       bool   `json:"private"`
	DefaultBranch string `json:"default_branch,omitempty"`
	Description   string `json:"description,omitempty"`
	HTMLURL       string `json:"html_url,omitempty"`
	UpdatedAt     string `json:"updated_at,omitempty"`
}

// SummarizeRepo 将上游完整 Repository 收敛为紧凑摘要。
func SummarizeRepo(r api.Repository, compact bool) RepoSummary {
	summary := RepoSummary{
		ID:            r.ID,
		FullName:      r.FullName,
		Name:          r.Name,
		Owner:         r.Owner.Login,
		Private:       r.Private,
		DefaultBranch: r.DefaultBranch,
		UpdatedAt:     r.UpdatedAt,
	}
	if !compact {
		summary.Description = r.Description
		summary.HTMLURL = r.HTMLURL
	}
	return summary
}

// SummarizeRepos 批量收敛仓库列表。
func SummarizeRepos(repos []api.Repository, compact bool) []RepoSummary {
	out := make([]RepoSummary, 0, len(repos))
	for _, r := range repos {
		out = append(out, SummarizeRepo(r, compact))
	}
	return out
}

// IssueSummary 是面向 Agent 与管道的精简 Issue 摘要 DTO。
type IssueSummary struct {
	ID        int64    `json:"id,omitempty"`
	Number    string   `json:"number"`
	State     string   `json:"state"`
	Title     string   `json:"title"`
	User      string   `json:"user,omitempty"`
	Assignee  string   `json:"assignee,omitempty"`
	Labels    []string `json:"labels,omitempty"`
	Milestone string   `json:"milestone,omitempty"`
	Comments  int      `json:"comments,omitempty"`
	HTMLURL   string   `json:"html_url,omitempty"`
	UpdatedAt string   `json:"updated_at,omitempty"`
}

// SummarizeIssue 将上游完整 Issue 收敛为紧凑摘要。
func SummarizeIssue(issue api.Issue, compact bool) IssueSummary {
	var labels []string
	if len(issue.Labels) > 0 {
		labels = make([]string, 0, len(issue.Labels))
		for _, lbl := range issue.Labels {
			if lbl.Name != "" {
				labels = append(labels, lbl.Name)
			}
		}
	}
	assignee := ""
	if issue.Assignee != nil {
		assignee = issue.Assignee.Login
	}
	milestone := ""
	if issue.Milestone != nil {
		milestone = issue.Milestone.Title
	}
	summary := IssueSummary{
		ID:        issue.ID,
		Number:    issue.Number,
		State:     issue.State,
		Title:     issue.Title,
		User:      issue.User.Login,
		Assignee:  assignee,
		Labels:    labels,
		Milestone: milestone,
		Comments:  issue.Comments,
		UpdatedAt: issue.UpdatedAt,
	}
	if !compact {
		summary.HTMLURL = issue.HTMLURL
	}
	return summary
}

// SummarizeIssues 批量收敛 Issue 列表。
func SummarizeIssues(issues []api.Issue, compact bool) []IssueSummary {
	out := make([]IssueSummary, 0, len(issues))
	for _, issue := range issues {
		out = append(out, SummarizeIssue(issue, compact))
	}
	return out
}

// PRSummary 是面向 Agent 与管道的精简 Pull Request 摘要 DTO。
type PRSummary struct {
	ID        int64  `json:"id,omitempty"`
	Number    int    `json:"number"`
	State     string `json:"state"`
	Title     string `json:"title"`
	User      string `json:"user,omitempty"`
	Head      string `json:"head,omitempty"`
	Base      string `json:"base,omitempty"`
	Draft     bool   `json:"draft,omitempty"`
	Mergeable bool   `json:"mergeable,omitempty"`
	HTMLURL   string `json:"html_url,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// SummarizePR 将上游完整 PullRequest 收敛为紧凑摘要。
func SummarizePR(pr api.PullRequest, compact bool) PRSummary {
	summary := PRSummary{
		ID:        pr.ID,
		Number:    pr.Number,
		State:     pr.State,
		Title:     pr.Title,
		User:      pr.User.Login,
		Head:      pr.Head.Ref,
		Base:      pr.Base.Ref,
		Draft:     pr.Draft,
		Mergeable: pr.Mergeable,
		UpdatedAt: pr.UpdatedAt,
	}
	if !compact {
		summary.HTMLURL = pr.HTMLURL
	}
	return summary
}

// SummarizePRs 批量收敛 Pull Request 列表。
func SummarizePRs(prs []api.PullRequest, compact bool) []PRSummary {
	out := make([]PRSummary, 0, len(prs))
	for _, pr := range prs {
		out = append(out, SummarizePR(pr, compact))
	}
	return out
}

// ReleaseSummary 是面向 Agent 与管道的精简 Release 摘要 DTO。
type ReleaseSummary struct {
	ID              int64  `json:"id,omitempty"`
	TagName         string `json:"tag_name"`
	Name            string `json:"name,omitempty"`
	Prerelease      bool   `json:"prerelease,omitempty"`
	TargetCommitish string `json:"target_commitish,omitempty"`
	AssetCount      int    `json:"asset_count,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
}

// SummarizeRelease 将上游完整 Release 收敛为紧凑摘要。
func SummarizeRelease(rel api.Release, compact bool) ReleaseSummary {
	summary := ReleaseSummary{
		ID:              rel.ID,
		TagName:         rel.TagName,
		Name:            rel.Name,
		Prerelease:      rel.Prerelease,
		TargetCommitish: rel.TargetCommitish,
		AssetCount:      len(rel.Assets),
		CreatedAt:       rel.CreatedAt,
	}
	if compact {
		summary.TargetCommitish = ""
	}
	return summary
}

// SummarizeReleases 批量收敛 Release 列表。
func SummarizeReleases(releases []api.Release, compact bool) []ReleaseSummary {
	out := make([]ReleaseSummary, 0, len(releases))
	for _, rel := range releases {
		out = append(out, SummarizeRelease(rel, compact))
	}
	return out
}

// EventSummary 是面向 Agent 与管道的精简动态事件摘要 DTO。
type EventSummary struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Actor     string `json:"actor,omitempty"`
	Repo      string `json:"repo,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

// SummarizeEvent 将上游完整 Event 收敛为紧凑摘要。
func SummarizeEvent(ev api.Event) EventSummary {
	return EventSummary{
		ID:        ev.ID,
		Type:      ev.Type,
		Actor:     ev.Actor.Login,
		Repo:      ev.Repo.FullName,
		CreatedAt: ev.CreatedAt,
	}
}

// SummarizeEvents 批量收敛动态事件列表。
func SummarizeEvents(events []api.Event) []EventSummary {
	out := make([]EventSummary, 0, len(events))
	for _, ev := range events {
		out = append(out, SummarizeEvent(ev))
	}
	return out
}
