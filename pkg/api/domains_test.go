package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ricsy/gt/pkg/api/response"
)

func TestBuildActivityQuery(t *testing.T) {
	got := buildOptionalQuery(paginationParams(1, 20)...)

	want := "?page=1&per_page=20"
	if got != want {
		t.Fatalf("buildActivityQuery() = %q, want %q", got, want)
	}
}

func TestBuildEnterprisePullRequestsQueryIncludesSupportedFilters(t *testing.T) {
	got := buildEnterprisePullRequestsQuery(ListEnterprisePullRequestsOptions{
		IssueNumber:     "ISSUE-1",
		Repo:            "demo",
		ProgramID:       12,
		State:           "open",
		Head:            "user:feature",
		Base:            "main",
		Sort:            "updated",
		Since:           "2026-06-11T00:00:00Z",
		Direction:       "asc",
		MilestoneNumber: 34,
		Labels:          "bug,help wanted",
		Page:            2,
		PerPage:         50,
	})

	want := "base=main&direction=asc&head=user%3Afeature&issue_number=ISSUE-1&labels=bug%2Chelp+wanted&milestone_number=34&page=2&per_page=50&program_id=12&repo=demo&since=2026-06-11T00%3A00%3A00Z&sort=updated&state=open"
	if got != want {
		t.Fatalf("buildEnterprisePullRequestsQuery() = %q, want %q", got, want)
	}
}

func TestClient_UpdateIssueUsesOwnerPathAndRepoBody(t *testing.T) {
	client := NewClient("gitee.com", "test-token")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPatch {
				t.Fatalf("expected PATCH, got %s", req.Method)
			}
			if req.URL.Path != "/api/v5/repos/gitee/issues/IDEMO" {
				t.Fatalf("unexpected path: %s", req.URL.Path)
			}

			var body UpdateIssueRequest
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode request body: %v", err)
			}
			if body.Repo != "demo-repo" {
				t.Fatalf("repo = %q, want demo-repo", body.Repo)
			}
			if body.Title == nil || *body.Title != "Updated title" || body.Body == nil || *body.Body != "" {
				t.Fatalf("unexpected update body: %+v", body)
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`{
					"number":"IDEMO",
					"title":"Updated title",
					"html_url":"https://gitee.com/gitee/demo-repo/issues/IDEMO"
				}`)),
				Header:  make(http.Header),
				Request: req,
			}, nil
		}),
	}

	issue, err := client.UpdateIssue("gitee", "demo-repo", "IDEMO", UpdateIssueRequest{
		Title: StringPtr("Updated title"),
		Body:  StringPtr(""),
	})
	if err != nil {
		t.Fatalf("UpdateIssue() error = %v", err)
	}
	if issue.Number != "IDEMO" {
		t.Fatalf("issue number = %q", issue.Number)
	}
}

func TestIssueLabelRemoveEndpointBuildsNamePath(t *testing.T) {
	got := IssueLabels.Remove.Build("owner", "repo", "ISSUE-1", "bug")
	want := "/repos/owner/repo/issues/ISSUE-1/labels/bug"
	if got != want {
		t.Fatalf("IssueLabels.Remove.Build() = %q, want %q", got, want)
	}
}

func TestBuildMilestonesQueryAddsQuestionMark(t *testing.T) {
	got := buildMilestonesQuery(ListMilestonesOptions{
		State:     "open",
		Sort:      "due_on",
		Direction: "asc",
	})

	if got != "?direction=asc&sort=due_on&state=open" {
		t.Fatalf("buildMilestonesQuery() = %q, want %q", got, "?direction=asc&sort=due_on&state=open")
	}
}

