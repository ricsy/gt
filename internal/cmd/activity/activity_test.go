package activity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func buildActivityTestGroup(t *testing.T) cobraadapter.Group {
	t.Helper()
	return cobraadapter.Group{Path: []string{"activity"}, Short: "Manage activity events and watches", RunHelp: true}
}

func TestActivityCommand(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		buildActivityTestGroup(t),
		cobraadapter.Group{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
	)
	activityNode := cmdtest.FindSubcommand(t, root, "activity")
	if activityNode.Use != "activity" {
		t.Errorf("expected use 'activity', got %s", activityNode.Use)
	}
	if len(activityNode.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(activityNode.Commands()))
	}
}

func TestActivityWatchCommand(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		buildActivityTestGroup(t),
		cobraadapter.Group{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
	)
	watchNode := cmdtest.FindSubcommand(t, root, "activity", "watch")
	if watchNode.Use != "watch" {
		t.Errorf("expected use 'watch', got %s", watchNode.Use)
	}
	if len(watchNode.Commands()) != 3 {
		t.Errorf("expected 3 subcommands, got %d", len(watchNode.Commands()))
	}
}

func TestActivityCommandFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		buildActivityTestGroup(t),
		cobraadapter.Group{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
	)

	eventsCmd := cmdtest.FindSubcommand(t, root, "activity", "events")
	cmdtest.AssertFlagsExist(t, eventsCmd, "repo", "org", "public", "received", "network", "per-page", "prev-id", "fields", "full", "compact")
	if eventsCmd.Flags().Lookup("page") != nil {
		t.Fatal("expected activity events command not to declare --page flag")
	}

	watchListCmd := cmdtest.FindSubcommand(t, root, "activity", "watch", "list")
	cmdtest.AssertFlagsExist(t, watchListCmd, "page", "per-page", "prev-id", "fields", "full", "compact")

	watchRepoCmd := cmdtest.FindSubcommand(t, root, "activity", "watch", "repo")
	cmdtest.AssertFlagsExist(t, watchRepoCmd, "repo")

	unwatchCmd := cmdtest.FindSubcommand(t, root, "activity", "watch", "unwatch")
	cmdtest.AssertFlagsExist(t, unwatchCmd, "repo")

	subscribersCmd := cmdtest.FindSubcommand(t, root, "activity", "subscribers")
	cmdtest.AssertFlagsExist(t, subscribersCmd, "repo", "page", "per-page")
}

