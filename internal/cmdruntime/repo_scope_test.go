package cmdruntime

import (
	"strings"
	"testing"

	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

func setupRepoScopeTestEnv(t *testing.T) {
	t.Helper()
	originalHost := CommandHost
	originalConfigDir := config.DefaultDir
	CommandHost = ""
	t.Setenv("GT_HOST", "")
	t.Setenv("GITEE_TOKEN", "")
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")

	tmpDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return tmpDir })
	t.Cleanup(func() {
		CommandHost = originalHost
		_ = auth.Logout(config.DefaultHost)
		config.SetConfigDirFunc(originalConfigDir)
	})
}

func TestRepoScopeContract(t *testing.T) {
	t.Run("LoadRepoScope merges config and env overrides with personal clearing namespace [tc-003-5]", func(t *testing.T) {
		setupRepoScopeTestEnv(t)

		cfg := config.DefaultConfig()
		cfg.RepoScopeMode = RepoScopeModeOrg
		cfg.RepoScopeNamespace = "gitee"
		if err := config.SaveConfig(cfg); err != nil {
			t.Fatalf("SaveConfig() error = %v", err)
		}

		fromCfg, err := LoadRepoScope()
		if err != nil {
			t.Fatalf("LoadRepoScope(config) error = %v", err)
		}
		if fromCfg.Mode != RepoScopeModeOrg || fromCfg.Namespace != "gitee" {
			t.Fatalf("LoadRepoScope(config) = %+v, want org/gitee", fromCfg)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModePersonal)
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "ignored-ns")
		fromEnv, err := LoadRepoScope()
		if err != nil {
			t.Fatalf("LoadRepoScope(env personal) error = %v", err)
		}
		if fromEnv.Mode != RepoScopeModePersonal || fromEnv.Namespace != "" {
			t.Fatalf("LoadRepoScope(env personal) = %+v, want personal with empty namespace", fromEnv)
		}
	})

	t.Run("LoadRepoScope rejects org without namespace and invalid modes [tc-003-6]", func(t *testing.T) {
		setupRepoScopeTestEnv(t)

		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModeOrg)
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
		if _, err := LoadRepoScope(); err == nil || !strings.Contains(err.Error(), "GT_REPO_SCOPE_NAMESPACE") {
			t.Fatalf("LoadRepoScope(env org missing ns) = %v, want GT_REPO_SCOPE_NAMESPACE error", err)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", "team")
		if _, err := LoadRepoScope(); err == nil || !strings.Contains(err.Error(), "invalid repo scope mode") {
			t.Fatalf("LoadRepoScope(env invalid mode) = %v, want invalid mode error", err)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", "")
		cfg := config.DefaultConfig()
		cfg.RepoScopeMode = RepoScopeModeOrg
		cfg.RepoScopeNamespace = ""
		if err := config.SaveConfig(cfg); err != nil {
			t.Fatalf("SaveConfig() error = %v", err)
		}
		if _, err := LoadRepoScope(); err == nil || !strings.Contains(err.Error(), "repo_scope_namespace") {
			t.Fatalf("LoadRepoScope(cfg org missing ns) = %v, want repo_scope_namespace error", err)
		}
	})

	t.Run("ResolvePersonalRepoOwner ResolveScopedRepoOwner and ResolveDefaultRepoOwner follow precedence [tc-003-7]", func(t *testing.T) {
		setupRepoScopeTestEnv(t)

		cfg := config.DefaultConfig()
		cfg.DefaultOwner = "fallback-owner"
		if err := config.SaveConfig(cfg); err != nil {
			t.Fatalf("SaveConfig() error = %v", err)
		}

		ownerNone, err := ResolveDefaultRepoOwner()
		if err != nil || ownerNone != "fallback-owner" {
			t.Fatalf("ResolveDefaultRepoOwner(none) = %q, err = %v, want fallback-owner", ownerNone, err)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModePersonal)
		if _, err := ResolvePersonalRepoOwner(); err == nil {
			t.Fatal("ResolvePersonalRepoOwner() without login error = nil, want non-nil")
		}

		if err := auth.Login(config.DefaultHost, "tok-empty-user", "   "); err != nil {
			t.Fatalf("Login(empty user) error = %v", err)
		}
		if _, err := ResolvePersonalRepoOwner(); err == nil || !strings.Contains(err.Error(), "authenticated user is empty") {
			t.Fatalf("ResolvePersonalRepoOwner(empty user) = %v, want empty user error", err)
		}

		if err := auth.Login(config.DefaultHost, "tok-alice", "alice"); err != nil {
			t.Fatalf("Login(alice) error = %v", err)
		}
		scopedPersonal, err := ResolveDefaultRepoOwner()
		if err != nil || scopedPersonal != "alice" {
			t.Fatalf("ResolveDefaultRepoOwner(personal) = %q, err = %v, want alice", scopedPersonal, err)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModeOrg)
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
		scopedOrg, err := ResolveScopedRepoOwner()
		if err != nil || scopedOrg != "gitee" {
			t.Fatalf("ResolveScopedRepoOwner(org) = %q, err = %v, want gitee", scopedOrg, err)
		}
	})

	t.Run("EnforceRepoScopeOwner blocks out-of-scope owners and allows active scope [tc-003-8]", func(t *testing.T) {
		setupRepoScopeTestEnv(t)
		if err := auth.Login(config.DefaultHost, "tok-alice", "alice"); err != nil {
			t.Fatalf("Login() error = %v", err)
		}

		if err := EnforceRepoScopeOwner("anyone"); err != nil {
			t.Fatalf("EnforceRepoScopeOwner(none) error = %v", err)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModePersonal)
		if err := EnforceRepoScopeOwner("alice"); err != nil {
			t.Fatalf("EnforceRepoScopeOwner(personal, alice) error = %v", err)
		}
		if err := EnforceRepoScopeOwner(""); err != nil {
			t.Fatalf("EnforceRepoScopeOwner(personal, empty) error = %v", err)
		}
		if err := EnforceRepoScopeOwner("bob"); err == nil || !strings.Contains(err.Error(), "outside the active scope") {
			t.Fatalf("EnforceRepoScopeOwner(personal, bob) = %v, want outside scope error", err)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModeOrg)
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
		if err := EnforceRepoScopeOwner("gitee"); err != nil {
			t.Fatalf("EnforceRepoScopeOwner(org, gitee) error = %v", err)
		}
		if err := EnforceRepoScopeOwner("alice"); err == nil || !strings.Contains(err.Error(), "outside the active scope") {
			t.Fatalf("EnforceRepoScopeOwner(org, alice) = %v, want outside scope error", err)
		}
	})

	t.Run("ResolveRepoCreateNamespace enforces personal and org create boundaries [tc-003-9]", func(t *testing.T) {
		setupRepoScopeTestEnv(t)
		if err := auth.Login(config.DefaultHost, "tok-alice", "alice"); err != nil {
			t.Fatalf("Login() error = %v", err)
		}

		nsNone, err := ResolveRepoCreateNamespace("  gitee  ")
		if err != nil || nsNone != "gitee" {
			t.Fatalf("ResolveRepoCreateNamespace(none) = %q, err = %v, want gitee", nsNone, err)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModePersonal)
		nsPersonalEmpty, err := ResolveRepoCreateNamespace("")
		if err != nil || nsPersonalEmpty != "" {
			t.Fatalf("ResolveRepoCreateNamespace(personal, empty) = %q, err = %v", nsPersonalEmpty, err)
		}
		nsPersonalSame, err := ResolveRepoCreateNamespace("alice")
		if err != nil || nsPersonalSame != "alice" {
			t.Fatalf("ResolveRepoCreateNamespace(personal, alice) = %q, err = %v", nsPersonalSame, err)
		}
		if _, err := ResolveRepoCreateNamespace("gitee"); err == nil || !strings.Contains(err.Error(), "outside the active scope") {
			t.Fatalf("ResolveRepoCreateNamespace(personal, gitee) = %v, want outside scope error", err)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", RepoScopeModeOrg)
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
		nsOrgDefault, err := ResolveRepoCreateNamespace("")
		if err != nil || nsOrgDefault != "gitee" {
			t.Fatalf("ResolveRepoCreateNamespace(org, empty) = %q, err = %v, want gitee", nsOrgDefault, err)
		}
		if _, err := ResolveRepoCreateNamespace("alice"); err == nil || !strings.Contains(err.Error(), "outside the active scope") {
			t.Fatalf("ResolveRepoCreateNamespace(org, alice) = %v, want outside scope error", err)
		}
	})

	t.Run("DescribeRepoScope formats none personal and org descriptors [tc-003-10]", func(t *testing.T) {
		if got := DescribeRepoScope(RepoScope{}); got != "none" {
			t.Fatalf("DescribeRepoScope(none) = %q, want none", got)
		}
		if got := DescribeRepoScope(RepoScope{Mode: RepoScopeModePersonal}); got != "personal" {
			t.Fatalf("DescribeRepoScope(personal) = %q, want personal", got)
		}
		if got := DescribeRepoScope(RepoScope{Mode: RepoScopeModeOrg, Namespace: "gitee"}); got != "org:gitee" {
			t.Fatalf("DescribeRepoScope(org) = %q, want org:gitee", got)
		}
	})
}
