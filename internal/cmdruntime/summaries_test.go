package cmdruntime

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/ricsy/gt/pkg/api"
)

func TestResolveOwnerRepoUnifiedPrecedence(t *testing.T) {
	t.Setenv("GT_REPO", "")
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")

	t.Run("accepts_owner_slash_repo_in_repo_flag", func(t *testing.T) {
		owner, repo, err := ResolveOwnerRepo(context.Background(), "", "gitee/demo")
		if err != nil || owner != "gitee" || repo != "demo" {
			t.Fatalf("ResolveOwnerRepo('', 'gitee/demo') = (%q, %q, %v)", owner, repo, err)
		}
	})

	t.Run("accepts_legacy_owner_and_repo_pair", func(t *testing.T) {
		owner, repo, err := ResolveOwnerRepo(context.Background(), "gitee", "demo")
		if err != nil || owner != "gitee" || repo != "demo" {
			t.Fatalf("ResolveOwnerRepo('gitee', 'demo') = (%q, %q, %v)", owner, repo, err)
		}
	})

	t.Run("rejects_conflicting_owner_and_owner_slash_repo", func(t *testing.T) {
		if _, _, err := ResolveOwnerRepo(context.Background(), "alice", "gitee/demo"); err == nil || !strings.Contains(err.Error(), "conflicts") {
			t.Fatalf("expected conflict error, got %v", err)
		}
	})

	t.Run("enforces_org_scope_even_with_legacy_owner_flag", func(t *testing.T) {
		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModeOrg)
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
		if _, _, err := ResolveOwnerRepo(context.Background(), "alice", "demo"); err == nil || !strings.Contains(err.Error(), "outside the active scope") {
			t.Fatalf("expected org scope error, got %v", err)
		}
	})
}

func TestSummariesReducePayloadSizeSignificantly(t *testing.T) {
	longBody := strings.Repeat("Detailed markdown description for token reduction test.\n", 20)
	prPayload := map[string]any{
		"id":         901,
		"number":     42,
		"state":      "open",
		"title":      "Optimize token output",
		"body":       longBody,
		"html_url":   "https://gitee.com/gitee/demo/pulls/42",
		"diff_url":   "https://gitee.com/gitee/demo/pulls/42.diff",
		"patch_url":  "https://gitee.com/gitee/demo/pulls/42.patch",
		"url":        "https://gitee.com/api/v5/repos/gitee/demo/pulls/42",
		"updated_at": "2026-12-18T00:00:00Z",
		"user":       map[string]any{"id": 1, "login": "alice", "name": "Alice", "avatar_url": "https://gitee.com/a.png"},
		"head":       map[string]any{"ref": "feat/token", "sha": "abc1234"},
		"base":       map[string]any{"ref": "main", "sha": "def5678"},
	}
	rawPR, _ := json.Marshal(prPayload)
	var fullPR api.PullRequest
	if err := json.Unmarshal(rawPR, &fullPR); err != nil {
		t.Fatalf("unmarshal PR: %v", err)
	}

	fullPRBytes, _ := json.Marshal(fullPR)
	summaryPRBytes, _ := json.Marshal(SummarizePR(fullPR, false))
	compactPRBytes, _ := json.Marshal(SummarizePR(fullPR, true))

	if len(summaryPRBytes)*10 >= len(fullPRBytes)*3 {
		t.Fatalf("expected PRSummary to reduce payload by >70%%: full=%d summary=%d", len(fullPRBytes), len(summaryPRBytes))
	}
	if len(compactPRBytes) >= len(summaryPRBytes) {
		t.Fatalf("expected compact PRSummary (%d) smaller than default (%d)", len(compactPRBytes), len(summaryPRBytes))
	}

	issuePayload := map[string]any{
		"id":         501,
		"number":     "I9XYZ",
		"state":      "open",
		"title":      "Fix pipeline handoff",
		"body":       longBody,
		"html_url":   "https://gitee.com/gitee/demo/issues/I9XYZ",
		"url":        "https://gitee.com/api/v5/repos/gitee/demo/issues/I9XYZ",
		"updated_at": "2026-12-18T00:00:00Z",
		"user":       map[string]any{"id": 1, "login": "alice", "name": "Alice"},
	}
	rawIssue, _ := json.Marshal(issuePayload)
	var fullIssue api.Issue
	if err := json.Unmarshal(rawIssue, &fullIssue); err != nil {
		t.Fatalf("unmarshal Issue: %v", err)
	}

	fullIssueBytes, _ := json.Marshal(fullIssue)
	summaryIssueBytes, _ := json.Marshal(SummarizeIssue(fullIssue, false))
	if len(summaryIssueBytes)*10 >= len(fullIssueBytes)*3 {
		t.Fatalf("expected IssueSummary to reduce payload by >70%%: full=%d summary=%d", len(fullIssueBytes), len(summaryIssueBytes))
	}
}
