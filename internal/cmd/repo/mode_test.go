package repo

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

func TestResolveRepoSupportsBareNameWithOrgScope(t *testing.T) {
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	originalConfigDirFunc := config.DefaultDir
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	cfg := config.DefaultConfig()
	cfg.RepoScopeMode = cmdruntime.RepoScopeModeOrg
	cfg.RepoScopeNamespace = "gitee"
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig() returned error: %v", err)
	}

	owner, repoName, err := cmdruntime.ResolveRepo("demo-repo")
	if err != nil {
		t.Fatalf("ResolveRepo() returned error: %v", err)
	}
	if owner != "gitee" || repoName != "demo-repo" {
		t.Fatalf("ResolveRepo() = %s/%s, want gitee/demo-repo", owner, repoName)
	}
}

func TestResolveRepoRejectsOwnerOutsideOrgScope(t *testing.T) {
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	originalConfigDirFunc := config.DefaultDir
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	cfg := config.DefaultConfig()
	cfg.RepoScopeMode = cmdruntime.RepoScopeModeOrg
	cfg.RepoScopeNamespace = "gitee"
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig() returned error: %v", err)
	}

	if _, _, err := cmdruntime.ResolveRepo("someone/demo-repo"); err == nil {
		t.Fatal("ResolveRepo() error = nil, want non-nil when owner is outside org scope")
	}
}

func TestBuildCreateRepoOptionsUsesOrgScopeNamespace(t *testing.T) {
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	originalConfigDirFunc := config.DefaultDir
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	cfg := config.DefaultConfig()
	cfg.RepoScopeMode = cmdruntime.RepoScopeModeOrg
	cfg.RepoScopeNamespace = "gitee"
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig() returned error: %v", err)
	}

	opts, err := buildCreateRepoOptionsFromInput(defaultRepoCreateInput("demo-repo"))
	if err != nil {
		t.Fatalf("buildCreateRepoOptionsFromInput() returned error: %v", err)
	}
	if opts.Namespace != "gitee" {
		t.Fatalf("opts.Namespace = %q, want %q", opts.Namespace, "gitee")
	}
}

func TestBuildCreateRepoOptionsRejectsNamespaceOutsidePersonalScope(t *testing.T) {
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	originalConfigDirFunc := config.DefaultDir
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	if err := auth.Login("gitee.com", "test-token", "test-user"); err != nil {
		t.Fatalf("auth.Login() returned error: %v", err)
	}
	t.Cleanup(func() {
		_ = auth.Logout("gitee.com")
	})

	cfg := config.DefaultConfig()
	cfg.RepoScopeMode = cmdruntime.RepoScopeModePersonal
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig() returned error: %v", err)
	}

	input := defaultRepoCreateInput("demo-repo")
	input.Namespace = "gitee"
	if _, err := buildCreateRepoOptionsFromInput(input); err == nil {
		t.Fatal("buildCreateRepoOptionsFromInput() error = nil, want non-nil for namespace outside personal scope")
	}
}

func TestResolveRepoUsesEnvScopeOverride(t *testing.T) {
	t.Setenv("GT_REPO_SCOPE_MODE", cmdruntime.RepoScopeModeOrg)
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")

	owner, repoName, err := cmdruntime.ResolveRepo("traceops")
	if err != nil {
		t.Fatalf("ResolveRepo() returned error: %v", err)
	}
	if owner != "gitee" || repoName != "traceops" {
		t.Fatalf("ResolveRepo() = %s/%s, want gitee/traceops", owner, repoName)
	}
}

func TestRepoModeSurfaceCommands(t *testing.T) {
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	originalConfigDirFunc := config.DefaultDir
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))

	runAndCheck := func(args []string, want string) {
		t.Helper()
		buf.Reset()
		root.SetArgs(args)
		if err := root.Execute(); err != nil {
			t.Fatalf("%v returned error: %v", args, err)
		}
		if strings.TrimSpace(buf.String()) != want {
			t.Fatalf("%v output = %q, want %q", args, strings.TrimSpace(buf.String()), want)
		}
	}

	runAndCheck([]string{"repo", "mode", "show"}, "Repo scope mode: none")
	runAndCheck([]string{"repo", "mode", "personal"}, "Repo scope mode: personal")
	runAndCheck([]string{"repo", "mode", "org", "gitee"}, "Repo scope mode: org:gitee")
	runAndCheck([]string{"repo", "mode", "show"}, "Repo scope mode: org:gitee")
	runAndCheck([]string{"repo", "mode", "clear"}, "Repo scope mode: none")
}