func TestClient_MergePR(t *testing.T) {
	client := NewClient("gitee.com", "test-token")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPut {
				t.Fatalf("expected PUT, got %s", req.Method)
			}
			if req.URL.Path != "/api/v5/repos/owner/repo/pulls/7/merge" {
				t.Fatalf("expected merge path, got %s", req.URL.Path)
			}

			body, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			if !strings.Contains(string(body), `"merge_method":"squash"`) {
				t.Fatalf("expected merge_method in body, got %s", string(body))
			}

			return &http.Response{
				StatusCode: http.StatusCreated,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	if err := client.MergePR("owner", "repo", 7, MergePRRequest{MergeMethod: "squash"}); err != nil {
		t.Fatalf("MergePR() returned error: %v", err)
	}
}

func TestClient_ReviewPR(t *testing.T) {
	client := NewClient("gitee.com", "test-token")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPost {
				t.Fatalf("expected POST, got %s", req.Method)
			}
			if req.URL.Path != "/api/v5/repos/owner/repo/pulls/7/review" {
				t.Fatalf("expected review path, got %s", req.URL.Path)
			}

			body, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			if !strings.Contains(string(body), `"force":true`) {
				t.Fatalf("expected force=true in body, got %s", string(body))
			}

			return &http.Response{
				StatusCode: http.StatusCreated,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	if err := client.ReviewPR("owner", "repo", 7, ReviewPRRequest{Force: true}); err != nil {
		t.Fatalf("ReviewPR() returned error: %v", err)
	}
}

func TestClient_TestPR(t *testing.T) {
	client := NewClient("gitee.com", "test-token")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPost {
				t.Fatalf("expected POST, got %s", req.Method)
			}
			if req.URL.Path != "/api/v5/repos/owner/repo/pulls/7/test" {
				t.Fatalf("expected test path, got %s", req.URL.Path)
			}

			body, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			if !strings.Contains(string(body), `"force":true`) {
				t.Fatalf("expected force=true in body, got %s", string(body))
			}

			return &http.Response{
				StatusCode: http.StatusCreated,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	if err := client.TestPR("owner", "repo", 7, TestPRRequest{Force: true}); err != nil {
		t.Fatalf("TestPR() returned error: %v", err)
	}
}

func TestClient_GetRepoCommitHistorySummaryUsesHeaderCount(t *testing.T) {
	client := NewClient("gitee.com", "test-token")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path != "/api/v5/repos/gitee/demo-repo/commits" {
				t.Fatalf("unexpected path: %s", req.URL.Path)
			}
			if req.URL.Query().Get("sha") != "main" {
				t.Fatalf("expected sha=main, got %q", req.URL.RawQuery)
			}
			if req.URL.Query().Get("per_page") != "1" {
				t.Fatalf("expected per_page=1, got %q", req.URL.RawQuery)
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`[{
					"sha":"abc",
					"commit":{"message":"feat: keep history","committer":{"date":"2026-06-14T16:00:00Z"}}
				}]`)),
				Header:  make(http.Header),
				Request: req,
			}, nil
		}),
	}

	summary, err := client.GetRepoCommitHistorySummary("gitee", "demo-repo", "main")
	if err != nil {
		t.Fatalf("GetRepoCommitHistorySummary() returned error: %v", err)
	}
	if summary.Latest == nil || summary.Latest.Commit.Message != "feat: keep history" {
		t.Fatalf("expected latest commit message, got %+v", summary.Latest)
	}
}

func TestBuildListBranchesQueryAddsQuestionMark(t *testing.T) {
	got := buildListBranchesQuery(ListBranchesOptions{
		Sort:      "updated",
		Direction: "desc",
		Page:      1,
		PerPage:   20,
	})

	want := "?direction=desc&page=1&per_page=20&sort=updated"
	if got != want {
		t.Fatalf("buildListBranchesQuery() = %q, want %q", got, want)
	}
}

func TestBuildListForksQueryAddsQuestionMark(t *testing.T) {
	got := buildListForksQuery(ListForksOptions{
		Sort:    "newest",
		Page:    2,
		PerPage: 10,
	})

	want := "?page=2&per_page=10&sort=newest"
	if got != want {
		t.Fatalf("buildListForksQuery() = %q, want %q", got, want)
	}
}

func TestLanguagesUnmarshalAllowsEmptyArray(t *testing.T) {
	payload := []byte(`{"languages":[]}`)

	var languages response.Languages
	if err := json.Unmarshal(payload, &languages); err != nil {
		t.Fatalf("json.Unmarshal(languages) returned error: %v", err)
	}

	if languages.Languages == nil {
		t.Fatal("languages.Languages is nil")
	}
	if len(languages.Languages) != 0 {
		t.Fatalf("len(languages.Languages) = %d, want 0", len(languages.Languages))
	}
}

