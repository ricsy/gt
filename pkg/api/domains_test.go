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
