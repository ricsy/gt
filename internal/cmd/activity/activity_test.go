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
	t.Setenv("GITEE_TOKEN", "test-token")
	t.Setenv("GT_HOST", "gitee.com")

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
			name:        "events rejects unsupported page flag",
			args:        []string{"activity", "events", "--repo", "gitee/demo", "--page", "2"},
			wantErrText: "unknown flag: --page",
		},
		{
			name:      "events maps prev-id and per-page to cursor query",
			args:      []string{"activity", "events", "--repo", "gitee/demo", "--prev-id", "42", "--per-page", "10"},
			wantPath:  "/api/v5/repos/gitee/demo/events",
			wantQuery: "limit=10&prev_id=42",
		},
		{
			name:      "watch list self uses page pagination",
			args:      []string{"activity", "watch", "list", "--page", "2", "--per-page", "10"},
			wantPath:  "/api/v5/user/subscriptions",
			wantQuery: "page=2&per_page=10",
		},
		{
			name:        "watch list self rejects prev-id",
			args:        []string{"activity", "watch", "list", "--prev-id", "99"},
			wantErrText: "--prev-id is only supported when listing another user's subscriptions",
		},
		{
			name:        "watch list self rejects negative prev-id",
			args:        []string{"activity", "watch", "list", "--prev-id", "-1"},
			wantErrText: "--prev-id is only supported when listing another user's subscriptions",
		},
		{
			name:        "watch list user rejects page",
			args:        []string{"activity", "watch", "list", "alice", "--page", "2"},
			wantErrText: "--page is not supported when listing another user's subscriptions",
		},
		{
			name:        "watch list user rejects negative page",
			args:        []string{"activity", "watch", "list", "alice", "--page", "-1"},
			wantErrText: "--page is not supported when listing another user's subscriptions",
		},
		{
			name:      "watch list user maps prev-id and per-page to cursor query",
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
