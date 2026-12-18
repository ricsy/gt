package auth

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
	pkgauth "github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

func buildAuthTestRoot(t *testing.T) (*bytes.Buffer, func(args ...string) error) {
	t.Helper()
	originalHost := cmdruntime.CommandHost
	cmdruntime.CommandHost = ""
	t.Cleanup(func() { cmdruntime.CommandHost = originalHost })

	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"auth"},
		Short:   "Manage git authentication",
		RunHelp: true,
	})
	root.PersistentFlags().StringVar(&cmdruntime.CommandHost, "host", "", "Git host (defaults to configured host or gitee.com)")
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
	originalHost := cmdruntime.CommandHost
	cmdruntime.CommandHost = ""
	t.Cleanup(func() { cmdruntime.CommandHost = originalHost })

	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"auth"},
		Short:   "Manage git authentication",
		RunHelp: true,
	})
	root.PersistentFlags().StringVar(&cmdruntime.CommandHost, "host", "", "Git host (defaults to configured host or gitee.com)")

	authNode := cmdtest.FindSubcommand(t, root, "auth")
	expected := map[string][]string{
		"login":  {"token", "username"},
		"logout": {"cleanup-git"},
		"status": {},
		"token":  {"show"},
		"setup":  {"overwrite"},
		"doctor": {},
	}
	if len(authNode.Commands()) != len(expected) {
		t.Fatalf("auth subcommand count = %d, want %d", len(authNode.Commands()), len(expected))
	}
	for name, flags := range expected {
		sub := cmdtest.FindSubcommand(t, root, "auth", name)
		cmdtest.AssertFlagsExist(t, sub, flags...)
		if sub.LocalFlags().Lookup("host") != nil {
			t.Errorf("auth %s must not declare a duplicate local --host flag", name)
		}
		if sub.InheritedFlags().Lookup("host") == nil {
			t.Errorf("auth %s must inherit global --host flag", name)
		}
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
			if got := strings.Count(buf.String(), "--host"); got != 1 {
				t.Fatalf("auth %s --help contains --host %d times, want 1:\n%s", sub, got, buf.String())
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

	originalHost := cmdruntime.CommandHost
	cmdruntime.CommandHost = ""
	t.Cleanup(func() { cmdruntime.CommandHost = originalHost })

	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"auth"},
		Short:   "Manage git authentication",
		RunHelp: true,
	})
	root.PersistentFlags().StringVar(&cmdruntime.CommandHost, "host", "", "Git host (defaults to configured host or gitee.com)")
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

func TestAuthLoginDryRunDoesNotBlockOnEmptyStdin(t *testing.T) {
	setupAuthTestConfigDir(t)
	t.Setenv("GT_HOST", "enterprise.gitee.test")

	pr, pw := io.Pipe()
	defer func() {
		_ = pw.Close()
		_ = pr.Close()
	}()

	originalHost := cmdruntime.CommandHost
	cmdruntime.CommandHost = ""
	t.Cleanup(func() { cmdruntime.CommandHost = originalHost })

	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), cobraadapter.Group{
		Path:    []string{"auth"},
		Short:   "Manage git authentication",
		RunHelp: true,
	})
	root.PersistentFlags().StringVar(&cmdruntime.CommandHost, "host", "", "Git host (defaults to configured host or gitee.com)")
	outBuf := new(bytes.Buffer)
	root.SetIn(pr)
	root.SetOut(outBuf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"auth", "login", "--dry-run"})

	done := make(chan error, 1)
	go func() {
		done <- root.Execute()
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("auth login --dry-run error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("auth login --dry-run blocked waiting on stdin")
	}

	if !strings.Contains(outBuf.String(), "Store authentication credentials for enterprise.gitee.test") {
		t.Fatalf("unexpected dry-run output: %q", outBuf.String())
	}
}

