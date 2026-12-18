package api

import (
	"encoding/json"
	"fmt"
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

type apiContractCase struct {
	name          string
	method        string
	path          string
	query         string
	bodySub       []string
	status        int
	resp          string
	call          func(*Client) error
	wantErrSubstr string
}

func assertAPI(err error, ok bool, label string) error {
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("unexpected response for %s", label)
	}
	return nil
}

func runAPIContractCases(t *testing.T, tag string, cases []apiContractCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name+" ["+tag+"]", func(t *testing.T) {
			called := false
			client := NewClient("gitee.com", "test-token")
			client.HTTPClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					called = true
					if req.Method != tc.method || req.URL.Path != "/api/v5"+tc.path || req.URL.RawQuery != tc.query {
						t.Fatalf("got %s %s?%s, want %s /api/v5%s?%s", req.Method, req.URL.Path, req.URL.RawQuery, tc.method, tc.path, tc.query)
					}
					if len(tc.bodySub) > 0 {
						raw, err := io.ReadAll(req.Body)
						if err != nil {
							t.Fatalf("read body: %v", err)
						}
						for _, sub := range tc.bodySub {
							if !strings.Contains(string(raw), sub) {
								t.Fatalf("body %s missing %q", string(raw), sub)
							}
						}
					}
					status := tc.status
					if status == 0 {
						status = http.StatusOK
					}
					body := tc.resp
					if body == "" && status != http.StatusNoContent {
						body = `{}`
					}
					return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header), Request: req}, nil
				}),
			}
			err := tc.call(client)
			if !called {
				t.Fatalf("expected HTTP RoundTrip to be invoked for %s /api/v5%s", tc.method, tc.path)
			}
			if tc.wantErrSubstr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErrSubstr) {
					t.Fatalf("error = %v, want substring %q", err, tc.wantErrSubstr)
				}
				return
			}
			if err != nil {
				t.Fatalf("call error = %v", err)
			}
		})
	}
}

func TestClient_MilestonesAndLabelsContract(t *testing.T) {
	runAPIContractCases(t, "tc-004-4", []apiContractCase{
		{name: "list_milestones", method: http.MethodGet, path: "/repos/gitee/demo/milestones", query: "page=1&per_page=10&state=open", resp: `[{"number":1,"title":"v1.0"}]`,
			call: func(c *Client) error {
				v, err := c.ListMilestones("gitee", "demo", ListMilestonesOptions{State: "open", Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1 && v[0].Title == "v1.0", "milestones")
			}},
		{name: "get_milestone", method: http.MethodGet, path: "/repos/gitee/demo/milestones/2", resp: `{"number":2,"title":"v2.0"}`,
			call: func(c *Client) error {
				v, err := c.GetMilestone("gitee", "demo", 2)
				return assertAPI(err, v != nil && v.Number == 2, "milestone")
			}},
		{name: "create_milestone", method: http.MethodPost, path: "/repos/gitee/demo/milestones", bodySub: []string{`"title":"v3.0"`, `"due_on":"2026-12-31"`}, resp: `{"number":3}`,
			call: func(c *Client) error {
				v, err := c.CreateMilestone("gitee", "demo", CreateMilestoneOptions{Title: "v3.0", DueOn: "2026-12-31"})
				return assertAPI(err, v != nil && v.Number == 3, "milestone")
			}},
		{name: "update_milestone", method: http.MethodPatch, path: "/repos/gitee/demo/milestones/3", bodySub: []string{`"state":"closed"`}, resp: `{"number":3,"state":"closed"}`,
			call: func(c *Client) error {
				v, err := c.UpdateMilestone("gitee", "demo", 3, UpdateMilestoneOptions{State: "closed"})
				return assertAPI(err, v != nil && v.State == "closed", "milestone")
			}},
		{name: "delete_milestone", method: http.MethodDelete, path: "/repos/gitee/demo/milestones/3", status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteMilestone("gitee", "demo", 3) }},
		{name: "list_labels", method: http.MethodGet, path: "/repos/gitee/demo/labels", resp: `[{"name":"bug"}]`,
			call: func(c *Client) error {
				v, err := c.ListLabels("gitee", "demo")
				return assertAPI(err, len(v) == 1 && v[0].Name == "bug", "labels")
			}},
		{name: "get_label", method: http.MethodGet, path: "/repos/gitee/demo/labels/bug", resp: `{"name":"bug"}`,
			call: func(c *Client) error {
				v, err := c.GetLabel("gitee", "demo", "bug")
				return assertAPI(err, v != nil && v.Name == "bug", "label")
			}},
		{name: "create_label", method: http.MethodPost, path: "/repos/gitee/demo/labels", bodySub: []string{`"name":"feat"`, `"color":"a2eeef"`}, resp: `{"name":"feat"}`,
			call: func(c *Client) error {
				v, err := c.CreateLabel("gitee", "demo", CreateLabelOptions{Name: "feat", Color: "a2eeef"})
				return assertAPI(err, v != nil && v.Name == "feat", "label")
			}},
		{name: "update_label", method: http.MethodPatch, path: "/repos/gitee/demo/labels/bug", bodySub: []string{`"color":"000000"`}, resp: `{"name":"bug","color":"000000"}`,
			call: func(c *Client) error {
				v, err := c.UpdateLabel("gitee", "demo", "bug", UpdateLabelOptions{Color: "000000"})
				return assertAPI(err, v != nil && v.Color == "000000", "label")
			}},
		{name: "delete_label", method: http.MethodDelete, path: "/repos/gitee/demo/labels/bug", status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteLabel("gitee", "demo", "bug") }},
		{name: "list_issue_labels", method: http.MethodGet, path: "/repos/gitee/demo/issues/I1/labels", resp: `[{"name":"bug"}]`,
			call: func(c *Client) error {
				v, err := c.ListIssueLabels("gitee", "demo", "I1")
				return assertAPI(err, len(v) == 1, "issue labels")
			}},
		{name: "add_issue_labels", method: http.MethodPost, path: "/repos/gitee/demo/issues/I1/labels", bodySub: []string{`"bug"`}, resp: `[{"name":"bug"}]`,
			call: func(c *Client) error {
				v, err := c.AddIssueLabels("gitee", "demo", "I1", []string{"bug"})
				return assertAPI(err, len(v) == 1, "issue labels")
			}},
		{name: "replace_issue_labels", method: http.MethodPut, path: "/repos/gitee/demo/issues/I1/labels", bodySub: []string{`"docs"`}, resp: `[{"name":"docs"}]`,
			call: func(c *Client) error {
				v, err := c.ReplaceIssueLabels("gitee", "demo", "I1", []string{"docs"})
				return assertAPI(err, len(v) == 1, "issue labels")
			}},
		{name: "delete_all_issue_labels", method: http.MethodDelete, path: "/repos/gitee/demo/issues/I1/labels", status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteAllIssueLabels("gitee", "demo", "I1") }},
		{name: "delete_issue_label", method: http.MethodDelete, path: "/repos/gitee/demo/issues/I1/labels/bug", status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteIssueLabel("gitee", "demo", "I1", "bug") }},
		{name: "list_project_labels", method: http.MethodGet, path: "/repos/gitee/demo/project_labels", resp: `[{"id":1,"name":"backend"}]`,
			call: func(c *Client) error {
				v, err := c.ListProjectLabels("gitee", "demo")
				return assertAPI(err, len(v) == 1 && v[0].Name == "backend", "project labels")
			}},
		{name: "add_project_labels", method: http.MethodPost, path: "/repos/gitee/demo/project_labels", bodySub: []string{`"backend"`}, resp: `[{"id":1}]`,
			call: func(c *Client) error {
				v, err := c.AddProjectLabels("gitee", "demo", []string{"backend"})
				return assertAPI(err, len(v) == 1, "project labels")
			}},
		{name: "replace_project_labels", method: http.MethodPut, path: "/repos/gitee/demo/project_labels", bodySub: []string{`"ui"`}, resp: `[{"id":2}]`,
			call: func(c *Client) error {
				v, err := c.ReplaceProjectLabels("gitee", "demo", []string{"ui"})
				return assertAPI(err, len(v) == 1, "project labels")
			}},
		{name: "delete_project_labels", method: http.MethodDelete, path: "/repos/gitee/demo/project_labels", bodySub: []string{`"ui"`}, status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteProjectLabels("gitee", "demo", []string{"ui"}) }},
		{name: "list_enterprise_labels", method: http.MethodGet, path: "/enterprises/gitee/labels", resp: `[{"name":"p0"}]`,
			call: func(c *Client) error {
				v, err := c.ListEnterpriseLabels("gitee")
				return assertAPI(err, len(v) == 1, "enterprise labels")
			}},
		{name: "get_enterprise_label", method: http.MethodGet, path: "/enterprises/gitee/labels/p0", resp: `{"name":"p0"}`,
			call: func(c *Client) error {
				v, err := c.GetEnterpriseLabel("gitee", "p0")
				return assertAPI(err, v != nil && v.Name == "p0", "enterprise label")
			}},
	})
}

