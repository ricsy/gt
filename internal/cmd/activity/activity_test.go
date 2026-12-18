package activity

import (
	"bytes"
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
	cmdtest.AssertFlagsExist(t, eventsCmd, "repo", "org", "public", "received", "network", "per-page", "prev-id")
	if eventsCmd.Flags().Lookup("page") != nil {
		t.Fatal("expected activity events command not to declare --page flag")
	}

	watchListCmd := cmdtest.FindSubcommand(t, root, "activity", "watch", "list")
	cmdtest.AssertFlagsExist(t, watchListCmd, "page", "per-page", "prev-id")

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
