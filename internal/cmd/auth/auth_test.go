package auth

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
	pkgauth "github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

func buildAuthTestRoot(t *testing.T) (*bytes.Buffer, func(args ...string) error) {
	t.Helper()
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"auth"},
		Short:   "Manage git authentication",
		RunHelp: true,
	})
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	return buf, func(args ...string) error {
		root.SetArgs(args)
		return root.Execute()
	}
}

func setupAuthTestConfigDir(t *testing.T) {
	t.Helper()
	originalConfigDirFunc := config.DefaultDir
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() { config.SetConfigDirFunc(originalConfigDirFunc) })
}

func loginTestAuth(t *testing.T) {
	t.Helper()
	setupAuthTestConfigDir(t)
	if err := pkgauth.Login("gitee.com", "test-token", "test-user"); err != nil {
		t.Fatalf("auth.Login() returned error: %v", err)
	}
	t.Cleanup(func() { _ = pkgauth.Logout("gitee.com") })
}

func TestAuthSubcommandsAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"auth"},
		Short:   "Manage git authentication",
		RunHelp: true,
	})
	authNode := cmdtest.FindSubcommand(t, root, "auth")
	expected := map[string][]string{
		"login":  {"host", "token", "username"},
		"logout": {"host", "cleanup-git"},
		"status": {"host"},
		"token":  {"host", "show"},
		"setup":  {"host", "overwrite"},
		"doctor": {"host"},
	}
	if len(authNode.Commands()) != len(expected) {
		t.Fatalf("auth subcommand count = %d, want %d", len(authNode.Commands()), len(expected))
	}
	for name, flags := range expected {
		sub := cmdtest.FindSubcommand(t, root, "auth", name)
		cmdtest.AssertFlagsExist(t, sub, flags...)
	}
}

func TestAuthCmdHelpExecution(t *testing.T) {
	for _, sub := range []string{"login", "logout", "status", "token", "setup", "doctor"} {
		t.Run(sub, func(t *testing.T) {
			buf, run := buildAuthTestRoot(t)
			if err := run("auth", sub, "--help"); err != nil {
				t.Fatalf("auth %s --help error = %v", sub, err)
			}
			if buf.Len() == 0 {
				t.Fatalf("expected non-empty help output for auth %s", sub)
			}
		})
	}
}

func TestMaskToken(t *testing.T) {
	if got := cmdruntime.MaskToken("abcd"); got != "****" {
		t.Fatalf("MaskToken(short) = %s, want ****", got)
	}
	if got := cmdruntime.MaskToken("abcdef1234"); got != "ab******34" {
		t.Fatalf("MaskToken(long) = %s, want ab******34", got)
	}
}

func TestSetupCmdStoresGitCredential(t *testing.T) {
	loginTestAuth(t)

	originalApprove := cmdruntime.GitCredentialApprove
	t.Cleanup(func() { cmdruntime.GitCredentialApprove = originalApprove })

	called := false
	cmdruntime.GitCredentialApprove = func(_ context.Context, host, username, token string) error {
		called = true
		if host != "gitee.com" || username != "test-user" || token != "test-token" {
			t.Fatalf("unexpected approve args: %q %q %q", host, username, token)
		}
		return nil
	}

	_, run := buildAuthTestRoot(t)
	if err := run("auth", "setup"); err != nil {
		t.Fatalf("auth setup returned error: %v", err)
	}
	if !called {
		t.Fatal("GitCredentialApprove was not called")
	}
}

func TestSetupCmdRequiresStoredAuth(t *testing.T) {
	setupAuthTestConfigDir(t)

	if err := pkgauth.Logout("gitee.com"); err != nil {
		t.Fatalf("auth.Logout() returned error: %v", err)
	}

	_, run := buildAuthTestRoot(t)
	if err := run("auth", "setup"); err == nil {
		t.Fatal("auth setup error = nil, want non-nil without stored auth")
	}
}