func TestActivityPaginationValidationAndQueryMapping(t *testing.T) {
	cmdtest.IsolateConfigDir(t)
	t.Setenv("GITEE_TOKEN", "test-token")
	t.Setenv("GT_HOST", "gitee.com")
	t.Setenv("GT_REPO", "")
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	t.Setenv("GT_ENV_FILE", "")

	originalFactory := cmdruntime.NewCommandHTTPClient
	t.Cleanup(func() {
		cmdruntime.NewCommandHTTPClient = originalFactory
	})

	cases := []struct {
		name        string
		args        []string
		wantErrText string
		wantPath    string
		wantQuery   string
	}{
		{
			name:        "events rejects unsupported page flag [tc-008-4]",
			args:        []string{"activity", "events", "--repo", "gitee/demo", "--page", "2"},
			wantErrText: "unknown flag: --page",
		},
		{
			name:      "events maps prev-id and per-page to cursor query [tc-008-5]",
			args:      []string{"activity", "events", "--repo", "gitee/demo", "--prev-id", "42", "--per-page", "10"},
			wantPath:  "/api/v5/repos/gitee/demo/events",
			wantQuery: "limit=10&prev_id=42",
		},
		{
			name:      "watch list self uses page pagination [tc-008-5]",
			args:      []string{"activity", "watch", "list", "--page", "2", "--per-page", "10"},
			wantPath:  "/api/v5/user/subscriptions",
			wantQuery: "page=2&per_page=10",
		},
		{
			name:        "watch list self rejects prev-id [tc-008-4]",
			args:        []string{"activity", "watch", "list", "--prev-id", "99"},
			wantErrText: "--prev-id is only supported when listing another user's subscriptions",
		},
		{
			name:        "watch list self rejects negative prev-id [tc-008-4]",
			args:        []string{"activity", "watch", "list", "--prev-id", "-1"},
			wantErrText: "--prev-id is only supported when listing another user's subscriptions",
		},
		{
			name:        "watch list user rejects page [tc-008-4]",
			args:        []string{"activity", "watch", "list", "alice", "--page", "2"},
			wantErrText: "--page is not supported when listing another user's subscriptions",
		},
		{
			name:        "watch list user rejects negative page [tc-008-4]",
			args:        []string{"activity", "watch", "list", "alice", "--page", "-1"},
			wantErrText: "--page is not supported when listing another user's subscriptions",
		},
		{
			name:      "watch list user maps prev-id and per-page to cursor query [tc-008-5]",
			args:      []string{"activity", "watch", "list", "alice", "--prev-id", "99", "--per-page", "20"},
			wantPath:  "/api/v5/users/alice/subscriptions",
			wantQuery: "limit=20&prev_id=99",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			httpCalled := false
			cmdruntime.NewCommandHTTPClient = func() *http.Client {
				return &http.Client{
					Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
						httpCalled = true
						if req.Method != http.MethodGet || req.URL.Path != tc.wantPath || req.URL.RawQuery != tc.wantQuery {
							t.Fatalf("got %s %s?%s, want GET %s?%s", req.Method, req.URL.Path, req.URL.RawQuery, tc.wantPath, tc.wantQuery)
						}
						return &http.Response{
							StatusCode: http.StatusOK,
							Header:     http.Header{"Content-Type": []string{"application/json"}},
							Body:       io.NopCloser(strings.NewReader("[]")),
						}, nil
					}),
				}
			}

			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
				buildActivityTestGroup(t),
				cobraadapter.Group{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
			)
			root.SetOut(new(bytes.Buffer))
			root.SetErr(new(bytes.Buffer))
			root.SetArgs(tc.args)

			err := root.Execute()
			if tc.wantErrText != "" {
				if err == nil {
					t.Fatalf("Execute() error = nil, want substring %q", tc.wantErrText)
				}
				if !strings.Contains(cmdtest.RenderCLIError(err), tc.wantErrText) {
					t.Fatalf("Execute() error = %q, want substring %q", cmdtest.RenderCLIError(err), tc.wantErrText)
				}
				if httpCalled {
					t.Fatal("expected invalid pagination flag to fail before sending HTTP request")
				}
				return
			}
			if err != nil {
				t.Fatalf("Execute() unexpected error = %v (%s)", err, cmdtest.RenderCLIError(err))
			}
			if !httpCalled {
				t.Fatal("expected HTTP request to be sent")
			}
		})
	}
}

