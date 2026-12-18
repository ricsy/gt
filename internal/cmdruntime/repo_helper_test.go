package cmdruntime

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

func setupRemoteResolveTest(t *testing.T, inside bool, remoteURL string, remoteErr error) string {
	t.Helper()
	originalHost := CommandHost
	originalInside := GitIsInsideWorkTree
	originalRemote := GitRemoteGetURL
	originalConfigDir := config.DefaultDir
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

func TestRepoHelperResolutionAndClientContract(t *testing.T) {
	t.Run("ResolveCommandHost follows flag > GT_HOST > default_host > DefaultHost [tc-003-11]", func(t *testing.T) {
		setupRemoteResolveTest(t, false, "", nil)
		t.Setenv("GT_HOST", "")

		if got := ResolveCommandHost(); got != config.DefaultHost {
			t.Fatalf("ResolveCommandHost(default) = %q, want %q", got, config.DefaultHost)
		}

		cfg := config.DefaultConfig()
		cfg.DefaultHost = "cfg.gitee.example.com"
		if err := config.SaveConfig(cfg); err != nil {
			t.Fatalf("SaveConfig() error = %v", err)
		}
		if got := ResolveCommandHost(); got != "cfg.gitee.example.com" {
			t.Fatalf("ResolveCommandHost(config) = %q, want cfg.gitee.example.com", got)
		}

		t.Setenv("GT_HOST", "env.gitee.example.com")
		if got := ResolveCommandHost(); got != "env.gitee.example.com" {
			t.Fatalf("ResolveCommandHost(env) = %q, want env.gitee.example.com", got)
		}

		CommandHost = "flag.gitee.example.com"
		if got := ResolveCommandHost(); got != "flag.gitee.example.com" {
			t.Fatalf("ResolveCommandHost(flag) = %q, want flag.gitee.example.com", got)
		}
	})

	t.Run("ResolveRepoFlag and ResolveRepo enforce precedence owner completion and format checks [tc-003-12]", func(t *testing.T) {
		setupRemoteResolveTest(t, true, "git@gitee.com:gitee/from-remote.git", nil)
		t.Setenv("GT_HOST", "")
		t.Setenv("GT_REPO_SCOPE_MODE", "")
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
		t.Setenv("GT_REPO", "gitee/from-env")

		owner, repoName, err := ResolveRepoFlag(context.Background(), "gitee/from-flag")
		if err != nil || owner != "gitee" || repoName != "from-flag" {
			t.Fatalf("ResolveRepoFlag(flag) = %s/%s, err=%v", owner, repoName, err)
		}

		owner, repoName, err = ResolveRepoFlag(context.Background(), "")
		if err != nil || owner != "gitee" || repoName != "from-env" {
			t.Fatalf("ResolveRepoFlag(env) = %s/%s, err=%v", owner, repoName, err)
		}

		t.Setenv("GT_REPO", "")
		cfg := config.DefaultConfig()
		cfg.DefaultOwner = "gitee"
		if err := config.SaveConfig(cfg); err != nil {
			t.Fatalf("SaveConfig() error = %v", err)
		}
		owner, repoName, err = ResolveRepo("demo-only")
		if err != nil || owner != "gitee" || repoName != "demo-only" {
			t.Fatalf("ResolveRepo(single-segment) = %s/%s, err=%v", owner, repoName, err)
		}

		for _, bad := range []string{"", "/repo", "owner/"} {
			if _, _, err := ResolveRepo(bad); err == nil {
				t.Fatalf("ResolveRepo(%q) error = nil, want format/required error", bad)
			}
		}

		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModeOrg)
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
		if _, _, err := ResolveRepo("alice/demo"); err == nil || !strings.Contains(err.Error(), "outside the active scope") {
			t.Fatalf("ResolveRepo(out-of-scope) = %v, want outside scope error", err)
		}
	})

	t.Run("GetClient and ResolveRepoClient require auth and return token-bound client [tc-003-13]", func(t *testing.T) {
		setupRemoteResolveTest(t, false, "", nil)
		t.Setenv("GT_HOST", "")
		t.Setenv("GITEE_TOKEN", "")
		t.Setenv("GT_REPO", "")
		t.Setenv("GT_REPO_SCOPE_MODE", "")
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
		_ = auth.Logout(config.DefaultHost)

		if _, err := GetClient(context.Background()); err == nil || !strings.Contains(err.Error(), "authentication required") {
			t.Fatalf("GetClient(unauthenticated) = %v, want authentication required", err)
		}

		t.Setenv("GITEE_TOKEN", "runtime-tok-99")
		owner, repoName, client, err := ResolveRepoClient(context.Background(), "gitee/demo")
		if err != nil {
			t.Fatalf("ResolveRepoClient() error = %v", err)
		}
		if owner != "gitee" || repoName != "demo" || client.Token() != "runtime-tok-99" {
			t.Fatalf("ResolveRepoClient() = %s/%s token=%q", owner, repoName, client.Token())
		}
	})
}

