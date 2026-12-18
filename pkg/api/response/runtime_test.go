package response

import (
	"encoding/json"
	"testing"
)

func TestIssueUnmarshalMatchesLiveResponseShape(t *testing.T) {
	payload := []byte(`{
		"id": 1,
		"number": "IJTYTH",
		"state": "open",
		"title": "smoke issue",
		"scheduled_time": 0
	}`)

	var issue Issue
	if err := json.Unmarshal(payload, &issue); err != nil {
		t.Fatalf("json.Unmarshal(issue) returned error: %v", err)
	}

	if issue.Number != "IJTYTH" {
		t.Fatalf("issue.Number = %q, want %q", issue.Number, "IJTYTH")
	}
}

func TestIssueCommentUnmarshalMatchesLiveResponseShape(t *testing.T) {
	t.Run("issue_comment_fields [tc-004-1]", func(t *testing.T) {
		payload := []byte(`{
			"id": 1,
			"body": "comment",
			"source": {},
			"target": {}
		}`)

		var comment IssueComment
		if err := json.Unmarshal(payload, &comment); err != nil {
			t.Fatalf("json.Unmarshal(comment) returned error: %v", err)
		}
		if comment.ID != 1 {
			t.Fatalf("comment.ID = %d, want 1", comment.ID)
		}
		if comment.Body != "comment" {
			t.Fatalf("comment.Body = %q, want %q", comment.Body, "comment")
		}
		if comment.Source == nil {
			t.Fatal("comment.Source is nil, want empty object")
		}
		if comment.Target == nil {
			t.Fatal("comment.Target is nil, want empty object")
		}
	})
}

func TestCheckRunListUnmarshalMatchesLiveResponseShape(t *testing.T) {
	payload := []byte(`{
		"total_count": 1,
		"check_runs": [
			{
				"id": 26691196,
				"head_sha": "6ad580ae6d4405fb129f0ce2fac180c1c1e318e3",
				"url": "https://gitee.com/api/v5/repos/gitee/example/check-runs/26691196",
				"html_url": "https://gitee.com/gitee/example/run?id=26691196",
				"details_url": null,
				"status": "queued",
				"conclusion": null,
				"started_at": "2026-06-11T20:57:56+08:00",
				"completed_at": null,
				"output": {
					"title": null,
					"summary": null,
					"text": null,
					"annotations_count": 0,
					"annotations_url": "https://gitee.com/api/v5/repos/gitee/example/check-runs/26691196/annotations"
				},
				"name": "smoke-check"
			}
		]
	}`)

	var result CheckRunList
	if err := json.Unmarshal(payload, &result); err != nil {
		t.Fatalf("json.Unmarshal(check run list) returned error: %v", err)
	}

	if len(result.CheckRuns) != 1 {
		t.Fatalf("len(result.CheckRuns) = %d, want 1", len(result.CheckRuns))
	}
}

func TestBranchUnmarshalMatchesLiveListResponseShape(t *testing.T) {
	payload := []byte(`{
		"name": "master",
		"commit": {
			"sha": "e80c3720a55b73df7a3f9cd3de35a8ec6fe9976a",
			"url": "https://gitee.com/api/v5/repos/gitee/example/commits/e80c3720a55b73df7a3f9cd3de35a8ec6fe9976a",
			"commit": {
				"author": {
					"name": "gitee",
					"date": "2026-06-11T20:29:54+08:00",
					"email": "noreply@gitee.com"
				},
				"committer": {
					"name": "Gitee",
					"date": "2026-06-11T20:29:54+08:00",
					"email": "noreply@gitee.com"
				},
				"message": "Initial commit"
			}
		},
		"protected": false,
		"protection_url": "https://gitee.com/api/v5/repos/gitee/example/branches/master/protection"
	}`)

	var branch Branch
	if err := json.Unmarshal(payload, &branch); err != nil {
		t.Fatalf("json.Unmarshal(branch) returned error: %v", err)
	}

	if branch.Commit.SHA != "e80c3720a55b73df7a3f9cd3de35a8ec6fe9976a" {
		t.Fatalf("branch.Commit.SHA = %q, want %q", branch.Commit.SHA, "e80c3720a55b73df7a3f9cd3de35a8ec6fe9976a")
	}
}

func TestCompleteBranchUnmarshalMatchesLiveDetailResponseShape(t *testing.T) {
	payload := []byte(`{
		"name": "master",
		"commit": {
			"sha": "e80c3720a55b73df7a3f9cd3de35a8ec6fe9976a",
			"url": "https://gitee.com/api/v5/repos/gitee/example/commits/e80c3720a55b73df7a3f9cd3de35a8ec6fe9976a",
			"commit": {
				"author": {
					"name": "gitee",
					"date": "2026-06-11T12:29:54+00:00",
					"email": "noreply@gitee.com"
				},
				"url": "https://gitee.com/api/v5/repos/gitee/example/git/commits/e80c3720a55b73df7a3f9cd3de35a8ec6fe9976a",
				"message": "Initial commit",
				"tree": {
					"sha": "89c99eab704e112e2ef512a05f1408b72990c261",
					"url": "https://gitee.com/api/v5/repos/gitee/example/git/trees/89c99eab704e112e2ef512a05f1408b72990c261"
				},
				"committer": {
					"name": "Gitee",
					"date": "2026-06-11T12:29:54+00:00",
					"email": "noreply@gitee.com"
				}
			},
			"author": {
				"avatar_url": "https://foruda.gitee.com/avatar.png",
				"url": "https://gitee.com/api/v5/users/gitee",
				"id": 17183222,
				"login": "gitee"
			},
			"parents": [],
			"committer": {
				"avatar_url": "https://foruda.gitee.com/avatar2.png",
				"url": "https://gitee.com/api/v5/users/gitee-bot",
				"id": 10186697,
				"login": "gitee-bot"
			}
		},
		"_links": {
			"html": "https://gitee.com/gitee/example/tree/master",
			"self": "https://gitee.com/api/v5/repos/gitee/example/branches/master"
		},
		"protected": false,
		"protection_url": "https://gitee.com/api/v5/repos/gitee/example/branches/master/protection"
	}`)

	var branch CompleteBranch
	if err := json.Unmarshal(payload, &branch); err != nil {
		t.Fatalf("json.Unmarshal(complete branch) returned error: %v", err)
	}

	if branch.Links.HTML == "" {
		t.Fatal("branch.Links.HTML is empty")
	}
}