func TestActivityExecutionContracts(t *testing.T) {
	cases := []struct {
		name        string
		args        []string
		handler     cmdtest.RoundTripFunc
		wantCalled  bool
		wantOut     []string
		wantErrText string
	}{
		{
			name:       "events network for repo [tc-008-5]",
			args:       []string{"activity", "events", "--repo", "gitee/demo", "--network", "--per-page", "10"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/networks/gitee/demo/events" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":"11","type":"PushEvent","created_at":"2026-01-01"}]`), nil
			},
			wantOut: []string{"11\tPushEvent\t2026-01-01"},
		},
		{
			name:       "events for org [tc-008-5]",
			args:       []string{"activity", "events", "--org", "gitee"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/orgs/gitee/events" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":"12","type":"CreateEvent","created_at":"2026-01-02"}]`), nil
			},
			wantOut: []string{"12\tCreateEvent\t2026-01-02"},
		},
		{
			name:       "events for user public [tc-008-5]",
			args:       []string{"activity", "events", "alice", "--public"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/users/alice/events/public" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":"13","type":"WatchEvent","created_at":"2026-01-03"}]`), nil
			},
			wantOut: []string{"13\tWatchEvent\t2026-01-03"},
		},
		{
			name:       "events for user received [tc-008-5]",
			args:       []string{"activity", "events", "alice", "--received"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/users/alice/received_events" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"id":"14","type":"ForkEvent","created_at":"2026-01-04"}]`), nil
			},
			wantOut: []string{"14\tForkEvent\t2026-01-04"},
		},
		{
			name:        "events without target fails before request [tc-008-2]",
			args:        []string{"activity", "events"},
			wantCalled:  false,
			wantErrText: "specify [username], --repo, or --org",
		},
		{
			name:       "watch repo [tc-008-5]",
			args:       []string{"activity", "watch", "repo", "--repo", "gitee/demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPut || req.URL.Path != "/api/v5/user/subscriptions/gitee/demo" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Watching gitee/demo"},
		},
		{
			name:       "watch unwatch [tc-008-5]",
			args:       []string{"activity", "watch", "unwatch", "--repo", "gitee/demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodDelete || req.URL.Path != "/api/v5/user/subscriptions/gitee/demo" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusNoContent, ""), nil
			},
			wantOut: []string{"Unwatched gitee/demo"},
		},
		{
			name:       "subscribers list [tc-008-5]",
			args:       []string{"activity", "subscribers", "--repo", "gitee/demo", "--page", "1", "--per-page", "10"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/repos/gitee/demo/subscribers" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"login":"alice","name":"Alice"}]`), nil
			},
			wantOut: []string{"alice\tAlice"},
		},
		{
			name:       "subscribers API error propagates [tc-008-4]",
			args:       []string{"activity", "subscribers", "--repo", "gitee/demo"},
			wantCalled: true,
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusInternalServerError, `{"message":"boom"}`), nil
			},
			wantErrText: "500",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				called = true
				if tc.handler == nil {
					t.Fatalf("unexpected HTTP call: %s %s", req.Method, req.URL.Path)
				}
				return tc.handler(req)
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
				buildActivityTestGroup(t),
				cobraadapter.Group{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
			)
			stdout, _, err := cmdtest.ExecuteCommand(root, tc.args...)

			if called != tc.wantCalled {
				t.Fatalf("http called = %v, want %v", called, tc.wantCalled)
			}
			if tc.wantErrText != "" {
				if err == nil {
					t.Fatalf("Execute() error = nil, want %q", tc.wantErrText)
				}
				if rendered := cmdtest.RenderCLIError(err); !strings.Contains(rendered, tc.wantErrText) {
					t.Fatalf("Execute() error = %q, want substring %q", rendered, tc.wantErrText)
				}
				return
			}
			if err != nil {
				t.Fatalf("Execute() unexpected error: %v (%s)", err, cmdtest.RenderCLIError(err))
			}
			for _, sub := range tc.wantOut {
				if !strings.Contains(stdout, sub) {
					t.Fatalf("stdout = %q, want substring %q", stdout, sub)
				}
			}
		})
	}
}