func TestDoctorCmdPassesWhenStoredAuthAndGitCredentialExist(t *testing.T) {
	loginTestAuth(t)

	originalFill := cmdruntime.GitCredentialFill
	originalHelper := cmdruntime.GitCredentialHelperGet
	t.Cleanup(func() {
		cmdruntime.GitCredentialFill = originalFill
		cmdruntime.GitCredentialHelperGet = originalHelper
	})

	cmdruntime.GitCredentialHelperGet = func(context.Context) (string, error) { return "manager", nil }
	cmdruntime.GitCredentialFill = func(_ context.Context, host string) (config.HostAuth, error) {
		return config.HostAuth{Token: "test-token", User: "test-user"}, nil
	}

	buf, run := buildAuthTestRoot(t)
	if err := run("auth", "doctor"); err != nil {
		t.Fatalf("auth doctor returned error: %v", err)
	}
	if !strings.Contains(buf.String(), "Doctor: OK") {
		t.Fatalf("expected Doctor: OK in output, got: %s", buf.String())
	}
}

func TestDoctorCmdFailsWhenGitCredentialMissing(t *testing.T) {
	loginTestAuth(t)

	originalFill := cmdruntime.GitCredentialFill
	originalHelper := cmdruntime.GitCredentialHelperGet
	t.Cleanup(func() {
		cmdruntime.GitCredentialFill = originalFill
		cmdruntime.GitCredentialHelperGet = originalHelper
	})

	cmdruntime.GitCredentialHelperGet = func(context.Context) (string, error) { return "manager", nil }
	cmdruntime.GitCredentialFill = func(_ context.Context, host string) (config.HostAuth, error) {
		return config.HostAuth{}, errors.New("missing credential")
	}

	_, run := buildAuthTestRoot(t)
	if err := run("auth", "doctor"); err == nil {
		t.Fatal("auth doctor error = nil, want non-nil when git credential lookup fails")
	}
}

func TestSetupCmdOverwriteClearsExistingGitCredentials(t *testing.T) {
	loginTestAuth(t)

	originalApprove := cmdruntime.GitCredentialApprove
	originalReject := cmdruntime.GitCredentialReject
	originalTargets := cmdruntime.GitCredentialTargetsList
	originalDelete := cmdruntime.GitCredentialTargetDelete
	t.Cleanup(func() {
		cmdruntime.GitCredentialApprove = originalApprove
		cmdruntime.GitCredentialReject = originalReject
		cmdruntime.GitCredentialTargetsList = originalTargets
		cmdruntime.GitCredentialTargetDelete = originalDelete
	})

	var rejected, deleted []string
	var approved bool
	cmdruntime.GitCredentialReject = func(_ context.Context, host, username string) error {
		rejected = append(rejected, host+":"+username)
		return nil
	}
	cmdruntime.GitCredentialTargetsList = func(_ context.Context, host string) ([]cmdruntime.CredentialTarget, error) {
		return []cmdruntime.CredentialTarget{{Target: "git:https://test-user@gitee.com"}}, nil
	}
	cmdruntime.GitCredentialTargetDelete = func(_ context.Context, target string) error {
		deleted = append(deleted, target)
		return nil
	}
	cmdruntime.GitCredentialApprove = func(_ context.Context, host, username, token string) error {
		approved = true
		return nil
	}

	_, run := buildAuthTestRoot(t)
	if err := run("auth", "setup", "--overwrite"); err != nil {
		t.Fatalf("auth setup --overwrite returned error: %v", err)
	}
	if len(rejected) != 2 || len(deleted) != 1 || !approved {
		t.Fatalf("unexpected calls: rejected=%d deleted=%d approved=%v", len(rejected), len(deleted), approved)
	}
}

