package cmdruntime

import (
	"context"
	"errors"
	"testing"

	"github.com/ricsy/gt/pkg/config"
)

func setupRemoteResolveTest(t *testing.T, inside bool, remoteURL string, remoteErr error) string {
	t.Helper()
	originalHost := CommandHost
	originalInside := GitIsInsideWorkTree
	originalRemote := GitRemoteGetURL
	originalConfigDir := config.ConfigDirImpl
	CommandHost = ""
	t.Cleanup(func() {
		CommandHost = originalHost
		GitIsInsideWorkTree = originalInside
		GitRemoteGetURL = originalRemote
		config.SetConfigDirFunc(originalConfigDir)
	})

	tmpDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return tmpDir })
	GitIsInsideWorkTree = func(context.Context) (bool, error) { return inside, nil }
	GitRemoteGetURL = func(context.Context, string) (string, error) { return remoteURL, remoteErr }
	return tmpDir
}

func TestParseRepoFromRemoteURL(t *testing.T) {
	testCases := []struct {
		name         string
		remoteURL    string
		expectedHost string
		want         string
	}{
		{
			name:         "https origin on configured host",
			remoteURL:    "https://gitee.com/gitee/demo-repo.git",
			expectedHost: "gitee.com",
			want:         "gitee/demo-repo",
		},
		{
			name:         "ssh origin on configured host",
			remoteURL:    "git@gitee.com:gitee/demo-repo.git",
			expectedHost: "gitee.com",
			want:         "gitee/demo-repo",
		},
		{
			name:         "remote on different host is ignored",
			remoteURL:    "https://github.com/gitee/demo-repo.git",
			expectedHost: "gitee.com",
			want:         "",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := ParseRepoFromRemoteURL(testCase.remoteURL, testCase.expectedHost)
			if err != nil {
				t.Fatalf("ParseRepoFromRemoteURL() returned error: %v", err)
			}
			if got != testCase.want {
				t.Fatalf("ParseRepoFromRemoteURL() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestResolveRepoFlagFallsBackToGitRemote(t *testing.T) {
	setupRemoteResolveTest(t, true, "https://gitee.com/gitee/demo-repo.git", nil)

	owner, repoName, err := ResolveRepoFlag(context.Background(), "")
	if err != nil {
		t.Fatalf("ResolveRepoFlag() returned error: %v", err)
	}
	if owner != "gitee" || repoName != "demo-repo" {
		t.Fatalf("ResolveRepoFlag() = %s/%s, want gitee/demo-repo", owner, repoName)
	}
}

func TestResolveRepoFlagPrefersGitRemoteOverDefaultRepo(t *testing.T) {
	setupRemoteResolveTest(t, true, "https://gitee.com/gitee/demo-repo.git", nil)

	cfg := config.DefaultConfig()
	cfg.DefaultRepo = "gitee/default-repo"
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig() returned error: %v", err)
	}

	owner, repoName, err := ResolveRepoFlag(context.Background(), "")
	if err != nil {
		t.Fatalf("ResolveRepoFlag() returned error: %v", err)
	}
	if owner != "gitee" || repoName != "demo-repo" {
		t.Fatalf("ResolveRepoFlag() = %s/%s, want gitee/demo-repo", owner, repoName)
	}
}

func TestResolveRepoFlagIgnoresNonGiteeRemoteAndLookupErrors(t *testing.T) {
	setupRemoteResolveTest(t, true, "https://github.com/gitee/demo-repo.git", nil)
	if _, _, err := ResolveRepoFlag(context.Background(), ""); err == nil {
		t.Fatal("expected error for non-gitee remote")
	}

	setupRemoteResolveTest(t, true, "", errors.New("missing origin"))
	if _, _, err := ResolveRepoFlag(context.Background(), ""); err == nil {
		t.Fatal("expected error when origin lookup fails")
	}
}

func TestResolveRepoFromGitRemotePropagatesCancellation(t *testing.T) {
	setupRemoteResolveTest(t, true, "https://gitee.com/gitee/demo-repo.git", nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := ResolveRepoFromGitRemote(ctx, "gitee.com"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ResolveRepoFromGitRemote(canceled) error = %v, want context.Canceled", err)
	}
}