func TestClient_IssuesAndPRsContract(t *testing.T) {
	secHole := true
	runAPIContractCases(t, "tc-004-4", []apiContractCase{
		{name: "list_issues_all_filters", method: http.MethodGet, path: "/repos/gitee/demo/issues",
			query: "created_at=2026-01-01&deadline=2026-12-31&finished_at=2026-06-01&schedule=2026-05-01&security_hole=true&since=2026-01-01T00%3A00%3A00Z&state=open", resp: `[{"number":"I1"}]`,
			call: func(c *Client) error {
				v, err := c.ListIssues("gitee", "demo", ListIssuesOptions{State: "open", SecurityHole: &secHole, Since: "2026-01-01T00:00:00Z", Schedule: "2026-05-01", Deadline: "2026-12-31", CreatedAt: "2026-01-01", FinishedAt: "2026-06-01"})
				return assertAPI(err, len(v) == 1, "issues")
			}},
		{name: "get_issue", method: http.MethodGet, path: "/repos/gitee/demo/issues/I1", resp: `{"number":"I1"}`,
			call: func(c *Client) error {
				v, err := c.GetIssue("gitee", "demo", "I1")
				return assertAPI(err, v != nil && v.Number == "I1", "issue")
			}},
		{name: "create_issue", method: http.MethodPost, path: "/repos/gitee/issues", bodySub: []string{`"title":"bug"`, `"body":"detail"`, `"repo":"demo"`}, resp: `{"number":"I2"}`,
			call: func(c *Client) error {
				v, err := c.CreateIssue("gitee", "demo", "bug", "detail")
				return assertAPI(err, v != nil && v.Number == "I2", "issue")
			}},
		{name: "update_issue_state", method: http.MethodPatch, path: "/repos/gitee/issues/I2", bodySub: []string{`"state":"closed"`, `"repo":"demo"`}, resp: `{"number":"I2","state":"closed"}`,
			call: func(c *Client) error {
				v, err := c.UpdateIssueState("gitee", "demo", "I2", IssueStateClosed)
				return assertAPI(err, v != nil && v.State == "closed", "issue")
			}},
		{name: "list_issue_comments", method: http.MethodGet, path: "/repos/gitee/demo/issues/I1/comments", resp: `[{"id":10,"body":"ok"}]`,
			call: func(c *Client) error {
				v, err := c.ListIssueComments("gitee", "demo", "I1")
				return assertAPI(err, len(v) == 1 && v[0].ID == 10, "comments")
			}},
		{name: "create_issue_comment", method: http.MethodPost, path: "/repos/gitee/demo/issues/I1/comments", bodySub: []string{`"body":"hi"`}, resp: `{"id":11,"body":"hi"}`,
			call: func(c *Client) error {
				v, err := c.CreateIssueComment("gitee", "demo", "I1", "hi")
				return assertAPI(err, v != nil && v.Body == "hi", "comment")
			}},
		{name: "list_prs", method: http.MethodGet, path: "/repos/gitee/demo/pulls", query: "milestone_number=5&page=1&per_page=10&since=2026-01-01T00%3A00%3A00Z&state=open", resp: `[{"number":7}]`,
			call: func(c *Client) error {
				v, err := c.ListPRs("gitee", "demo", ListPRsOptions{State: string(PRStateOpen), Since: "2026-01-01T00:00:00Z", MilestoneNumber: 5, Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1 && v[0].Number == 7, "prs")
			}},
		{name: "get_pr", method: http.MethodGet, path: "/repos/gitee/demo/pulls/7", resp: `{"number":7}`,
			call: func(c *Client) error {
				v, err := c.GetPR("gitee", "demo", 7)
				return assertAPI(err, v != nil && v.Number == 7, "pr")
			}},
		{name: "create_pr", method: http.MethodPost, path: "/repos/gitee/demo/pulls", bodySub: []string{`"title":"feat"`, `"head":"dev"`, `"base":"master"`}, resp: `{"number":8}`,
			call: func(c *Client) error {
				v, err := c.CreatePR("gitee", "demo", "feat", "desc", "dev", "master")
				return assertAPI(err, v != nil && v.Number == 8, "pr")
			}},
		{name: "update_pr", method: http.MethodPatch, path: "/repos/gitee/demo/pulls/8", bodySub: []string{`"title":"feat2"`}, resp: `{"number":8,"title":"feat2"}`,
			call: func(c *Client) error {
				v, err := c.UpdatePR("gitee", "demo", 8, UpdatePRRequest{Title: "feat2"})
				return assertAPI(err, v != nil && v.Title == "feat2", "pr")
			}},
		{name: "update_pr_state", method: http.MethodPatch, path: "/repos/gitee/demo/pulls/8", bodySub: []string{`"state":"closed"`}, resp: `{"number":8,"state":"closed"}`,
			call: func(c *Client) error {
				v, err := c.UpdatePRState("gitee", "demo", 8, PRStateClosed)
				return assertAPI(err, v != nil && v.State == "closed", "pr")
			}},
		{name: "create_pr_comment", method: http.MethodPost, path: "/repos/gitee/demo/pulls/8/comments", bodySub: []string{`"body":"lgtm"`}, status: http.StatusCreated,
			call: func(c *Client) error { return c.CreatePRComment("gitee", "demo", 8, "lgtm") }},
		{name: "list_pr_comments", method: http.MethodGet, path: "/repos/gitee/demo/pulls/8/comments", resp: `[{"id":1}]`,
			call: func(c *Client) error {
				v, err := c.ListPRComments("gitee", "demo", 8)
				return assertAPI(err, len(v) == 1, "pr comments")
			}},
		{name: "get_pr_comment", method: http.MethodGet, path: "/repos/gitee/demo/pulls/comments/9", resp: `{"id":9}`,
			call: func(c *Client) error {
				v, err := c.GetPRComment("gitee", "demo", 8, 9)
				return assertAPI(err, v != nil && v.ID == 9, "pr comment")
			}},
		{name: "list_pr_commits", method: http.MethodGet, path: "/repos/gitee/demo/pulls/8/commits", resp: `[{"sha":"abc"}]`,
			call: func(c *Client) error {
				v, err := c.ListPRCommits("gitee", "demo", 8)
				return assertAPI(err, len(v) == 1 && v[0].Sha == "abc", "pr commits")
			}},
		{name: "list_pr_files", method: http.MethodGet, path: "/repos/gitee/demo/pulls/8/files", resp: `[{"filename":"go.mod"}]`,
			call: func(c *Client) error {
				v, err := c.ListPRFiles("gitee", "demo", 8)
				return assertAPI(err, len(v) == 1 && v[0].Filename == "go.mod", "pr files")
			}},
	})
}

func TestClient_ReposBranchesReleasesAndWebhooksContract(t *testing.T) {
	runAPIContractCases(t, "tc-004-4", []apiContractCase{
		{name: "list_repos", method: http.MethodGet, path: "/user/repos", resp: `[{"name":"demo"}]`,
			call: func(c *Client) error { v, err := c.ListRepos(); return assertAPI(err, len(v) == 1, "repos") }},
		{name: "get_repo", method: http.MethodGet, path: "/repos/gitee/demo", resp: `{"full_name":"gitee/demo"}`,
			call: func(c *Client) error {
				v, err := c.GetRepo("gitee", "demo")
				return assertAPI(err, v != nil && v.FullName == "gitee/demo", "repo")
			}},
		{name: "create_repo", method: http.MethodPost, path: "/user/repos", bodySub: []string{`"name":"demo"`}, resp: `{"name":"demo"}`,
			call: func(c *Client) error {
				v, err := c.CreateRepo(CreateRepoOptions{Name: "demo"})
				return assertAPI(err, v != nil && v.Name == "demo", "repo")
			}},
		{name: "list_user_repos", method: http.MethodGet, path: "/users/alice/repos", resp: `[{"name":"demo"}]`,
			call: func(c *Client) error {
				v, err := c.ListUserRepos("alice")
				return assertAPI(err, len(v) == 1, "user repos")
			}},
		{name: "update_repo", method: http.MethodPatch, path: "/repos/gitee/demo", bodySub: []string{`"description":"updated"`}, resp: `{"description":"updated"}`,
			call: func(c *Client) error {
				v, err := c.UpdateRepo("gitee", "demo", UpdateRepoOptions{Description: "updated"})
				return assertAPI(err, v != nil && v.Description == "updated", "repo")
			}},
		{name: "delete_repo", method: http.MethodDelete, path: "/repos/gitee/demo", status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteRepo("gitee", "demo") }},
		{name: "list_branches", method: http.MethodGet, path: "/repos/gitee/demo/branches", query: "page=1&per_page=10&sort=name", resp: `[{"name":"master"}]`,
			call: func(c *Client) error {
				v, err := c.ListBranches("gitee", "demo", ListBranchesOptions{Sort: "name", Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1 && v[0].Name == "master", "branches")
			}},
		{name: "create_branch", method: http.MethodPost, path: "/repos/gitee/demo/branches", bodySub: []string{`"refs":"master"`, `"branch_name":"feat"`}, resp: `{"name":"feat"}`,
			call: func(c *Client) error {
				v, err := c.CreateBranch("gitee", "demo", CreateBranchOptions{Refs: "master", BranchName: "feat"})
				return assertAPI(err, v != nil && v.Name == "feat", "branch")
			}},
		{name: "get_branch", method: http.MethodGet, path: "/repos/gitee/demo/branches/master", resp: `{"name":"master","protected":true}`,
			call: func(c *Client) error {
				v, err := c.GetBranch("gitee", "demo", "master")
				return assertAPI(err, v != nil && v.Protected, "branch")
			}},
		{name: "protect_branch", method: http.MethodPut, path: "/repos/gitee/demo/branches/master/protection", resp: `{"name":"master","protected":true}`,
			call: func(c *Client) error {
				v, err := c.ProtectBranch("gitee", "demo", "master")
				return assertAPI(err, v != nil && v.Protected, "branch")
			}},
		{name: "unprotect_branch", method: http.MethodDelete, path: "/repos/gitee/demo/branches/master/protection", status: http.StatusNoContent,
			call: func(c *Client) error { return c.UnprotectBranch("gitee", "demo", "master") }},
		{name: "list_collaborators", method: http.MethodGet, path: "/repos/gitee/demo/collaborators", resp: `[{"login":"alice"}]`,
			call: func(c *Client) error {
				v, err := c.ListCollaborators("gitee", "demo")
				return assertAPI(err, len(v) == 1 && v[0].Login == "alice", "collabs")
			}},
		{name: "get_collaborator", method: http.MethodGet, path: "/repos/gitee/demo/collaborators/alice", resp: `{"login":"alice"}`,
			call: func(c *Client) error {
				v, err := c.GetCollaborator("gitee", "demo", "alice")
				return assertAPI(err, v != nil && v.Login == "alice", "collab")
			}},
		{name: "get_collaborator_permission", method: http.MethodGet, path: "/repos/gitee/demo/collaborators/alice/permission", resp: `{"permission":"admin"}`,
			call: func(c *Client) error {
				v, err := c.GetCollaboratorPermission("gitee", "demo", "alice")
				return assertAPI(err, v != nil && v.Permission == "admin", "perm")
			}},
		{name: "add_collaborator", method: http.MethodPut, path: "/repos/gitee/demo/collaborators/alice", bodySub: []string{`"permission":"push"`}, status: http.StatusNoContent,
			call: func(c *Client) error { return c.AddCollaborator("gitee", "demo", "alice", "push") }},
		{name: "remove_collaborator", method: http.MethodDelete, path: "/repos/gitee/demo/collaborators/alice", status: http.StatusNoContent,
			call: func(c *Client) error { return c.RemoveCollaborator("gitee", "demo", "alice") }},
		{name: "list_forks", method: http.MethodGet, path: "/repos/gitee/demo/forks", query: "page=1&per_page=10&sort=newest", resp: `[{"id":9}]`,
			call: func(c *Client) error {
				v, err := c.ListForks("gitee", "demo", ListForksOptions{Sort: "newest", Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "forks")
			}},
		{name: "fork_repository", method: http.MethodPost, path: "/repos/gitee/demo/forks", resp: `{"id":10}`,
			call: func(c *Client) error {
				v, err := c.ForkRepository("gitee", "demo")
				return assertAPI(err, v != nil && v.ID == 10, "fork")
			}},
		{name: "get_blob", method: http.MethodGet, path: "/repos/gitee/demo/git/blobs/abc123", resp: `{"sha":"abc123"}`,
			call: func(c *Client) error {
				v, err := c.GetBlob("gitee", "demo", "abc123")
				return assertAPI(err, v != nil && v.SHA == "abc123", "blob")
			}},
		{name: "get_tree_recursive", method: http.MethodGet, path: "/repos/gitee/demo/git/trees/main", query: "recursive=1", resp: `{"sha":"tree1"}`,
			call: func(c *Client) error {
				v, err := c.GetTree("gitee", "demo", "main", GetTreeOptions{Recursive: 1})
				return assertAPI(err, v != nil && v.SHA == "tree1", "tree")
			}},
		{name: "get_gitee_metrics", method: http.MethodGet, path: "/repos/gitee/demo/git/gitee_metrics", resp: `{"data":"ok","total_score":95}`,
			call: func(c *Client) error {
				v, err := c.GetGiteeMetrics("gitee", "demo")
				return assertAPI(err, v != nil && v.TotalScore == 95, "metrics")
			}},
		{name: "list_releases", method: http.MethodGet, path: "/repos/gitee/demo/releases", resp: `[{"id":1,"tag_name":"v1.0.0"}]`,
			call: func(c *Client) error {
				v, err := c.ListReleases("gitee", "demo")
				return assertAPI(err, len(v) == 1 && v[0].TagName == "v1.0.0", "releases")
			}},
		{name: "get_release_by_id", method: http.MethodGet, path: "/repos/gitee/demo/releases/1", resp: `{"id":1}`,
			call: func(c *Client) error {
				v, err := c.GetReleaseByID("gitee", "demo", 1)
				return assertAPI(err, v != nil && v.ID == 1, "release")
			}},
		{name: "create_release", method: http.MethodPost, path: "/repos/gitee/demo/releases", bodySub: []string{`"tag_name":"v1.0.0"`}, resp: `{"id":1,"tag_name":"v1.0.0"}`,
			call: func(c *Client) error {
				v, err := c.CreateRelease("gitee", "demo", CreateReleaseOptions{TagName: "v1.0.0", Name: "v1.0.0", Body: "notes"})
				return assertAPI(err, v != nil && v.TagName == "v1.0.0", "release")
			}},
		{name: "update_release", method: http.MethodPatch, path: "/repos/gitee/demo/releases/1", bodySub: []string{`"name":"v1.0.1"`}, resp: `{"id":1,"name":"v1.0.1"}`,
			call: func(c *Client) error {
				v, err := c.UpdateRelease("gitee", "demo", 1, UpdateReleaseOptions{TagName: "v1.0.0", Name: "v1.0.1", Body: "fix"})
				return assertAPI(err, v != nil && v.Name == "v1.0.1", "release")
			}},
		{name: "get_latest_release", method: http.MethodGet, path: "/repos/gitee/demo/releases/latest", resp: `{"id":2}`,
			call: func(c *Client) error {
				v, err := c.GetLatestRelease("gitee", "demo")
				return assertAPI(err, v != nil && v.ID == 2, "release")
			}},
		{name: "get_traffic_data", method: http.MethodPost, path: "/repos/gitee/demo/traffic-data", bodySub: []string{`"start_day":"2026-06-01"`}, resp: `{"counts":[]}`,
			call: func(c *Client) error {
				v, err := c.GetTrafficData("gitee", "demo", GetTrafficDataOptions{StartDay: "2026-06-01"})
				return assertAPI(err, v != nil, "traffic")
			}},
		{name: "get_repo_languages", method: http.MethodGet, path: "/repos/gitee/demo/languages", resp: `{"languages":{"Go":100}}`,
			call: func(c *Client) error {
				v, err := c.GetRepoLanguages("gitee", "demo")
				return assertAPI(err, v != nil && v.Languages["Go"] == 100, "languages")
			}},
		{name: "get_repo_contributors", method: http.MethodGet, path: "/repos/gitee/demo/contributors", resp: `[{"name":"alice","contributions":5}]`,
			call: func(c *Client) error {
				v, err := c.GetRepoContributors("gitee", "demo")
				return assertAPI(err, len(v) == 1 && v[0].Contributions == 5, "contributors")
			}},
		{name: "list_webhooks", method: http.MethodGet, path: "/repos/gitee/demo/hooks", query: "page=1&per_page=10", resp: `[{"id":3}]`,
			call: func(c *Client) error {
				v, err := c.ListWebhooks("gitee", "demo", ListWebhooksOptions{Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1 && v[0].ID == 3, "webhooks")
			}},
		{name: "get_webhook", method: http.MethodGet, path: "/repos/gitee/demo/hooks/3", resp: `{"id":3}`,
			call: func(c *Client) error {
				v, err := c.GetWebhook("gitee", "demo", 3)
				return assertAPI(err, v != nil && v.ID == 3, "webhook")
			}},
		{name: "create_webhook", method: http.MethodPost, path: "/repos/gitee/demo/hooks", bodySub: []string{`"url":"https://example.com/hook"`}, resp: `{"id":4}`,
			call: func(c *Client) error {
				v, err := c.CreateWebhook("gitee", "demo", CreateWebhookOptions{URL: "https://example.com/hook"})
				return assertAPI(err, v != nil && v.ID == 4, "webhook")
			}},
		{name: "update_webhook", method: http.MethodPatch, path: "/repos/gitee/demo/hooks/4", bodySub: []string{`"title":"ci"`}, resp: `{"id":4,"title":"ci"}`,
			call: func(c *Client) error {
				v, err := c.UpdateWebhook("gitee", "demo", 4, UpdateWebhookOptions{URL: "https://example.com/hook", Title: "ci"})
				return assertAPI(err, v != nil && v.Title == "ci", "webhook")
			}},
		{name: "delete_webhook", method: http.MethodDelete, path: "/repos/gitee/demo/hooks/4", status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteWebhook("gitee", "demo", 4) }},
		{name: "test_webhook", method: http.MethodPost, path: "/repos/gitee/demo/hooks/4/tests", status: http.StatusNoContent,
			call: func(c *Client) error { return c.TestWebhook("gitee", "demo", 4) }},
	})
}

func TestClient_SearchMiscAndGistsContract(t *testing.T) {
	runAPIContractCases(t, "tc-004-4", []apiContractCase{
		{name: "search_repos", method: http.MethodGet, path: "/search/repositories", query: "fork=true&language=Go&order=desc&owner=gitee&page=1&per_page=10&q=gt&sort=stars_count", resp: `[{"name":"gt"}]`,
			call: func(c *Client) error {
				v, err := c.SearchRepos(SearchReposOptions{Q: "gt", Owner: "gitee", Fork: BoolPtr(true), Language: "Go", Sort: "stars_count", Order: "desc", Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "repos")
			}},
		{name: "search_issues", method: http.MethodGet, path: "/search/issues", query: "page=1&per_page=5&q=bug&state=open", resp: `[{"number":"I1"}]`,
			call: func(c *Client) error {
				v, err := c.SearchIssues(SearchIssuesOptions{Q: "bug", State: "open", Page: 1, PerPage: 5})
				return assertAPI(err, len(v) == 1, "issues")
			}},
		{name: "search_users", method: http.MethodGet, path: "/search/users", query: "order=asc&page=1&per_page=10&q=alice&sort=joined_at", resp: `[{"login":"alice"}]`,
			call: func(c *Client) error {
				v, err := c.SearchUsers(SearchUsersOptions{Q: "alice", Sort: "joined_at", Order: "asc", Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1 && v[0].Login == "alice", "users")
			}},
		{name: "list_licenses", method: http.MethodGet, path: "/licenses", resp: `["MIT","Apache-2.0"]`,
			call: func(c *Client) error { v, err := c.ListLicenses(); return assertAPI(err, len(v) == 2, "licenses") }},
		{name: "get_license", method: http.MethodGet, path: "/licenses/MIT", resp: `{"license":"MIT"}`,
			call: func(c *Client) error {
				v, err := c.GetLicense("MIT")
				return assertAPI(err, v != nil && v.License == "MIT", "license")
			}},
		{name: "get_license_raw", method: http.MethodGet, path: "/licenses/MIT/raw", resp: `"MIT text"`,
			call: func(c *Client) error {
				v, err := c.GetLicenseRaw("MIT")
				return assertAPI(err, v == "MIT text", "license raw")
			}},
		{name: "get_repo_license", method: http.MethodGet, path: "/repos/gitee/demo/license", resp: `{"license":"MIT"}`,
			call: func(c *Client) error {
				v, err := c.GetRepoLicense("gitee", "demo")
				return assertAPI(err, v == "MIT", "repo license")
			}},
		{name: "list_gitignore_templates", method: http.MethodGet, path: "/gitignore/templates", resp: `["Go"]`,
			call: func(c *Client) error {
				v, err := c.ListGitignoreTemplates()
				return assertAPI(err, len(v) == 1, "templates")
			}},
		{name: "get_gitignore_template", method: http.MethodGet, path: "/gitignore/templates/Go", resp: `{"name":"Go"}`,
			call: func(c *Client) error {
				v, err := c.GetGitignoreTemplate("Go")
				return assertAPI(err, v != nil && v.Name == "Go", "template")
			}},
		{name: "get_gitignore_template_raw", method: http.MethodGet, path: "/gitignore/templates/Go/raw", resp: `"*.exe"`,
			call: func(c *Client) error {
				v, err := c.GetGitignoreTemplateRaw("Go")
				return assertAPI(err, v == "*.exe", "template raw")
			}},
		{name: "render_markdown", method: http.MethodPost, path: "/markdown", bodySub: []string{`"text":"# hi"`}, resp: `"<h1>hi</h1>"`,
			call: func(c *Client) error {
				v, err := c.RenderMarkdown("# hi")
				return assertAPI(err, v == "<h1>hi</h1>", "markdown")
			}},
		{name: "list_gists", method: http.MethodGet, path: "/gists", query: "page=1&per_page=10", resp: `[{"id":"g1"}]`,
			call: func(c *Client) error {
				v, err := c.ListGists(&ListGistsOptions{Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1 && v[0].ID == "g1", "gists")
			}},
		{name: "create_gist", method: http.MethodPost, path: "/gists", bodySub: []string{`"description":"demo"`}, resp: `{"id":"g1"}`,
			call: func(c *Client) error {
				v, err := c.CreateGist(CreateGistOptions{Description: "demo", Public: true, Files: map[string]any{}})
				return assertAPI(err, v != nil && v.ID == "g1", "gist")
			}},
		{name: "get_gist", method: http.MethodGet, path: "/gists/g1", resp: `{"id":"g1"}`,
			call: func(c *Client) error {
				v, err := c.GetGist("g1")
				return assertAPI(err, v != nil && v.ID == "g1", "gist")
			}},
		{name: "update_gist", method: http.MethodPatch, path: "/gists/g1", bodySub: []string{`"description":"new"`}, resp: `{"id":"g1","description":"new"}`,
			call: func(c *Client) error {
				v, err := c.UpdateGist("g1", UpdateGistOptions{Description: "new"})
				return assertAPI(err, v != nil && v.Description == "new", "gist")
			}},
		{name: "delete_gist", method: http.MethodDelete, path: "/gists/g1", status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteGist("g1") }},
		{name: "list_starred_gists", method: http.MethodGet, path: "/gists/starred", resp: `[{"id":"g2"}]`,
			call: func(c *Client) error { v, err := c.ListStarredGists(nil); return assertAPI(err, len(v) == 1, "gists") }},
		{name: "is_gist_starred", method: http.MethodGet, path: "/gists/g1/star", status: http.StatusNoContent,
			call: func(c *Client) error { ok, err := c.IsGistStarred("g1"); return assertAPI(err, ok, "starred") }},
		{name: "star_gist", method: http.MethodPut, path: "/gists/g1/star", status: http.StatusNoContent,
			call: func(c *Client) error { return c.StarGist("g1") }},
		{name: "unstar_gist", method: http.MethodDelete, path: "/gists/g1/star", status: http.StatusNoContent,
			call: func(c *Client) error { return c.UnstarGist("g1") }},
		{name: "list_gist_forks", method: http.MethodGet, path: "/gists/g1/forks", resp: `[{"id":"g3"}]`,
			call: func(c *Client) error { v, err := c.ListGistForks("g1"); return assertAPI(err, len(v) == 1, "forks") }},
		{name: "fork_gist", method: http.MethodPost, path: "/gists/g1/forks", resp: `{"id":"g4"}`,
			call: func(c *Client) error {
				v, err := c.ForkGist("g1")
				return assertAPI(err, v != nil && v.ID == "g4", "fork")
			}},
		{name: "list_gist_commits", method: http.MethodGet, path: "/gists/g1/commits", resp: `{"id":"g1"}`,
			call: func(c *Client) error {
				v, err := c.ListGistCommits("g1")
				return assertAPI(err, v != nil && v.ID == "g1", "commits")
			}},
		{name: "list_gist_comments", method: http.MethodGet, path: "/gists/g1/comments", resp: `[{"id":5}]`,
			call: func(c *Client) error {
				v, err := c.ListGistComments("g1")
				return assertAPI(err, len(v) == 1, "comments")
			}},
		{name: "get_gist_comment", method: http.MethodGet, path: "/gists/g1/comments/5", resp: `{"id":5}`,
			call: func(c *Client) error {
				v, err := c.GetGistComment("g1", 5)
				return assertAPI(err, v != nil && v.ID == 5, "comment")
			}},
		{name: "create_gist_comment", method: http.MethodPost, path: "/gists/g1/comments", bodySub: []string{`"body":"hi"`}, resp: `{"id":6}`,
			call: func(c *Client) error {
				v, err := c.CreateGistComment("g1", CreateGistCommentOptions{Body: "hi"})
				return assertAPI(err, v != nil && v.ID == 6, "comment")
			}},
		{name: "update_gist_comment", method: http.MethodPatch, path: "/gists/g1/comments/6", bodySub: []string{`"body":"edited"`}, resp: `{"id":6,"body":"edited"}`,
			call: func(c *Client) error {
				v, err := c.UpdateGistComment("g1", 6, UpdateGistCommentOptions{Body: "edited"})
				return assertAPI(err, v != nil && v.Body == "edited", "comment")
			}},
		{name: "delete_gist_comment", method: http.MethodDelete, path: "/gists/g1/comments/6", status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteGistComment("g1", 6) }},
	})
}

func TestClient_ActivityNotificationsMessagesAndChecksContract(t *testing.T) {
	runAPIContractCases(t, "tc-004-4", []apiContractCase{
		{name: "list_network_events", method: http.MethodGet, path: "/networks/gitee/demo/events", query: "limit=10", resp: `[{"id":"e1"}]`,
			call: func(c *Client) error {
				v, err := c.ListNetworkEvents("gitee", "demo", ListEventsOptions{Limit: 10})
				return assertAPI(err, len(v) == 1, "events")
			}},
		{name: "list_org_events", method: http.MethodGet, path: "/orgs/gitee/events", query: "limit=5", resp: `[{"id":"e2"}]`,
			call: func(c *Client) error {
				v, err := c.ListOrgEvents("gitee", ListEventsOptions{Limit: 5})
				return assertAPI(err, len(v) == 1, "events")
			}},
		{name: "list_user_events_all", method: http.MethodGet, path: "/users/alice/events", query: "limit=10", resp: `[{"id":"e3"}]`,
			call: func(c *Client) error {
				v, err := c.ListUserEvents("alice", false, ListEventsOptions{Limit: 10})
				return assertAPI(err, len(v) == 1, "events")
			}},
		{name: "list_user_events_public", method: http.MethodGet, path: "/users/alice/events/public", query: "limit=10", resp: `[{"id":"e4"}]`,
			call: func(c *Client) error {
				v, err := c.ListUserEvents("alice", true, ListEventsOptions{Limit: 10})
				return assertAPI(err, len(v) == 1, "events")
			}},
		{name: "list_user_received_events_all", method: http.MethodGet, path: "/users/alice/received_events", query: "limit=10", resp: `[{"id":"e5"}]`,
			call: func(c *Client) error {
				v, err := c.ListUserReceivedEvents("alice", false, ListEventsOptions{Limit: 10})
				return assertAPI(err, len(v) == 1, "events")
			}},
		{name: "list_user_received_events_public", method: http.MethodGet, path: "/users/alice/received_events/public", query: "limit=10", resp: `[{"id":"e6"}]`,
			call: func(c *Client) error {
				v, err := c.ListUserReceivedEvents("alice", true, ListEventsOptions{Limit: 10})
				return assertAPI(err, len(v) == 1, "events")
			}},
		{name: "check_subscription", method: http.MethodGet, path: "/user/subscriptions/gitee/demo", status: http.StatusNoContent,
			call: func(c *Client) error { return c.CheckSubscription("gitee", "demo") }},
		{name: "watch_repo", method: http.MethodPut, path: "/user/subscriptions/gitee/demo", bodySub: []string{`"watch_type":"watching"`}, status: http.StatusNoContent,
			call: func(c *Client) error { return c.WatchRepo("gitee", "demo") }},
		{name: "unwatch_repo", method: http.MethodDelete, path: "/user/subscriptions/gitee/demo", status: http.StatusNoContent,
			call: func(c *Client) error { return c.UnwatchRepo("gitee", "demo") }},
		{name: "list_repo_notifications", method: http.MethodGet, path: "/repos/gitee/demo/notifications", query: "page=1&per_page=10&unread=true", resp: `{"total_count":1,"list":[{"id":1}]}`,
			call: func(c *Client) error {
				v, err := c.ListRepoNotifications("gitee", "demo", ListRepoNotificationsOptions{Unread: BoolPtr(true), Page: 1, PerPage: 10})
				return assertAPI(err, v != nil && v.TotalCount == 1, "notifications")
			}},
		{name: "mark_repo_notifications_read", method: http.MethodPut, path: "/repos/gitee/demo/notifications", bodySub: []string{`"ids":"1,2"`}, status: http.StatusNoContent,
			call: func(c *Client) error {
				return c.MarkRepoNotificationsRead("gitee", "demo", MarkNotificationsReadOptions{IDs: "1,2"})
			}},
		{name: "list_notifications", method: http.MethodGet, path: "/notifications/threads", query: "type=event", resp: `{"total_count":2,"list":[]}`,
			call: func(c *Client) error {
				v, err := c.ListNotifications(ListNotificationsOptions{Type: "event"})
				return assertAPI(err, v != nil && v.TotalCount == 2, "notifications")
			}},
		{name: "mark_all_notifications_read", method: http.MethodPut, path: "/notifications/threads", bodySub: []string{`"ids":"3"`}, status: http.StatusNoContent,
			call: func(c *Client) error { return c.MarkAllNotificationsRead(MarkNotificationsReadOptions{IDs: "3"}) }},
		{name: "get_notification", method: http.MethodGet, path: "/notifications/threads/12", resp: `{"id":12}`,
			call: func(c *Client) error {
				v, err := c.GetNotification("12")
				return assertAPI(err, v != nil && v.ID == 12, "notification")
			}},
		{name: "mark_notification_read", method: http.MethodPatch, path: "/notifications/threads/12", status: http.StatusNoContent,
			call: func(c *Client) error { return c.MarkNotificationRead("12") }},
		{name: "create_message", method: http.MethodPost, path: "/notifications/messages", bodySub: []string{`"username":"alice"`, `"content":"hello"`}, resp: `{"id":20}`,
			call: func(c *Client) error {
				v, err := c.CreateMessage(CreateMessageOptions{Username: "alice", Content: "hello"})
				return assertAPI(err, v != nil && v.ID == 20, "message")
			}},
		{name: "mark_all_messages_read", method: http.MethodPut, path: "/notifications/messages", bodySub: []string{`"ids":"20"`}, status: http.StatusNoContent,
			call: func(c *Client) error { return c.MarkAllMessagesRead(MarkMessagesReadOptions{IDs: "20"}) }},
		{name: "get_message", method: http.MethodGet, path: "/notifications/messages/20", resp: `{"id":20}`,
			call: func(c *Client) error {
				v, err := c.GetMessage("20")
				return assertAPI(err, v != nil && v.ID == 20, "message")
			}},
		{name: "mark_message_read", method: http.MethodPatch, path: "/notifications/messages/20", status: http.StatusNoContent,
			call: func(c *Client) error { return c.MarkMessageRead("20") }},
		{name: "create_check_run", method: http.MethodPost, path: "/repos/gitee/demo/check-runs", bodySub: []string{`"name":"ci"`, `"head_sha":"abc"`}, resp: `{"id":101}`,
			call: func(c *Client) error {
				v, err := c.CreateCheckRun("gitee", "demo", CreateCheckRunOptions{Name: "ci", HeadSHA: "abc"})
				return assertAPI(err, v != nil && v.ID == 101, "check run")
			}},
		{name: "get_check_run", method: http.MethodGet, path: "/repos/gitee/demo/check-runs/101", resp: `{"id":101,"status":"completed"}`,
			call: func(c *Client) error {
				v, err := c.GetCheckRun("gitee", "demo", 101)
				return assertAPI(err, v != nil && v.Status == "completed", "check run")
			}},
		{name: "update_check_run", method: http.MethodPatch, path: "/repos/gitee/demo/check-runs/101", bodySub: []string{`"status":"completed"`}, resp: `{"id":101}`,
			call: func(c *Client) error {
				v, err := c.UpdateCheckRun("gitee", "demo", 101, UpdateCheckRunOptions{Status: "completed"})
				return assertAPI(err, v != nil && v.ID == 101, "check run")
			}},
	})
}

func TestClient_OrgsEnterprisesAndUsersContract(t *testing.T) {
	runAPIContractCases(t, "tc-004-4", []apiContractCase{
		{name: "list_orgs", method: http.MethodGet, path: "/user/orgs", query: "admin=true&page=1&per_page=10", resp: `[{"login":"gitee"}]`,
			call: func(c *Client) error {
				v, err := c.ListOrgs(ListOrgsOptions{Admin: true, Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "orgs")
			}},
		{name: "get_user_orgs_by_username", method: http.MethodGet, path: "/users/alice/orgs", resp: `[{"login":"gitee"}]`,
			call: func(c *Client) error {
				v, err := c.GetUserOrgsByUsername("alice")
				return assertAPI(err, len(v) == 1, "orgs")
			}},
		{name: "get_org", method: http.MethodGet, path: "/orgs/gitee", resp: `{"login":"gitee"}`,
			call: func(c *Client) error {
				v, err := c.GetOrg("gitee")
				return assertAPI(err, v != nil && v.Login == "gitee", "org")
			}},
		{name: "list_org_members", method: http.MethodGet, path: "/orgs/gitee/members", query: "page=1&per_page=10&role=admin", resp: `[{"login":"alice"}]`,
			call: func(c *Client) error {
				v, err := c.ListOrgMembers("gitee", ListOrgMembersOptions{Role: "admin", Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "members")
			}},
		{name: "list_enterprises", method: http.MethodGet, path: "/user/enterprises", query: "admin=true&page=1&per_page=10", resp: `[{"path":"gitee"}]`,
			call: func(c *Client) error {
				v, err := c.ListEnterprises(ListEnterprisesOptions{Admin: BoolPtr(true), Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "enterprises")
			}},
		{name: "get_enterprise", method: http.MethodGet, path: "/enterprises/gitee", resp: `{"path":"gitee"}`,
			call: func(c *Client) error {
				v, err := c.GetEnterprise("gitee")
				return assertAPI(err, v != nil && v.Path == "gitee", "enterprise")
			}},
		{name: "list_enterprise_members", method: http.MethodGet, path: "/enterprises/gitee/members", query: "page=1&per_page=10&role=member", resp: `[{"role":"member"}]`,
			call: func(c *Client) error {
				v, err := c.ListEnterpriseMembers("gitee", ListEnterpriseMembersOptions{Role: "member", Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "members")
			}},
		{name: "add_enterprise_member", method: http.MethodPost, path: "/enterprises/gitee/members", bodySub: []string{`"username":"alice"`}, status: http.StatusCreated,
			call: func(c *Client) error {
				return c.AddEnterpriseMember("gitee", AddEnterpriseMemberOptions{Username: "alice", Role: "member"})
			}},
		{name: "search_enterprise_member", method: http.MethodGet, path: "/enterprises/gitee/members/search", query: "query_type=username&query_value=alice", resp: `{"role":"member"}`,
			call: func(c *Client) error {
				v, err := c.SearchEnterpriseMember("gitee", SearchEnterpriseMemberOptions{QueryType: "username", QueryValue: "alice"})
				return assertAPI(err, v != nil && v.Role == "member", "member")
			}},
		{name: "get_enterprise_member", method: http.MethodGet, path: "/enterprises/gitee/members/alice", resp: `{"active":true}`,
			call: func(c *Client) error {
				v, err := c.GetEnterpriseMember("gitee", "alice")
				return assertAPI(err, v != nil && v.Active, "member")
			}},
		{name: "update_enterprise_member", method: http.MethodPut, path: "/enterprises/gitee/members/alice", bodySub: []string{`"role":"admin"`}, resp: `{"role":"admin"}`,
			call: func(c *Client) error {
				v, err := c.UpdateEnterpriseMember("gitee", "alice", UpdateEnterpriseMemberOptions{Role: "admin"})
				return assertAPI(err, v != nil && v.Role == "admin", "member")
			}},
		{name: "remove_enterprise_member", method: http.MethodDelete, path: "/enterprises/gitee/members/alice", status: http.StatusNoContent,
			call: func(c *Client) error { return c.RemoveEnterpriseMember("gitee", "alice") }},
		{name: "list_enterprise_repos", method: http.MethodGet, path: "/enterprises/gitee/repos", query: "direct=false&page=1&per_page=10&search=demo&type=all", resp: `[{"name":"demo"}]`,
			call: func(c *Client) error {
				v, err := c.ListEnterpriseRepos("gitee", ListEnterpriseReposOptions{Search: "demo", Type: "all", Direct: BoolPtr(false), Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "repos")
			}},
		{name: "get_authenticated_user", method: http.MethodGet, path: "/user", resp: `{"login":"alice"}`,
			call: func(c *Client) error {
				v, err := c.GetAuthenticatedUser()
				return assertAPI(err, v != nil && v.Login == "alice", "user")
			}},
		{name: "update_authenticated_user", method: http.MethodPatch, path: "/user", bodySub: []string{`"name":"Alice"`}, resp: `{"login":"alice","name":"Alice"}`,
			call: func(c *Client) error {
				v, err := c.UpdateAuthenticatedUser(UpdateUserOptions{Name: StringPtr("Alice")})
				return assertAPI(err, v != nil && v.Name == "Alice", "user")
			}},
		{name: "list_followers", method: http.MethodGet, path: "/user/followers", query: "page=1&per_page=10", resp: `[{"login":"bob"}]`,
			call: func(c *Client) error {
				v, err := c.ListFollowers(ListUsersOptions{Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "followers")
			}},
		{name: "list_following", method: http.MethodGet, path: "/user/following", query: "page=1&per_page=10", resp: `[{"login":"bob"}]`,
			call: func(c *Client) error {
				v, err := c.ListFollowing(ListUsersOptions{Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "following")
			}},
		{name: "check_following", method: http.MethodGet, path: "/user/following/alice", status: http.StatusNoContent,
			call: func(c *Client) error { return c.CheckFollowing("alice") }},
		{name: "follow_user", method: http.MethodPut, path: "/user/following/alice", status: http.StatusNoContent,
			call: func(c *Client) error { return c.FollowUser("alice") }},
		{name: "unfollow_user", method: http.MethodDelete, path: "/user/following/alice", status: http.StatusNoContent,
			call: func(c *Client) error { return c.UnfollowUser("alice") }},
		{name: "list_ssh_keys", method: http.MethodGet, path: "/user/keys", query: "page=1&per_page=10", resp: `[{"id":1}]`,
			call: func(c *Client) error {
				v, err := c.ListSSHKeys(ListUsersOptions{Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "keys")
			}},
		{name: "create_ssh_key", method: http.MethodPost, path: "/user/keys", bodySub: []string{`"title":"work"`}, resp: `{"id":2}`,
			call: func(c *Client) error {
				v, err := c.CreateSSHKey(CreateSSHKeyOptions{Key: "ssh-ed25519 AAAA", Title: "work"})
				return assertAPI(err, v != nil && v.ID == 2, "key")
			}},
		{name: "get_ssh_key", method: http.MethodGet, path: "/user/keys/2", resp: `{"id":2}`,
			call: func(c *Client) error { v, err := c.GetSSHKey(2); return assertAPI(err, v != nil && v.ID == 2, "key") }},
		{name: "delete_ssh_key", method: http.MethodDelete, path: "/user/keys/2", status: http.StatusNoContent,
			call: func(c *Client) error { return c.DeleteSSHKey(2) }},
		{name: "get_user", method: http.MethodGet, path: "/users/alice", resp: `{"login":"alice"}`,
			call: func(c *Client) error {
				v, err := c.GetUser("alice")
				return assertAPI(err, v != nil && v.Login == "alice", "user")
			}},
		{name: "list_user_following", method: http.MethodGet, path: "/users/alice/following", query: "page=1&per_page=10", resp: `[{"login":"bob"}]`,
			call: func(c *Client) error {
				v, err := c.ListUserFollowing("alice", ListUsersOptions{Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "following")
			}},
		{name: "check_user_following", method: http.MethodGet, path: "/users/alice/following/bob", status: http.StatusNoContent,
			call: func(c *Client) error { return c.CheckUserFollowing("alice", "bob") }},
		{name: "list_user_ssh_keys", method: http.MethodGet, path: "/users/alice/keys", query: "page=1&per_page=10", resp: `[{"id":3}]`,
			call: func(c *Client) error {
				v, err := c.ListUserSSHKeys("alice", ListUsersOptions{Page: 1, PerPage: 10})
				return assertAPI(err, len(v) == 1, "keys")
			}},
		{name: "list_emails", method: http.MethodGet, path: "/emails", resp: `[{"email":"alice@example.com","verified":true}]`,
			call: func(c *Client) error {
				v, err := c.ListEmails()
				return assertAPI(err, len(v) == 1 && v[0].Verified, "emails")
			}},
	})
}

func TestClient_DomainErrorBoundaries(t *testing.T) {
	t.Run("delete_release_looks_up_id_then_deletes [tc-004-4]", func(t *testing.T) {
		var calls []string
		client := NewClient("gitee.com", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls = append(calls, req.Method+" "+req.URL.Path)
				if req.Method == http.MethodGet {
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"id":88,"tag_name":"v1.0.0"}`)), Header: make(http.Header), Request: req}, nil
				}
				return &http.Response{StatusCode: http.StatusNoContent, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header), Request: req}, nil
			}),
		}
		if err := client.DeleteRelease("gitee", "demo", "v1.0.0"); err != nil {
			t.Fatalf("DeleteRelease() error = %v", err)
		}
		if got, want := strings.Join(calls, ","), "GET /api/v5/repos/gitee/demo/releases/tags/v1.0.0,DELETE /api/v5/repos/gitee/demo/releases/88"; got != want {
			t.Fatalf("calls = %q, want %q", got, want)
		}
	})

	t.Run("delete_release_stops_when_lookup_fails [tc-004-2]", func(t *testing.T) {
		var calls []string
		client := NewClient("gitee.com", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls = append(calls, req.Method+" "+req.URL.Path)
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(`{"message":"not found"}`)), Header: make(http.Header), Request: req}, nil
			}),
		}
		if err := client.DeleteRelease("gitee", "demo", "v404"); err == nil || !strings.Contains(err.Error(), "404") || len(calls) != 1 {
			t.Fatalf("expected 404 with single lookup call, got err=%v calls=%v", err, calls)
		}
	})

	t.Run("is_gist_starred_returns_false_and_404_error [tc-004-2]", func(t *testing.T) {
		called := false
		client := NewClient("gitee.com", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				called = true
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(`{"message":"Not Found"}`)), Header: make(http.Header), Request: req}, nil
			}),
		}
		if starred, err := client.IsGistStarred("g1"); !called || err == nil || starred || !strings.Contains(err.Error(), "404") {
			t.Fatalf("got (called=%v, starred=%v, err=%v), want (true, false, 404 err)", called, starred, err)
		}
	})
}
