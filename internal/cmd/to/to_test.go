package to

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
	"github.com/ricsy/gt/pkg/config"
)

func TestResolveToTargetURLFallsBackToGitRemote(t *testing.T) {
	t.Setenv("GT_HOST", "")
	t.Setenv("GT_REPO", "")
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	originalCommandHost := cmdruntime.CommandHost
	originalInsideWorkTree := cmdruntime.GitIsInsideWorkTree
	originalRemoteGetURL := cmdruntime.GitRemoteGetURL
	originalConfigDirFunc := config.DefaultDir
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
	cmdtest.IsolateConfigDir(t)
	t.Setenv("GT_HOST", "")
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	originalCommandHost := cmdruntime.CommandHost
	cmdruntime.CommandHost = ""
	t.Cleanup(func() { cmdruntime.CommandHost = originalCommandHost })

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
	cmdtest.IsolateConfigDir(t)
	t.Setenv("GT_HOST", "")
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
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
	cmdtest.IsolateConfigDir(t)
	t.Setenv("GT_HOST", "")
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	originalCommandHost := cmdruntime.CommandHost
	cmdruntime.CommandHost = ""
	originalOpenBrowserURL := openBrowserURL
	originalResolveCurrentUser := resolveCurrentUser
	originalVerifyToRepoExists := verifyToRepoExists
	originalVerifyToNamespaceExists := verifyToNamespaceExists
	t.Cleanup(func() {
		cmdruntime.CommandHost = originalCommandHost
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

func TestToCommandHTTPVerificationContract(t *testing.T) {
	t.Run("to verifies repository via HTTP and supports --dry-run without browser launch [tc-003-14]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		t.Setenv("GT_REPO_SCOPE_MODE", "")
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")

		originalOpen := openBrowserURL
		t.Cleanup(func() { openBrowserURL = originalOpen })

		var opened string
		openBrowserURL = func(targetURL string) error {
			opened = targetURL
			return nil
		}

		var requestedPath string
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			requestedPath = req.URL.Path
			return cmdtest.JSONResponse(http.StatusOK, `{"full_name":"gitee/demo-repo"}`), nil
		})

		_, rootDry := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		outDry, _, err := cmdtest.ExecuteCommand(rootDry, "to", "gitee/demo-repo", "--dry-run")
		if err != nil {
			t.Fatalf("to --dry-run error = %v", err)
		}
		if !strings.Contains(outDry, "Open gitee/demo-repo in the browser") || requestedPath != "" || opened != "" {
			t.Fatalf("unexpected dry-run behavior: out=%q req=%q opened=%q", outDry, requestedPath, opened)
		}

		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		out, _, err := cmdtest.ExecuteCommand(root, "to", "gitee/demo-repo")
		if err != nil {
			t.Fatalf("to gitee/demo-repo error = %v", err)
		}
		if requestedPath != "/api/v5/repos/gitee/demo-repo" {
			t.Fatalf("requestedPath = %q, want /api/v5/repos/gitee/demo-repo", requestedPath)
		}
		if opened != "https://gitee.com/gitee/demo-repo" || !strings.Contains(out, "Opened: https://gitee.com/gitee/demo-repo") {
			t.Fatalf("unexpected open result: opened=%q out=%q", opened, out)
		}
	})

	t.Run("to rejects 404 repo 404 namespace and out-of-scope target without opening browser [tc-003-15]", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		t.Setenv("GT_REPO_SCOPE_MODE", "")
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")

		originalOpen := openBrowserURL
		t.Cleanup(func() { openBrowserURL = originalOpen })

		browserOpened := false
		openBrowserURL = func(string) error {
			browserOpened = true
			return nil
		}

		var paths []string
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			paths = append(paths, req.URL.Path)
			return cmdtest.JSONResponse(http.StatusNotFound, `{"message":"404 Not Found"}`), nil
		})

		_, rootRepo := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		if _, _, err := cmdtest.ExecuteCommand(rootRepo, "to", "gitee/missing"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "repository not found: gitee/missing") {
			t.Fatalf("to missing repo error = %v, want repository not found", err)
		}

		paths = nil
		_, rootNS := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		if _, _, err := cmdtest.ExecuteCommand(rootNS, "to", "missing-ns"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "namespace not found: missing-ns") {
			t.Fatalf("to missing namespace error = %v, want namespace not found", err)
		}
		if len(paths) != 2 || paths[0] != "/api/v5/users/missing-ns" || paths[1] != "/api/v5/orgs/missing-ns" {
			t.Fatalf("expected user then org lookup for missing-ns, got %v", paths)
		}

		t.Setenv("GT_REPO_SCOPE_MODE", cmdruntime.RepoScopeModeOrg)
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")
		_, rootScope := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		if _, _, err := cmdtest.ExecuteCommand(rootScope, "to", "alice/other-repo"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "outside the active scope") {
			t.Fatalf("to out-of-scope error = %v, want outside active scope", err)
		}

		if browserOpened {
			t.Fatal("browser must not be opened on validation or scope errors")
		}
	})

	t.Run("to uses auth token for private repo verification and falls back to anonymous when logged out", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)

		var gotAuthHeaders []string
		cmdtest.StubCommandHTTPClient(t, func(req *http.Request) (*http.Response, error) {
			gotAuthHeaders = append(gotAuthHeaders, req.Header.Get("Authorization"))
			return cmdtest.JSONResponse(http.StatusOK, `{"full_name":"gitee/private-repo"}`), nil
		})

		if err := verifyToRepoExists(context.Background(), "gitee", "private-repo"); err != nil {
			t.Fatalf("verifyToRepoExists(authenticated) error = %v", err)
		}
		if len(gotAuthHeaders) != 1 || gotAuthHeaders[0] != "token test-token" {
			t.Fatalf("expected Authorization token header, got %v", gotAuthHeaders)
		}

		t.Setenv("GITEE_TOKEN", "")
		gotAuthHeaders = nil
		if err := verifyToNamespaceExists(context.Background(), "gitee"); err != nil {
			t.Fatalf("verifyToNamespaceExists(anonymous) error = %v", err)
		}
		if len(gotAuthHeaders) != 1 || gotAuthHeaders[0] != "" {
			t.Fatalf("expected anonymous request without Authorization header, got %v", gotAuthHeaders)
		}
	})

	t.Run("to -r enforces active org repo scope", func(t *testing.T) {
		cmdtest.IsolateConfigDir(t)
		t.Setenv("GT_REPO_SCOPE_MODE", cmdruntime.RepoScopeModeOrg)
		t.Setenv("GT_REPO_SCOPE_NAMESPACE", "gitee")

		originalResolveCurrentUser := resolveCurrentUser
		originalOpen := openBrowserURL
		t.Cleanup(func() {
			resolveCurrentUser = originalResolveCurrentUser
			openBrowserURL = originalOpen
		})

		browserOpened := false
		openBrowserURL = func(string) error {
			browserOpened = true
			return nil
		}
		resolveCurrentUser = func(string) (string, error) { return "alice", nil }

		_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
		_, _, err := cmdtest.ExecuteCommand(root, "to", "-r", "demo-repo")
		if rendered := cmdtest.RenderCLIError(err); err == nil || !strings.Contains(rendered, "outside the active scope") {
			t.Fatalf("to -r under org scope error = %q (raw: %v), want outside the active scope", rendered, err)
		}
		if browserOpened {
			t.Fatal("browser must not open when to -r violates repo scope")
		}
	})
}