func TestDoctorCmdJSONOutputsStructuredReport(t *testing.T) {
	loginTestAuth(t)

	originalFill := cmdruntime.GitCredentialFill
	originalHelper := cmdruntime.GitCredentialHelperGet
	originalInside := cmdruntime.GitIsInsideWorkTree
	t.Cleanup(func() {
		cmdruntime.GitCredentialFill = originalFill
		cmdruntime.GitCredentialHelperGet = originalHelper
		cmdruntime.GitIsInsideWorkTree = originalInside
	})

	cmdruntime.GitCredentialHelperGet = func(context.Context) (string, error) { return "manager", nil }
	cmdruntime.GitCredentialFill = func(_ context.Context, host string) (config.HostAuth, error) {
		return config.HostAuth{Token: "test-token", User: "test-user"}, nil
	}
	cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) { return false, nil }

	buf, run := buildAuthTestRoot(t)
	if err := run("auth", "doctor", "--json"); err != nil {
		t.Fatalf("auth doctor --json returned error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"ready_for_https_git":true`) || !strings.Contains(output, `"host":"gitee.com"`) {
		t.Fatalf("unexpected doctor JSON output: %s", output)
	}
	if strings.Contains(output, "test-token") {
		t.Fatalf("doctor JSON output must not expose raw token: %s", output)
	}

	failBuf, failRun := buildAuthTestRoot(t)
	err := failRun("auth", "doctor", "--host", "missing.example.com", "--format", "json")
	if err == nil {
		t.Fatal("expected error for missing host")
	}
	if !strings.Contains(failBuf.String(), `"host":"missing.example.com"`) {
		t.Fatalf("expected structured JSON on doctor failure, got: %s", failBuf.String())
	}

	_, conflictRun := buildAuthTestRoot(t)
	if err := conflictRun("auth", "doctor", "--json", "--format", "toon"); err == nil {
		t.Fatal("expected error when combining --json and --format toon")
	}
}

func TestLoginCmdReadsTokenFromStdin(t *testing.T) {
	setupAuthTestConfigDir(t)
	t.Cleanup(func() { _ = pkgauth.Logout("gitee.com") })

	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"auth"},
		Short:   "Manage git authentication",
		RunHelp: true,
	})
	outBuf := new(bytes.Buffer)
	root.SetIn(strings.NewReader("stdin-secret-token\n"))
	root.SetOut(outBuf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"auth", "login", "--host", "gitee.com", "--username", "stdin-user"})

	if err := root.Execute(); err != nil {
		t.Fatalf("auth login via stdin error = %v", err)
	}
	if !strings.Contains(outBuf.String(), "Logged in to gitee.com") {
		t.Fatalf("unexpected auth login output: %s", outBuf.String())
	}

	stored, err := pkgauth.GetAuth("gitee.com")
	if err != nil {
		t.Fatalf("pkgauth.GetAuth() error = %v", err)
	}
	if stored.Token != "stdin-secret-token" || stored.User != "stdin-user" {
		t.Fatalf("stored auth = %+v, want user=stdin-user token=stdin-secret-token", stored)
	}
}

func TestDoctorCmdPropagatesCancellationWithoutMisleadingHint(t *testing.T) {
	loginTestAuth(t)

	originalHelper := cmdruntime.GitCredentialHelperGet
	originalFill := cmdruntime.GitCredentialFill
	t.Cleanup(func() {
		cmdruntime.GitCredentialHelperGet = originalHelper
		cmdruntime.GitCredentialFill = originalFill
	})

	fillCalled := false
	cmdruntime.GitCredentialHelperGet = func(context.Context) (string, error) {
		return "", context.Canceled
	}
	cmdruntime.GitCredentialFill = func(context.Context, string) (config.HostAuth, error) {
		fillCalled = true
		return config.HostAuth{}, nil
	}

	_, run := buildAuthTestRoot(t)
	err := run("auth", "doctor")
	if err == nil {
		t.Fatal("auth doctor error = nil, want context.Canceled")
	}
	if fillCalled {
		t.Fatal("auth doctor should short-circuit before calling GitCredentialFill on cancellation")
	}
	rendered := cmdtest.RenderCLIError(err)
	if !strings.Contains(rendered, context.Canceled.Error()) {
		t.Fatalf("auth doctor error = %q, want context canceled", rendered)
	}
	if strings.Contains(rendered, "gt auth setup") {
		t.Fatalf("auth doctor should not emit credential setup hint on cancellation: %q", rendered)
	}
}