func TestActivityWatchListAndEventsEnvelopes(t *testing.T) {
	cmdtest.IsolateConfigDir(t)

	watchGroups := func(t *testing.T) []cobraadapter.Group {
		t.Helper()
		return []cobraadapter.Group{
			buildActivityTestGroup(t),
			{Path: []string{"activity", "watch"}, Short: "Manage repository watches", RunHelp: true},
		}
	}

	t.Run("watch list user renders repo ID in text and cursor envelope in json", func(t *testing.T) {
		const userSubPayload = `[
			{
				"id": 101,
				"full_name": "gitee/one",
				"name": "one",
				"private": false,
				"description": "first repo",
				"html_url": "https://gitee.com/gitee/one",
				"url": "https://gitee.com/api/v5/repos/gitee/one",
				"forks_url": "https://gitee.com/api/v5/repos/gitee/one/forks",
				"owner": {"id": 1, "login": "gitee", "avatar_url": "https://gitee.com/avatar.png"}
			},
			{
				"id": 102,
				"full_name": "gitee/two",
				"name": "two",
				"private": true,
				"description": "second repo",
				"html_url": "https://gitee.com/gitee/two",
				"url": "https://gitee.com/api/v5/repos/gitee/two",
				"forks_url": "https://gitee.com/api/v5/repos/gitee/two/forks",
				"owner": {"id": 1, "login": "gitee", "avatar_url": "https://gitee.com/avatar.png"}
			}
		]`
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/users/alice/subscriptions" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, userSubPayload), nil
		})

		_, rootText := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		textOut, _, err := cmdtest.ExecuteCommand(rootText, "activity", "watch", "list", "alice", "--per-page", "2")
		if err != nil {
			t.Fatalf("watch list text error = %v", err)
		}
		if !strings.Contains(textOut, "101\tgitee/one\tfirst repo\n") || !strings.Contains(textOut, "102\tgitee/two\tsecond repo\n") {
			t.Fatalf("expected repo ID in text output, got:\n%s", textOut)
		}

		_, rootJSON := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		jsonOut, _, err := cmdtest.ExecuteCommand(rootJSON, "activity", "watch", "list", "alice", "--per-page", "2", "--json")
		if err != nil {
			t.Fatalf("watch list --json error = %v", err)
		}
		var cursorEnv struct {
			Items      []map[string]any `json:"items"`
			Count      int              `json:"count"`
			Limit      int              `json:"limit"`
			NextCursor string           `json:"next_cursor"`
			HasMore    bool             `json:"has_more"`
		}
		if err := json.Unmarshal([]byte(jsonOut), &cursorEnv); err != nil {
			t.Fatalf("unmarshal cursor envelope: %v\nraw: %s", err, jsonOut)
		}
		if cursorEnv.Count != 2 || cursorEnv.Limit != 2 || !cursorEnv.HasMore || cursorEnv.NextCursor != "102" {
			t.Fatalf("unexpected cursor envelope: %+v", cursorEnv)
		}

		_, rootFull := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		fullOut, _, err := cmdtest.ExecuteCommand(rootFull, "activity", "watch", "list", "alice", "--per-page", "2", "--full", "--json")
		if err != nil {
			t.Fatalf("watch list --full --json error = %v", err)
		}
		if len(jsonOut) >= len(fullOut) {
			t.Fatalf("expected summary JSON (%d bytes) smaller than --full (%d bytes)", len(jsonOut), len(fullOut))
		}

		_, rootFields := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		fieldsOut, _, err := cmdtest.ExecuteCommand(rootFields, "activity", "watch", "list", "alice", "--per-page", "2", "--fields", "id,full_name", "--json")
		if err != nil {
			t.Fatalf("watch list --fields error = %v", err)
		}
		var projectedWatch struct {
			Items      []map[string]any `json:"items"`
			NextCursor string           `json:"next_cursor"`
		}
		if err := json.Unmarshal([]byte(fieldsOut), &projectedWatch); err != nil {
			t.Fatalf("unmarshal projected watch list: %v\nraw: %s", err, fieldsOut)
		}
		if projectedWatch.NextCursor != "102" || len(projectedWatch.Items) != 2 || len(projectedWatch.Items[0]) != 2 || strings.Contains(fieldsOut, "description") {
			t.Fatalf("unexpected projected watch list output: %+v (raw: %s)", projectedWatch, fieldsOut)
		}

		_, rootConflict := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		if _, _, err := cmdtest.ExecuteCommand(rootConflict, "activity", "watch", "list", "alice", "--full", "--compact"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "--full conflicts with --compact") {
			t.Fatalf("expected --full/--compact conflict, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
		}
	})

	t.Run("watch list self returns page envelope and repo ID in text", func(t *testing.T) {
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v5/user/subscriptions" {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}
			return cmdtest.JSONResponse(http.StatusOK, `[{"id":301,"full_name":"gitee/self","description":"my sub"}]`), nil
		})

		_, rootText := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		textOut, _, err := cmdtest.ExecuteCommand(rootText, "activity", "watch", "list", "--page", "1", "--per-page", "1")
		if err != nil {
			t.Fatalf("watch list self text error = %v", err)
		}
		if !strings.Contains(textOut, "301\tgitee/self\tmy sub\n") {
			t.Fatalf("unexpected text output: %q", textOut)
		}

		_, rootJSON := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		jsonOut, _, err := cmdtest.ExecuteCommand(rootJSON, "activity", "watch", "list", "--page", "1", "--per-page", "1", "--json")
		if err != nil {
			t.Fatalf("watch list self --json error = %v", err)
		}
		var selfPage struct {
			Count    int  `json:"count"`
			Page     int  `json:"page"`
			PerPage  int  `json:"per_page"`
			HasMore  bool `json:"has_more"`
			NextPage int  `json:"next_page"`
		}
		if err := json.Unmarshal([]byte(jsonOut), &selfPage); err != nil {
			t.Fatalf("unmarshal self page envelope: %v\nraw: %s", err, jsonOut)
		}
		if selfPage.Count != 1 || selfPage.Page != 1 || selfPage.PerPage != 1 || !selfPage.HasMore || selfPage.NextPage != 2 {
			t.Fatalf("expected page envelope metadata: %+v (raw: %s)", selfPage, jsonOut)
		}
	})

	t.Run("events json returns cursor envelope summary and projection", func(t *testing.T) {
		const eventPayload = `[{
			"id": "55501",
			"type": "PushEvent",
			"created_at": "2026-01-10T00:00:00Z",
			"actor": {"id": 1, "login": "alice", "name": "Alice", "avatar_url": "https://gitee.com/avatar.png"},
			"repo": {"id": 9, "full_name": "gitee/demo", "url": "https://gitee.com/api/v5/repos/gitee/demo"},
			"payload": {"commits": [{"sha": "abcdef123456", "message": "Long commit payload omitted in summary"}]}
		}]`
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, eventPayload), nil
		})

		_, rootSummary := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		summaryOut, _, err := cmdtest.ExecuteCommand(rootSummary, "activity", "events", "--repo", "gitee/demo", "--per-page", "1", "--json")
		if err != nil {
			t.Fatalf("events --json error = %v", err)
		}

		_, rootFull := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		fullOut, _, err := cmdtest.ExecuteCommand(rootFull, "activity", "events", "--repo", "gitee/demo", "--per-page", "1", "--full", "--json")
		if err != nil {
			t.Fatalf("events --full --json error = %v", err)
		}

		if len(summaryOut) >= len(fullOut) {
			t.Fatalf("expected summary JSON (%d bytes) smaller than --full (%d bytes)", len(summaryOut), len(fullOut))
		}
		var evEnv struct {
			Count      int    `json:"count"`
			Limit      int    `json:"limit"`
			NextCursor string `json:"next_cursor"`
			HasMore    bool   `json:"has_more"`
		}
		if err := json.Unmarshal([]byte(summaryOut), &evEnv); err != nil {
			t.Fatalf("unmarshal events cursor envelope: %v\nraw: %s", err, summaryOut)
		}
		if evEnv.Count != 1 || evEnv.Limit != 1 || !evEnv.HasMore || evEnv.NextCursor != "55501" {
			t.Fatalf("expected cursor envelope metadata: %+v (raw: %s)", evEnv, summaryOut)
		}

		_, rootFields := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		fieldsOut, _, err := cmdtest.ExecuteCommand(rootFields, "activity", "events", "--repo", "gitee/demo", "--per-page", "1", "--fields", "id,type", "--json")
		if err != nil {
			t.Fatalf("events --fields error = %v", err)
		}
		var projectedEv struct {
			Items      []map[string]any `json:"items"`
			NextCursor string           `json:"next_cursor"`
		}
		if err := json.Unmarshal([]byte(fieldsOut), &projectedEv); err != nil {
			t.Fatalf("unmarshal projected events: %v\nraw: %s", err, fieldsOut)
		}
		if projectedEv.NextCursor != "55501" || len(projectedEv.Items) != 1 || len(projectedEv.Items[0]) != 2 || strings.Contains(fieldsOut, "created_at") {
			t.Fatalf("unexpected projected events output: %+v (raw: %s)", projectedEv, fieldsOut)
		}

		_, rootConflict := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		if _, _, err := cmdtest.ExecuteCommand(rootConflict, "activity", "events", "--repo", "gitee/demo", "--full", "--compact"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "--full conflicts with --compact") {
			t.Fatalf("expected --full/--compact conflict, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
		}
	})

	t.Run("default per-page 20 distinguishes terminal page from full page across events and watch list", func(t *testing.T) {
		buildEventsJSON := func(n int) string {
			var b strings.Builder
			b.WriteByte('[')
			for i := 1; i <= n; i++ {
				if i > 1 {
					b.WriteByte(',')
				}
				fmt.Fprintf(&b, `{"id":"%d","type":"PushEvent","created_at":"2026-01-01T00:00:00Z"}`, 1000+i)
			}
			b.WriteByte(']')
			return b.String()
		}
		buildReposJSON := func(n int) string {
			var b strings.Builder
			b.WriteByte('[')
			for i := 1; i <= n; i++ {
				if i > 1 {
					b.WriteByte(',')
				}
				fmt.Fprintf(&b, `{"id":%d,"full_name":"gitee/r%d","description":"d%d"}`, 2000+i, i, i)
			}
			b.WriteByte(']')
			return b.String()
		}

		t.Run("events_default_1_item_is_terminal", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if got := req.URL.Query().Get("limit"); got != "20" {
					t.Fatalf("expected default limit=20, got query %q", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, buildEventsJSON(1)), nil
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "activity", "events", "--repo", "gitee/demo", "--json")
			if err != nil {
				t.Fatalf("events error = %v", err)
			}
			var env struct {
				Count      int    `json:"count"`
				Limit      int    `json:"limit"`
				NextCursor string `json:"next_cursor"`
				HasMore    bool   `json:"has_more"`
			}
			if err := json.Unmarshal([]byte(stdout), &env); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if env.Count != 1 || env.Limit != 20 || env.HasMore || env.NextCursor != "" {
				t.Fatalf("expected terminal page (has_more=false, next_cursor=\"\"), got %+v", env)
			}
		})

		t.Run("events_default_20_items_has_more", func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
				if got := req.URL.Query().Get("limit"); got != "20" {
					t.Fatalf("expected default limit=20, got query %q", req.URL.RawQuery)
				}
				return cmdtest.JSONResponse(http.StatusOK, buildEventsJSON(20)), nil
			})
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
			stdout, _, err := cmdtest.ExecuteCommand(root, "activity", "events", "--repo", "gitee/demo", "--json")
			if err != nil {
				t.Fatalf("events error = %v", err)
			}
			var env struct {
				Count      int    `json:"count"`
				Limit      int    `json:"limit"`
				NextCursor string `json:"next_cursor"`
				HasMore    bool   `json:"has_more"`
			}
			if err := json.Unmarshal([]byte(stdout), &env); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if env.Count != 20 || env.Limit != 20 || !env.HasMore || env.NextCursor != "1020" {
				t.Fatalf("expected full page (has_more=true, next_cursor=1020), got %+v", env)
			}
		})

		t.Run("watch_list_user_default_1_vs_20_items", func(t *testing.T) {
			for _, tc := range []struct {
				name       string
				count      int
				wantMore   bool
				wantCursor string
			}{
				{name: "terminal_1", count: 1, wantMore: false, wantCursor: ""},
				{name: "full_20", count: 20, wantMore: true, wantCursor: "2020"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
						if got := req.URL.Query().Get("limit"); got != "20" {
							t.Fatalf("expected default limit=20, got query %q", req.URL.RawQuery)
						}
						return cmdtest.JSONResponse(http.StatusOK, buildReposJSON(tc.count)), nil
					})
					_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
					stdout, _, err := cmdtest.ExecuteCommand(root, "activity", "watch", "list", "alice", "--json")
					if err != nil {
						t.Fatalf("watch list user error = %v", err)
					}
					var env struct {
						Count      int    `json:"count"`
						Limit      int    `json:"limit"`
						NextCursor string `json:"next_cursor"`
						HasMore    bool   `json:"has_more"`
					}
					if err := json.Unmarshal([]byte(stdout), &env); err != nil {
						t.Fatalf("unmarshal: %v", err)
					}
					if env.Count != tc.count || env.Limit != 20 || env.HasMore != tc.wantMore || env.NextCursor != tc.wantCursor {
						t.Fatalf("got %+v, want count=%d has_more=%v next_cursor=%q", env, tc.count, tc.wantMore, tc.wantCursor)
					}
				})
			}
		})

		t.Run("watch_list_self_default_1_vs_20_items", func(t *testing.T) {
			for _, tc := range []struct {
				name     string
				count    int
				wantMore bool
				wantNext int
			}{
				{name: "terminal_1", count: 1, wantMore: false, wantNext: 0},
				{name: "full_20", count: 20, wantMore: true, wantNext: 2},
			} {
				t.Run(tc.name, func(t *testing.T) {
					cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
						q := req.URL.Query()
						if q.Get("page") != "1" || q.Get("per_page") != "20" {
							t.Fatalf("expected default page=1&per_page=20, got query %q", req.URL.RawQuery)
						}
						return cmdtest.JSONResponse(http.StatusOK, buildReposJSON(tc.count)), nil
					})
					_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
					stdout, _, err := cmdtest.ExecuteCommand(root, "activity", "watch", "list", "--json")
					if err != nil {
						t.Fatalf("watch list self error = %v", err)
					}
					var env struct {
						Count    int  `json:"count"`
						Page     int  `json:"page"`
						PerPage  int  `json:"per_page"`
						HasMore  bool `json:"has_more"`
						NextPage int  `json:"next_page"`
					}
					if err := json.Unmarshal([]byte(stdout), &env); err != nil {
						t.Fatalf("unmarshal: %v", err)
					}
					if env.Count != tc.count || env.Page != 1 || env.PerPage != 20 || env.HasMore != tc.wantMore || env.NextPage != tc.wantNext {
						t.Fatalf("got %+v, want count=%d has_more=%v next_page=%d", env, tc.count, tc.wantMore, tc.wantNext)
					}
				})
			}
		})
	})

	t.Run("activity preserves text with --fields handles big int64 toon and rejects invalid bounds", func(t *testing.T) {
		const bigWatchPayload = `[
			{"id":9007199254740993,"full_name":"gitee/one","description":"first"},
			{"id":9007199254740994,"full_name":"gitee/two"}
		]`
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, bigWatchPayload), nil
		})

		_, rootText := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		textOut, _, err := cmdtest.ExecuteCommand(rootText, "activity", "watch", "list", "alice", "--fields", "id")
		if err != nil {
			t.Fatalf("watch list text with --fields id error = %v", err)
		}
		if !strings.Contains(textOut, "9007199254740993\tgitee/one\tfirst\n") {
			t.Fatalf("expected full text row with --fields id, got:\n%s", textOut)
		}

		_, rootBigID := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		bigIDOut, _, err := cmdtest.ExecuteCommand(rootBigID, "activity", "watch", "list", "alice", "--fields", "id", "--json")
		if err != nil {
			t.Fatalf("watch list --fields id --json error = %v", err)
		}
		if !strings.Contains(bigIDOut, "9007199254740993") {
			t.Fatalf("expected exact int64 > 2^53, got:\n%s", bigIDOut)
		}

		_, rootToon := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		toonOut, _, err := cmdtest.ExecuteCommand(rootToon, "activity", "watch", "list", "alice", "--fields", "full_name,description", "--format", "toon")
		if err != nil {
			t.Fatalf("watch list --format toon error = %v (%s)", err, cmdtest.RenderCLIError(err))
		}
		if !strings.Contains(toonOut, "gitee/one") || !strings.Contains(toonOut, "null") {
			t.Fatalf("expected aligned TOON output, got:\n%s", toonOut)
		}

		// 验证 activity events 在 text 模式下传 --fields id 仍输出完整行
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			return cmdtest.JSONResponse(http.StatusOK, `[{"id":"55501","type":"PushEvent","created_at":"2026-01-10T00:00:00Z"}]`), nil
		})
		_, rootEvText := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
		evTextOut, _, err := cmdtest.ExecuteCommand(rootEvText, "activity", "events", "--repo", "gitee/demo", "--fields", "id")
		if err != nil {
			t.Fatalf("events text with --fields id error = %v", err)
		}
		if !strings.Contains(evTextOut, "55501\tPushEvent\t2026-01-10T00:00:00Z\n") {
			t.Fatalf("expected full events text row with --fields id, got:\n%s", evTextOut)
		}

		// 分页上界与负值零网络校验
		called := false
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			called = true
			return nil, nil
		})
		for _, tc := range []struct {
			args []string
			want string
		}{
			{args: []string{"activity", "events", "--repo", "gitee/demo", "--per-page", "101"}, want: "--per-page must not exceed 100"},
			{args: []string{"activity", "events", "--repo", "gitee/demo", "--prev-id", "-1"}, want: "--prev-id must be non-negative"},
			{args: []string{"activity", "watch", "list", "--page", "-1"}, want: "--page must be non-negative"},
			{args: []string{"activity", "watch", "list", "--per-page", "101"}, want: "--per-page must not exceed 100"},
			{args: []string{"activity", "watch", "list", "alice", "--per-page", "101"}, want: "--per-page must not exceed 100"},
			{args: []string{"activity", "watch", "list", "alice", "--prev-id", "-1"}, want: "--prev-id must be non-negative"},
		} {
			_, rootBad := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), watchGroups(t)...)
			_, _, err := cmdtest.ExecuteCommand(rootBad, tc.args...)
			if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, tc.want) {
				t.Fatalf("%v error = %q, want %q", tc.args, rendered, tc.want)
			}
		}
		if called {
			t.Fatal("pagination validation errors must not issue HTTP calls")
		}
	})
}