func TestTrafficDataUnmarshalAllowsStringBucket(t *testing.T) {
	payload := []byte(`{"counts":[{"bucket":"1781136000","ip":0,"pull":1,"push":1,"download_zip":0}],"summary":{"ip":0,"pull":1,"push":1,"download_zip":0}}`)

	var traffic response.TrafficData
	if err := json.Unmarshal(payload, &traffic); err != nil {
		t.Fatalf("json.Unmarshal(traffic) returned error: %v", err)
	}

	if len(traffic.Counts) != 1 {
		t.Fatalf("len(traffic.Counts) = %d, want 1", len(traffic.Counts))
	}
	if traffic.Counts[0].Bucket != "1781136000" {
		t.Fatalf("traffic.Counts[0].Bucket = %q, want %q", traffic.Counts[0].Bucket, "1781136000")
	}
}

func TestBuildSearchQueryAddsQuestionMark(t *testing.T) {
	got := buildSearchQuery("q", "gt", "", "", 1, 1)

	if got != "?page=1&per_page=1&q=gt" {
		t.Fatalf("buildSearchQuery() = %q, want %q", got, "?page=1&per_page=1&q=gt")
	}
}

func TestClient_ResolveAndUnresolvePRComment(t *testing.T) {
	cases := []struct {
		name     string
		wantPath string
		resolved bool
		call     func(*Client) (*response.PullRequestComment, error)
	}{
		{
			name:     "resolve",
			wantPath: "/api/v5/repos/owner/repo/pulls/comments/99/resolve",
			resolved: true,
			call:     func(c *Client) (*response.PullRequestComment, error) { return c.ResolvePRComment("owner", "repo", 99) },
		},
		{
			name:     "unresolve",
			wantPath: "/api/v5/repos/owner/repo/pulls/comments/99/unresolve",
			resolved: false,
			call: func(c *Client) (*response.PullRequestComment, error) {
				return c.UnresolvePRComment("owner", "repo", 99)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := NewClient("gitee.com", "test-token")
			client.HTTPClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Method != http.MethodPut || req.URL.Path != tc.wantPath {
						t.Fatalf("got %s %s, want PUT %s", req.Method, req.URL.Path, tc.wantPath)
					}
					payload, _ := json.Marshal(map[string]any{
						"id":               99,
						"body":             "diff note",
						"comment_type":     "diff_comment",
						"diff_position_id": 42,
						"resolved":         tc.resolved,
					})
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(string(payload))),
						Header:     make(http.Header),
						Request:    req,
					}, nil
				}),
			}

			comment, err := tc.call(client)
			if err != nil {
				t.Fatalf("call error = %v", err)
			}
			if comment.Resolved == nil || *comment.Resolved != tc.resolved {
				t.Fatalf("comment.Resolved = %v, want %v", comment.Resolved, tc.resolved)
			}
			if comment.DiffPositionID == nil || *comment.DiffPositionID != 42 || comment.CommentType != "diff_comment" {
				t.Fatalf("unexpected comment metadata: %+v", comment)
			}
		})
	}
}

func TestClient_ListPRCommentsWithOptionsEncodesResolvedPointer(t *testing.T) {
	resolvedFalse := false
	resolvedTrue := true
	cases := []struct {
		name         string
		opts         ListPRCommentsOptions
		wantResolved string
		wantPresent  bool
	}{
		{name: "omitted", opts: ListPRCommentsOptions{Direction: "desc"}, wantPresent: false},
		{name: "false", opts: ListPRCommentsOptions{Resolved: &resolvedFalse, Page: 2}, wantResolved: "false", wantPresent: true},
		{name: "true", opts: ListPRCommentsOptions{Resolved: &resolvedTrue, CommentType: "diff_comment"}, wantResolved: "true", wantPresent: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := NewClient("gitee.com", "test-token")
			client.HTTPClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/owner/repo/pulls/7/comments" {
						t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
					}
					q := req.URL.Query()
					if got := q.Has("resolved"); got != tc.wantPresent {
						t.Fatalf("query Has(resolved) = %v, want %v (raw=%q)", got, tc.wantPresent, req.URL.RawQuery)
					}
					if tc.wantPresent && q.Get("resolved") != tc.wantResolved {
						t.Fatalf("query resolved = %q, want %q", q.Get("resolved"), tc.wantResolved)
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`[]`)),
						Header:     make(http.Header),
						Request:    req,
					}, nil
				}),
			}

			if _, err := client.ListPRCommentsWithOptions("owner", "repo", 7, tc.opts); err != nil {
				t.Fatalf("ListPRCommentsWithOptions() error = %v", err)
			}
		})
	}
}

