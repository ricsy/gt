package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestClient_ListIssues(t *testing.T) {
	t.Skip("requires mock setup")
}

func TestClient_GetIssue(t *testing.T) {
	t.Skip("requires mock setup")
}

func TestClient_CreateIssue(t *testing.T) {
	t.Skip("requires mock setup")
}

func TestClient_CloseIssue(t *testing.T) {
	t.Skip("requires mock setup")
}

func TestClient_ReopenIssue(t *testing.T) {
	t.Skip("requires mock setup")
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