func TestAuthCommandContract(t *testing.T) {
	t.Run("auth token masks by default and reveals with --show [tc-001-5]", func(t *testing.T) {
		t.Setenv("GITEE_TOKEN", "")
		setupAuthTestConfigDir(t)
		if err := pkgauth.Login("gitee.com", "secret123456", "alice"); err != nil {
			t.Fatalf("Login() error = %v", err)
		}
		t.Cleanup(func() { _ = pkgauth.Logout("gitee.com") })

		buf, run := buildAuthTestRoot(t)
		if err := run("auth", "token"); err != nil {
			t.Fatalf("auth token error = %v", err)
		}
		masked := strings.TrimSpace(buf.String())
		if masked != "se********56" || strings.Contains(masked, "secret123456") {
			t.Fatalf("auth token masked = %q, want se********56", masked)
		}

		bufJSON, runJSON := buildAuthTestRoot(t)
		if err := runJSON("auth", "token", "--json"); err != nil {
			t.Fatalf("auth token --json error = %v", err)
		}
		if !strings.Contains(bufJSON.String(), `"token":"se********56"`) || strings.Contains(bufJSON.String(), "secret123456") {
			t.Fatalf("auth token --json leaked or mismatched: %s", bufJSON.String())
		}

		bufShow, runShow := buildAuthTestRoot(t)
		if err := runShow("auth", "token", "--show"); err != nil {
			t.Fatalf("auth token --show error = %v", err)
		}
		if strings.TrimSpace(bufShow.String()) != "secret123456" {
			t.Fatalf("auth token --show = %q, want secret123456", bufShow.String())
		}

		if got := cmdruntime.MaskToken(""); got != "" {
			t.Fatalf("MaskToken(\"\") = %q, want empty", got)
		}
		if got := cmdruntime.MaskToken("abcd"); got != "****" {
			t.Fatalf("MaskToken(\"abcd\") = %q, want ****", got)
		}
	})

	t.Run("auth status reports logged-in and logged-out states in text and json [tc-001-6]", func(t *testing.T) {
		t.Setenv("GITEE_TOKEN", "")
		setupAuthTestConfigDir(t)
		_ = pkgauth.Logout("gitee.com")

		outOff, runOff := buildAuthTestRoot(t)
		if err := runOff("auth", "status"); err != nil {
			t.Fatalf("auth status (logged out) error = %v", err)
		}
		if !strings.Contains(outOff.String(), "Not logged in to gitee.com") {
			t.Fatalf("unexpected logged-out text: %s", outOff.String())
		}

		outOffJSON, runOffJSON := buildAuthTestRoot(t)
		if err := runOffJSON("auth", "status", "--json"); err != nil {
			t.Fatalf("auth status --json (logged out) error = %v", err)
		}
		if !strings.Contains(outOffJSON.String(), `"logged_in":false`) {
			t.Fatalf("unexpected logged-out JSON: %s", outOffJSON.String())
		}

		if err := pkgauth.Login("gitee.com", "tok-status-99", "alice"); err != nil {
			t.Fatalf("Login() error = %v", err)
		}
		t.Cleanup(func() { _ = pkgauth.Logout("gitee.com") })

		outOn, runOn := buildAuthTestRoot(t)
		if err := runOn("auth", "status"); err != nil {
			t.Fatalf("auth status (logged in) error = %v", err)
		}
		if !strings.Contains(outOn.String(), "Logged in to gitee.com as alice") {
			t.Fatalf("unexpected logged-in text: %s", outOn.String())
		}

		outOnJSON, runOnJSON := buildAuthTestRoot(t)
		if err := runOnJSON("auth", "status", "--json"); err != nil {
			t.Fatalf("auth status --json (logged in) error = %v", err)
		}
		if !strings.Contains(outOnJSON.String(), `"logged_in":true`) || !strings.Contains(outOnJSON.String(), `"user":"alice"`) {
			t.Fatalf("unexpected logged-in JSON: %s", outOnJSON.String())
		}
	})

	t.Run("auth logout and empty token rejection behave safely without host leakage [tc-001-7]", func(t *testing.T) {
		t.Setenv("GITEE_TOKEN", "")
		setupAuthTestConfigDir(t)
		_ = pkgauth.Logout("gitee.com")

		_, runMissing := buildAuthTestRoot(t)
		if err := runMissing("auth", "logout"); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "not logged in to gitee.com") {
			t.Fatalf("auth logout when not logged in = %v, want not logged in error", err)
		}

		if err := pkgauth.Login("gitee.com", "tok-logout-123", "alice"); err != nil {
			t.Fatalf("Login() error = %v", err)
		}
		bufOut, runOut := buildAuthTestRoot(t)
		if err := runOut("auth", "logout"); err != nil {
			t.Fatalf("auth logout error = %v", err)
		}
		if !strings.Contains(bufOut.String(), "Logged out from gitee.com") {
			t.Fatalf("unexpected auth logout output: %s", bufOut.String())
		}
		if pkgauth.IsLoggedIn("gitee.com") {
			t.Fatal("expected gitee.com to be logged out")
		}

		_, runEmptyFlag := buildAuthTestRoot(t)
		if err := runEmptyFlag("auth", "login", "--token", "   "); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "token cannot be empty") {
			t.Fatalf("auth login whitespace token = %v, want token cannot be empty", err)
		}

		_, rootStdin := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
			Path:    []string{"auth"},
			Short:   "Manage git authentication",
			RunHelp: true,
		})
		rootStdin.SetIn(strings.NewReader("   \n"))
		rootStdin.SetOut(new(bytes.Buffer))
		rootStdin.SetErr(new(bytes.Buffer))
		rootStdin.SetArgs([]string{"auth", "login"})
		if err := rootStdin.Execute(); err == nil || !strings.Contains(cmdtest.RenderCLIError(err), "token cannot be empty") {
			t.Fatalf("auth login empty stdin = %v, want token cannot be empty", err)
		}
	})

	t.Run("auth doctor masks stored and git tokens in structured output [tc-001-8]", func(t *testing.T) {
		t.Setenv("GITEE_TOKEN", "")
		setupAuthTestConfigDir(t)
		if err := pkgauth.Login("gitee.com", "super-secret-token-99", "alice"); err != nil {
			t.Fatalf("Login() error = %v", err)
		}
		t.Cleanup(func() { _ = pkgauth.Logout("gitee.com") })

		originalHelper := cmdruntime.GitCredentialHelperGet
		originalTargets := cmdruntime.GitCredentialTargetsList
		originalFill := cmdruntime.GitCredentialFill
		originalInside := cmdruntime.GitIsInsideWorkTree
		t.Cleanup(func() {
			cmdruntime.GitCredentialHelperGet = originalHelper
			cmdruntime.GitCredentialTargetsList = originalTargets
			cmdruntime.GitCredentialFill = originalFill
			cmdruntime.GitIsInsideWorkTree = originalInside
		})

		cmdruntime.GitCredentialHelperGet = func(context.Context) (string, error) { return "manager", nil }
		cmdruntime.GitCredentialTargetsList = func(context.Context, string) ([]cmdruntime.CredentialTarget, error) { return nil, nil }
		cmdruntime.GitCredentialFill = func(context.Context, string) (config.HostAuth, error) {
			return config.HostAuth{Token: "git-secret-token-88", User: "alice"}, nil
		}
		cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) { return false, nil }

		buf, run := buildAuthTestRoot(t)
		if err := run("auth", "doctor", "--json"); err != nil {
			t.Fatalf("auth doctor --json error = %v", err)
		}
		output := buf.String()
		if strings.Contains(output, "super-secret-token-99") || strings.Contains(output, "git-secret-token-88") {
			t.Fatalf("doctor --json leaked raw token: %s", output)
		}
		if !strings.Contains(output, "su*****************99") || !strings.Contains(output, "gi***************88") {
			t.Fatalf("doctor --json missing expected masked tokens: %s", output)
		}
	})
}