func TestAuthStatusSupportsGiteeTokenAndGTHost(t *testing.T) {
	setupAuthTestConfigDir(t)
	t.Setenv("GT_HOST", "git.example.com")
	t.Setenv("GITEE_TOKEN", "env-token-123456")

	bufText, runText := buildAuthTestRoot(t)
	if err := runText("auth", "status"); err != nil {
		t.Fatalf("auth status with GITEE_TOKEN error = %v", err)
	}
	if !strings.Contains(bufText.String(), "Logged in to git.example.com") || !strings.Contains(bufText.String(), "source: env") {
		t.Fatalf("unexpected env status text: %q", bufText.String())
	}

	bufJSON, runJSON := buildAuthTestRoot(t)
	if err := runJSON("auth", "status", "--json"); err != nil {
		t.Fatalf("auth status --json with GITEE_TOKEN error = %v", err)
	}
	if !strings.Contains(bufJSON.String(), `"host":"git.example.com"`) || !strings.Contains(bufJSON.String(), `"logged_in":true`) || !strings.Contains(bufJSON.String(), `"source":"env"`) {
		t.Fatalf("unexpected env status JSON: %s", bufJSON.String())
	}

	t.Setenv("GITEE_TOKEN", "")
	if err := pkgauth.Login("git.example.com", "stored-token-123", "bob"); err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	t.Cleanup(func() { _ = pkgauth.Logout("git.example.com") })

	bufStoredText, runStoredText := buildAuthTestRoot(t)
	if err := runStoredText("auth", "status"); err != nil {
		t.Fatalf("auth status stored error = %v", err)
	}
	if !strings.Contains(bufStoredText.String(), "Logged in to git.example.com as bob (source: stored)") {
		t.Fatalf("unexpected stored status text: %q", bufStoredText.String())
	}

	bufStoredJSON, runStoredJSON := buildAuthTestRoot(t)
	if err := runStoredJSON("auth", "status", "--json"); err != nil {
		t.Fatalf("auth status --json stored error = %v", err)
	}
	if !strings.Contains(bufStoredJSON.String(), `"source":"stored"`) || !strings.Contains(bufStoredJSON.String(), `"user":"bob"`) {
		t.Fatalf("unexpected stored status JSON: %s", bufStoredJSON.String())
	}
}

func TestAuthCommandsFailClosedOnCorruptConfigAndHosts(t *testing.T) {
	t.Run("corrupt_config_blocks_all_auth_commands", func(t *testing.T) {
		setupAuthTestConfigDir(t)
		t.Setenv("GT_HOST", "")
		t.Setenv("GITEE_TOKEN", "")
		if err := os.WriteFile(config.File(), []byte("default_host: [broken\n"), 0o600); err != nil {
			t.Fatalf("WriteFile(corrupt config) error = %v", err)
		}

		for _, args := range [][]string{
			{"auth", "status"},
			{"auth", "token"},
			{"auth", "doctor"},
			{"auth", "login", "--token", "tok", "--dry-run"},
			{"auth", "logout", "--dry-run"},
			{"auth", "setup", "--dry-run"},
		} {
			_, run := buildAuthTestRoot(t)
			if err := run(args...); err == nil {
				t.Fatalf("args %v succeeded despite corrupt config.yml", args)
			}
		}
	})

	t.Run("corrupt_hosts_surfaces_error_in_auth_status", func(t *testing.T) {
		setupAuthTestConfigDir(t)
		t.Setenv("GT_HOST", "gitee.com")
		t.Setenv("GITEE_TOKEN", "")
		if err := os.WriteFile(config.HostsFile(), []byte("broken: [yaml\n"), 0o600); err != nil {
			t.Fatalf("WriteFile(corrupt hosts) error = %v", err)
		}

		_, run := buildAuthTestRoot(t)
		if err := run("auth", "status"); err == nil {
			t.Fatal("auth status returned nil despite corrupt hosts.yml")
		}
	})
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