func TestResolveCommandHostStrictFailClosedAndValidation(t *testing.T) {
	setupRemoteResolveTest(t, false, "", nil)
	t.Setenv("GT_HOST", "")
	t.Setenv("GT_REPO", "")
	t.Setenv("GITEE_TOKEN", "runtime-tok-fail-closed")

	// 损坏的 config.yml 必须 fail-closed，绝不回落到公网 gitee.com
	if err := os.WriteFile(config.File(), []byte("default_host: [corrupt\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(corrupt config) error = %v", err)
	}
	if host, err := ResolveCommandHostStrict(); err == nil {
		t.Fatalf("ResolveCommandHostStrict(corrupt config) = %q, want error", host)
	}
	if _, err := GetClient(context.Background()); err == nil || strings.Contains(err.Error(), "authentication required") {
		t.Fatalf("GetClient(corrupt config) error = %v, want config load error", err)
	}
	if _, _, err := ResolveRepoFlag(context.Background(), ""); err == nil {
		t.Fatal("ResolveRepoFlag(corrupt config) error = nil, want config load error")
	}

	// 显式非法 --host / GT_HOST 被 ValidateHost 拒绝
	t.Setenv("GT_HOST", "https://gitee.com")
	if _, err := ResolveCommandHostStrict(); err == nil {
		t.Fatal("ResolveCommandHostStrict(GT_HOST with scheme) error = nil, want error")
	}
	t.Setenv("GT_HOST", "")
	CommandHost = "gitee.com/evil"
	if _, err := ResolveCommandHostStrict(); err == nil {
		t.Fatal("ResolveCommandHostStrict(CommandHost with path) error = nil, want error")
	}

	// 合法值通过
	CommandHost = "gitee.example.com:8443"
	got, err := ResolveCommandHostStrict()
	if err != nil || got != "gitee.example.com:8443" {
		t.Fatalf("ResolveCommandHostStrict(valid) = (%q, %v), want (gitee.example.com:8443, nil)", got, err)
	}
}

func TestResolveRepoRejectsInvalidSegments(t *testing.T) {
	setupRemoteResolveTest(t, false, "", nil)
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")

	badInputs := []string{
		"../repo",
		"owner/..",
		"owner/foo..bar",
		"owner/repo?x=1",
		"owner/repo#frag",
		"owner/my repo",
		" owner/repo",
		"owner/repo ",
		"owner/repo\n",
		"owner/repo\r",
		"owner/repo\x00",
		"owner/sub/repo",
		"owner/sub\\repo",
	}
	for _, bad := range badInputs {
		if owner, repo, err := ResolveRepo(bad); err == nil {
			t.Errorf("ResolveRepo(%q) = (%q, %q, nil), want error", bad, owner, repo)
		}
	}
}
