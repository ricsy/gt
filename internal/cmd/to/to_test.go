package to

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
	"github.com/ricsy/gt/pkg/config"
)

func TestResolveToTargetURLFallsBackToGitRemote(t *testing.T) {
	originalCommandHost := cmdruntime.CommandHost
	originalInsideWorkTree := cmdruntime.GitIsInsideWorkTree
	originalRemoteGetURL := cmdruntime.GitRemoteGetURL
	originalConfigDirFunc := config.ConfigDirImpl
	cmdruntime.CommandHost = ""
	t.Cleanup(func() {
		cmdruntime.CommandHost = originalCommandHost
		cmdruntime.GitIsInsideWorkTree = originalInsideWorkTree
		cmdruntime.GitRemoteGetURL = originalRemoteGetURL
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	tmpDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return tmpDir })

	cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) { return true, nil }
	cmdruntime.GitRemoteGetURL = func(_ context.Context, name string) (string, error) {
		return "https://gitee.com/gitee/demo-repo.git", nil
	}

	got, err := resolveToTargetURL(context.Background(), "", false)
	if err != nil {
		t.Fatalf("resolveToTargetURL() returned error: %v", err)
	}
	if got != "https://gitee.com/gitee/demo-repo" {
		t.Fatalf("resolveToTargetURL() = %q, want %q", got, "https://gitee.com/gitee/demo-repo")
	}
}

func TestResolveToTargetURLSupportsExplicitRepoAndNamespace(t *testing.T) {
	gotRepo, err := resolveToTargetURL(context.Background(), "gitee/demo-repo", false)
	if err != nil || gotRepo != "https://gitee.com/gitee/demo-repo" {
		t.Fatalf("explicit repo = %q, err = %v", gotRepo, err)
	}
	gotNS, err := resolveToTargetURL(context.Background(), "gitee", false)
	if err != nil || gotNS != "https://gitee.com/gitee" {
		t.Fatalf("namespace = %q, err = %v", gotNS, err)
	}
}

func TestResolveToTargetURLRepoMode(t *testing.T) {
	originalResolveCurrentUser := resolveCurrentUser
	originalCommandHost := cmdruntime.CommandHost
	cmdruntime.CommandHost = ""
	t.Cleanup(func() {
		resolveCurrentUser = originalResolveCurrentUser
		cmdruntime.CommandHost = originalCommandHost
	})

	resolveCurrentUser = func(host string) (string, error) { return "demo-user", nil }
	got, err := resolveToTargetURL(context.Background(), "demo-repo", true)
	if err != nil || got != "https://gitee.com/demo-user/demo-repo" {
		t.Fatalf("repo mode = %q, err = %v", got, err)
	}

	resolveCurrentUser = func(host string) (string, error) { return "", errors.New("not logged in") }
	if _, err := resolveToTargetURL(context.Background(), "demo-repo", true); err == nil {
		t.Fatal("expected error when repo mode cannot resolve current user")
	}
}

func TestToCommandOpensResolvedURLAndValidates(t *testing.T) {
	originalOpenBrowserURL := openBrowserURL
	originalResolveCurrentUser := resolveCurrentUser
	originalVerifyToRepoExists := verifyToRepoExists
	originalVerifyToNamespaceExists := verifyToNamespaceExists
	t.Cleanup(func() {
		openBrowserURL = originalOpenBrowserURL
		resolveCurrentUser = originalResolveCurrentUser
		verifyToRepoExists = originalVerifyToRepoExists
		verifyToNamespaceExists = originalVerifyToNamespaceExists
	})

	var openedURL string
	openBrowserURL = func(targetURL string) error {
		openedURL = targetURL
		return nil
	}
	resolveCurrentUser = func(host string) (string, error) { return "demo-user", nil }
	verifyToRepoExists = func(_ context.Context, owner, repo string) error { return nil }
	verifyToNamespaceExists = func(_ context.Context, namespace string) error { return nil }

	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"to", "-r", "demo-repo"})
	if err := root.Execute(); err != nil {
		t.Fatalf("gt to -r demo-repo error = %v", err)
	}
	if openedURL != "https://gitee.com/demo-user/demo-repo" {
		t.Fatalf("openedURL = %q, want https://gitee.com/demo-user/demo-repo", openedURL)
	}

	resolveCurrentUser = func(host string) (string, error) { return "", errors.New("not logged in") }
	_, rootNS := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
	rootNS.SetOut(new(bytes.Buffer))
	rootNS.SetArgs([]string{"to", "gitee"})
	if err := rootNS.Execute(); err != nil {
		t.Fatalf("gt to gitee error = %v", err)
	}
	if openedURL != "https://gitee.com/gitee" {
		t.Fatalf("openedURL = %q, want https://gitee.com/gitee", openedURL)
	}

	calledOpen := false
	openBrowserURL = func(targetURL string) error {
		calledOpen = true
		return nil
	}
	verifyToRepoExists = func(_ context.Context, owner, repo string) error {
		return fmt.Errorf("repository not found: %s/%s", owner, repo)
	}
	_, rootErr := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
	rootErr.SetOut(new(bytes.Buffer))
	rootErr.SetArgs([]string{"to", "gitee/missing-repo"})
	err := rootErr.Execute()
	if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "repository not found: gitee/missing-repo") {
		t.Fatalf("expected missing repository error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
	}
	if calledOpen {
		t.Fatal("expected browser not to open for missing repository")
	}

	verifyToNamespaceExists = func(_ context.Context, namespace string) error {
		return fmt.Errorf("namespace not found: %s", namespace)
	}
	_, rootNSErr := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
	rootNSErr.SetOut(new(bytes.Buffer))
	rootNSErr.SetArgs([]string{"to", "missing-namespace"})
	err = rootNSErr.Execute()
	if err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "namespace not found: missing-namespace") {
		t.Fatalf("expected missing namespace error, got %q (raw: %v)", cmdtest.RenderCLIError(err), err)
	}
	if calledOpen {
		t.Fatal("expected browser not to open for missing namespace")
	}
}

func TestToCommandSupportsRepoFlagShorthand(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
	toNode := cmdtest.FindSubcommand(t, root, "to")
	flag := toNode.Flags().Lookup("repo")
	if flag == nil || flag.Shorthand != "r" {
		t.Fatalf("expected to --repo (-r) flag, got %v", flag)
	}
}