func TestClient_IssueParentIDSerialization(t *testing.T) {
	var seenBodies []string
	client := NewClient("gitee.com", "test-token")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			raw, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			seenBodies = append(seenBodies, string(raw))
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"number":"I1","parent_id":123}`)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	if _, err := client.CreateIssueWithRequest("gitee", "demo", CreateIssueRequest{Title: "child", ParentID: 123}); err != nil {
		t.Fatalf("CreateIssueWithRequest() error = %v", err)
	}
	if _, err := client.UpdateIssue("gitee", "demo", "I1", UpdateIssueRequest{ParentID: 456}); err != nil {
		t.Fatalf("UpdateIssue() error = %v", err)
	}
	if len(seenBodies) != 2 || !strings.Contains(seenBodies[0], `"parent_id":123`) || !strings.Contains(seenBodies[1], `"parent_id":456`) {
		t.Fatalf("unexpected serialized bodies: %v", seenBodies)
	}
}

func TestClient_MigratedQueryEndpoints(t *testing.T) {
	unread := true
	cases := []struct {
		name      string
		wantPath  string
		wantQuery string
		respJSON  string
		call      func(*Client) error
	}{
		{
			name:      "notification-count",
			wantPath:  "/api/v5/notifications/count",
			wantQuery: "unread=true",
			respJSON:  `{"total_count":1,"notification_count":1,"message_count":0}`,
			call: func(c *Client) error {
				_, err := c.GetNotificationCount(&unread)
				return err
			},
		},
		{
			name:      "repo-events",
			wantPath:  "/api/v5/repos/gitee/demo/events",
			wantQuery: "limit=10&prev_id=42",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.ListRepoEvents("gitee", "demo", ListEventsOptions{PrevID: 42, Limit: 10})
				return err
			},
		},
		{
			name:      "namespaces",
			wantPath:  "/api/v5/user/namespaces",
			wantQuery: "mode=project&page=1&per_page=5",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.ListNamespaces(ListNamespacesOptions{Mode: "project", Page: 1, PerPage: 5})
				return err
			},
		},
		{
			name:      "namespace-get",
			wantPath:  "/api/v5/user/namespace",
			wantQuery: "path=gitee",
			respJSON:  `{"id":1,"path":"gitee"}`,
			call: func(c *Client) error {
				_, err := c.GetNamespace("gitee")
				return err
			},
		},
		{
			name:      "user-followers",
			wantPath:  "/api/v5/users/alice/followers",
			wantQuery: "page=1&per_page=20",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.ListUserFollowers("alice", ListUsersOptions{Page: 1, PerPage: 20})
				return err
			},
		},
		{
			name:      "repo-subscribers",
			wantPath:  "/api/v5/repos/gitee/demo/subscribers",
			wantQuery: "page=3&per_page=15",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.ListSubscribers("gitee", "demo", ListSubscribersOptions{Page: 3, PerPage: 15})
				return err
			},
		},
		{
			name:      "issues-percent-encoded-query",
			wantPath:  "/api/v5/repos/gitee/demo/issues",
			wantQuery: "labels=bug%2Chelp+wanted&q=100%25+pass&since=2026-06-11T00%3A00%3A00Z",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.ListIssues("gitee", "demo", ListIssuesOptions{
					Labels: "bug,help wanted",
					Q:      "100% pass",
					Since:  "2026-06-11T00:00:00Z",
				})
				return err
			},
		},
		{
			name:      "namespace-slash-encoded",
			wantPath:  "/api/v5/user/namespace",
			wantQuery: "path=gitee%2Fsub-group",
			respJSON:  `{"id":2,"path":"gitee/sub-group"}`,
			call: func(c *Client) error {
				_, err := c.GetNamespace("gitee/sub-group")
				return err
			},
		},
		{
			name:      "enterprise-prs-percent-encoded",
			wantPath:  "/api/v5/enterprise/ent/pull_requests",
			wantQuery: "head=user%3Afeature&labels=bug%2Chelp+wanted&since=2026-06-11T00%3A00%3A00Z",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.ListEnterprisePullRequests("ent", ListEnterprisePullRequestsOptions{
					Head:   "user:feature",
					Labels: "bug,help wanted",
					Since:  "2026-06-11T00:00:00Z",
				})
				return err
			},
		},
		{
			name:      "merge-prebuild-and-body-query-without-double-question-mark",
			wantPath:  "/api/v5/repos/owner/repo/pulls/7/comments",
			wantQuery: "extra=a%2Fb&comment_type=diff_comment&page=2",
			respJSON:  `[]`,
			call: func(c *Client) error {
				var comments []response.PullRequestComment
				return c.doFromEndpointWithQuery(
					PRComments.List,
					[]interface{}{"owner", "repo", 7},
					"?extra=a%2Fb",
					ListPRCommentsOptions{CommentType: "diff_comment", Page: 2},
					&comments,
				)
			},
		},
		{
			name:      "org-repos-with-per-page",
			wantPath:  "/api/v5/orgs/gitee/repos",
			wantQuery: "page=2&per_page=50&type=public",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.ListOrgRepos("gitee", ListOrgReposOptions{Type: "public", Page: 2, PerPage: 50})
				return err
			},
		},
		{
			name:      "check-run-annotations-with-pagination",
			wantPath:  "/api/v5/repos/gitee/demo/check-runs/12/annotations",
			wantQuery: "page=2&per_page=30",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.GetCheckRunAnnotations("gitee", "demo", 12, ListCheckRunAnnotationsOptions{
					Page:    2,
					PerPage: 30,
				})
				return err
			},
		},
		{
			name:      "check-runs-with-filters",
			wantPath:  "/api/v5/repos/gitee/demo/commits/main/check-runs",
			wantQuery: "check_name=ci&filter=latest&page=1&per_page=20&pull_request_id=7&status=completed",
			respJSON:  `{"total_count":0,"check_runs":[]}`,
			call: func(c *Client) error {
				_, err := c.ListCommitCheckRuns("gitee", "demo", "main", ListCheckRunsOptions{
					PullRequestID: 7,
					CheckName:     "ci",
					Status:        "completed",
					Filter:        "latest",
					Page:          1,
					PerPage:       20,
				})
				return err
			},
		},
		{
			name:      "activity-self-subscriptions-with-pagination-and-sort",
			wantPath:  "/api/v5/user/subscriptions",
			wantQuery: "direction=asc&page=2&per_page=25&sort=last_push",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.ListSubscriptions(ListSubscriptionsOptions{
					Sort:      "last_push",
					Direction: "asc",
					Page:      2,
					PerPage:   25,
				})
				return err
			},
		},
		{
			name:      "activity-subscriptions-with-sort-and-cursor",
			wantPath:  "/api/v5/users/alice/subscriptions",
			wantQuery: "direction=desc&limit=20&prev_id=99&sort=last_push",
			respJSON:  `[]`,
			call: func(c *Client) error {
				_, err := c.ListUserSubscriptions("alice", ListUserSubscriptionsOptions{
					PrevID:    99,
					Limit:     20,
					Sort:      "last_push",
					Direction: "desc",
				})
				return err
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := NewClient("gitee.com", "test-token")
			client.HTTPClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Method != http.MethodGet || req.URL.Path != tc.wantPath || req.URL.RawQuery != tc.wantQuery {
						t.Fatalf("got %s %s?%s, want GET %s?%s", req.Method, req.URL.Path, req.URL.RawQuery, tc.wantPath, tc.wantQuery)
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(tc.respJSON)),
						Header:     make(http.Header),
						Request:    req,
					}, nil
				}),
			}
			if err := tc.call(client); err != nil {
				t.Fatalf("call error = %v", err)
			}
		})
	}
}
