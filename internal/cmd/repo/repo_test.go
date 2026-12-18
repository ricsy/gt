package repo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

func repoTestGroups() []cobraadapter.Group {
	return []cobraadapter.Group{
		{Path: []string{"repo"}, Short: "Manage repositories", RunHelp: true},
		{Path: []string{"repo", "branch"}, Short: "Manage repository branches", RunHelp: true},
		{Path: []string{"repo", "collaborator"}, Short: "Manage repository collaborators", RunHelp: true},
		{Path: []string{"repo", "fork"}, Short: "Manage repository forks", RunHelp: true},
		{Path: []string{"repo", "mode"}, Short: "Manage repository namespace scope mode", RunHelp: true},
	}
}

func defaultRepoCreateInput(name string) repoCreateInput {
	return repoCreateInput{
		Name:         name,
		Private:      true,
		HasIssues:    true,
		HasWiki:      true,
		CanComment:   true,
		CloneURLMode: cloneURLModeHTTPS,
	}
}

func TestRepoSurfaceCommandsAndFlags(t *testing.T) {
	frozen, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
	if got := len(frozen.CLICommands()); got != 22 {
		t.Fatalf("repo surface command count = %d, want 22", got)
	}

	expected := []struct {
		path  []string
		flags []string
	}{
		{path: []string{"repo", "list"}, flags: []string{"owner", "limit"}},
		{path: []string{"repo", "view"}},
		{path: []string{"repo", "create"}, flags: []string{
			"name", "description", "homepage", "private", "public",
			"has-issues", "has-wiki", "can-comment", "auto-init",
			"gitignore-template", "license-template", "path", "namespace", "clone-url-mode",
		}},
		{path: []string{"repo", "delete"}, flags: []string{"yes"}},
		{path: []string{"repo", "bootstrap"}, flags: []string{
			"name", "description", "homepage", "private", "public",
			"has-issues", "has-wiki", "can-comment", "auto-init",
			"gitignore-template", "license-template", "path", "namespace", "clone-url-mode",
			"remote-name", "push",
		}},
		{path: []string{"repo", "clone"}},
		{path: []string{"repo", "branch", "list"}, flags: []string{"repo", "sort", "direction", "page", "per-page"}},
		{path: []string{"repo", "branch", "view"}, flags: []string{"repo"}},
		{path: []string{"repo", "branch", "create"}, flags: []string{"repo", "refs"}},
		{path: []string{"repo", "branch", "protect"}, flags: []string{"repo"}},
		{path: []string{"repo", "branch", "unprotect"}, flags: []string{"repo"}},
		{path: []string{"repo", "collaborator", "list"}, flags: []string{"repo"}},
		{path: []string{"repo", "collaborator", "view"}, flags: []string{"repo"}},
		{path: []string{"repo", "collaborator", "perm"}, flags: []string{"repo"}},
		{path: []string{"repo", "collaborator", "add"}, flags: []string{"repo", "permission"}},
		{path: []string{"repo", "collaborator", "remove"}, flags: []string{"repo"}},
		{path: []string{"repo", "fork", "list"}, flags: []string{"repo", "sort", "page", "per-page"}},
		{path: []string{"repo", "fork", "create"}, flags: []string{"repo"}},
		{path: []string{"repo", "mode", "show"}},
		{path: []string{"repo", "mode", "personal"}},
		{path: []string{"repo", "mode", "org"}},
		{path: []string{"repo", "mode", "clear"}},
	}

	for _, tc := range expected {
		sub := cmdtest.FindSubcommand(t, root, tc.path...)
		cmdtest.AssertFlagsExist(t, sub, tc.flags...)
	}

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"repo", "create", "--name", "demo", "--dry-run"})
	if err := root.Execute(); err != nil {
		t.Fatalf("repo create --dry-run error = %v", err)
	}
	if !strings.Contains(buf.String(), "Create repository demo") {
		t.Fatalf("unexpected repo create dry-run output: %s", buf.String())
	}
}

func TestBuildAuthenticatedCloneURL(t *testing.T) {
	const host = "gitee.com"
	originalConfigDirFunc := config.ConfigDirImpl
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	err := auth.Login(host, "test-token", "test-user")
	if err != nil {
		t.Fatalf("auth.Login() returned error: %v", err)
	}
	t.Cleanup(func() {
		_ = auth.Logout(host)
	})

	got, err := buildAuthenticatedCloneURL(host, "https://gitee.com/owner/repo.git")
	if err != nil {
		t.Fatalf("buildAuthenticatedCloneURL() returned error: %v", err)
	}

	if !strings.Contains(got, "https://test-user:test-token@gitee.com/owner/repo.git") {
		t.Fatalf("buildAuthenticatedCloneURL() = %q, want credentials embedded", got)
	}
}

func TestBuildAuthenticatedCloneURLWithoutStoredUser(t *testing.T) {
	originalConfigDirFunc := config.ConfigDirImpl
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	got, err := buildAuthenticatedCloneURL("gitee.com", "https://gitee.com/owner/repo.git")
	if err == nil {
		t.Fatalf("buildAuthenticatedCloneURL() error = nil, want non-nil, got URL %q", got)
	}
}

func newRepository(owner, name, httpsURL, sshURL string) *api.Repository {
	repo := &api.Repository{
		Name:     name,
		CloneURL: httpsURL,
		SSHURL:   sshURL,
	}
	repo.Owner.Login = owner
	return repo
}

func TestBuildCreateRepoOptionsRejectsPublicVisibility(t *testing.T) {
	input := defaultRepoCreateInput("demo")
	input.Description = "public repo"
	input.Public = true
	input.PublicProvided = true

	_, err := buildCreateRepoOptionsFromInput(input)
	if err == nil {
		t.Fatal("buildCreateRepoOptionsFromInput() error = nil, want non-nil for --public")
	}
}

func TestBuildCreateRepoOptionsRejectsPrivateFalse(t *testing.T) {
	input := defaultRepoCreateInput("demo")
	input.Private = false
	input.PrivateProvided = true

	_, err := buildCreateRepoOptionsFromInput(input)
	if err == nil {
		t.Fatal("buildCreateRepoOptionsFromInput() error = nil, want non-nil for --private=false")
	}
}

func TestBuildCreateRepoOptionsDefaultsMatchPersonalRepoAPI(t *testing.T) {
	input := defaultRepoCreateInput("demo")

	opts, err := buildCreateRepoOptionsFromInput(input)
	if err != nil {
		t.Fatalf("buildCreateRepoOptionsFromInput() returned error: %v", err)
	}

	if !opts.Private {
		t.Fatalf("opts.Private = %v, want true", opts.Private)
	}
	if opts.AutoInit {
		t.Fatalf("opts.AutoInit = %v, want false", opts.AutoInit)
	}
	if opts.HasIssues != nil || opts.HasWiki != nil || opts.CanComment != nil {
		t.Fatal("optional capability fields should stay nil when related flags are not changed")
	}
}

func TestBuildCreateRepoOptionsMapsAllSupportedPersonalFlags(t *testing.T) {
	input := repoCreateInput{
		Name:                      "demo",
		Description:               "desc",
		Homepage:                  "https://example.com",
		Private:                   true,
		HasIssues:                 false,
		HasIssuesProvided:         true,
		HasWiki:                   false,
		HasWikiProvided:           true,
		CanComment:                false,
		CanCommentProvided:        true,
		AutoInit:                  true,
		GitignoreTemplate:         "Go",
		GitignoreTemplateProvided: true,
		LicenseTemplate:           "MIT",
		LicenseTemplateProvided:   true,
		Namespace:                 "gitee",
		Path:                      "traceops-cli",
	}

	opts, err := buildCreateRepoOptionsFromInput(input)
	if err != nil {
		t.Fatalf("buildCreateRepoOptionsFromInput() returned error: %v", err)
	}

	if opts.Homepage != "https://example.com" {
		t.Fatalf("opts.Homepage = %q, want %q", opts.Homepage, "https://example.com")
	}
	if !opts.AutoInit {
		t.Fatalf("opts.AutoInit = %v, want true", opts.AutoInit)
	}
	if opts.Path != "traceops-cli" {
		t.Fatalf("opts.Path = %q, want %q", opts.Path, "traceops-cli")
	}
	if opts.Namespace != "gitee" {
		t.Fatalf("opts.Namespace = %q, want %q", opts.Namespace, "gitee")
	}
	if opts.GitignoreTemplate != "Go" {
		t.Fatalf("opts.GitignoreTemplate = %q, want %q", opts.GitignoreTemplate, "Go")
	}
	if opts.LicenseTemplate != "MIT" {
		t.Fatalf("opts.LicenseTemplate = %q, want %q", opts.LicenseTemplate, "MIT")
	}
	if opts.HasIssues == nil || *opts.HasIssues != false {
		t.Fatalf("opts.HasIssues = %v, want false pointer", opts.HasIssues)
	}
	if opts.HasWiki == nil || *opts.HasWiki != false {
		t.Fatalf("opts.HasWiki = %v, want false pointer", opts.HasWiki)
	}
	if opts.CanComment == nil || *opts.CanComment != false {
		t.Fatalf("opts.CanComment = %v, want false pointer", opts.CanComment)
	}
}

func TestPrintRepoCreatePushDiagnosticsSuggestsAuthSetup(t *testing.T) {
	originalConfigDirFunc := config.ConfigDirImpl
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	originalFill := cmdruntime.GitCredentialFill
	originalHelper := cmdruntime.GitCredentialHelperGet
	originalInside := cmdruntime.GitIsInsideWorkTree
	originalRemoteGetURL := cmdruntime.GitRemoteGetURL
	originalLsRemote := cmdruntime.GitLsRemote
	t.Cleanup(func() {
		cmdruntime.GitCredentialFill = originalFill
		cmdruntime.GitCredentialHelperGet = originalHelper
		cmdruntime.GitIsInsideWorkTree = originalInside
		cmdruntime.GitRemoteGetURL = originalRemoteGetURL
		cmdruntime.GitLsRemote = originalLsRemote
	})

	if err := auth.Login("gitee.com", "test-token", "test-user"); err != nil {
		t.Fatalf("auth.Login() returned error: %v", err)
	}
	t.Cleanup(func() {
		_ = auth.Logout("gitee.com")
	})

	cmdruntime.GitCredentialHelperGet = func(context.Context) (string, error) { return "manager", nil }
	cmdruntime.GitCredentialFill = func(_ context.Context, host string) (config.HostAuth, error) {
		return config.HostAuth{}, errors.New("missing credential")
	}
	cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) { return false, nil }
	cmdruntime.GitRemoteGetURL = func(_ context.Context, name string) (string, error) { return "", errors.New("no remote") }
	cmdruntime.GitLsRemote = func(_ context.Context, target string) error { return nil }

	buf := new(bytes.Buffer)
	diag := collectRepoCreatePushDiagnostics(context.Background(), newRepository("gitee", "traceops", "", ""), cloneURLModeHTTPS)
	renderRepoCreatePushDiagnostics(buf, diag)

	output := buf.String()
	if !strings.Contains(output, "gt auth setup") {
		t.Fatalf("expected auth setup guidance in output, got: %s", output)
	}
}

func TestPrintRepoCreatePushDiagnosticsDetectsRemoteMismatch(t *testing.T) {
	originalConfigDirFunc := config.ConfigDirImpl
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	originalFill := cmdruntime.GitCredentialFill
	originalHelper := cmdruntime.GitCredentialHelperGet
	originalInside := cmdruntime.GitIsInsideWorkTree
	originalRemoteGetURL := cmdruntime.GitRemoteGetURL
	originalLsRemote := cmdruntime.GitLsRemote
	t.Cleanup(func() {
		cmdruntime.GitCredentialFill = originalFill
		cmdruntime.GitCredentialHelperGet = originalHelper
		cmdruntime.GitIsInsideWorkTree = originalInside
		cmdruntime.GitRemoteGetURL = originalRemoteGetURL
		cmdruntime.GitLsRemote = originalLsRemote
	})

	if err := auth.Login("gitee.com", "test-token", "test-user"); err != nil {
		t.Fatalf("auth.Login() returned error: %v", err)
	}
	t.Cleanup(func() {
		_ = auth.Logout("gitee.com")
	})

	cmdruntime.GitCredentialHelperGet = func(context.Context) (string, error) { return "manager", nil }
	cmdruntime.GitCredentialFill = func(_ context.Context, host string) (config.HostAuth, error) {
		return config.HostAuth{Token: "test-token", User: "test-user"}, nil
	}
	cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) { return true, nil }
	cmdruntime.GitRemoteGetURL = func(_ context.Context, name string) (string, error) {
		return "https://gitee.com/gitee/old.git", nil
	}
	cmdruntime.GitLsRemote = func(_ context.Context, target string) error { return nil }

	buf := new(bytes.Buffer)
	diag := collectRepoCreatePushDiagnostics(context.Background(), newRepository("gitee", "traceops", "https://gitee.com/gitee/traceops.git", ""), cloneURLModeHTTPS)
	renderRepoCreatePushDiagnostics(buf, diag)

	output := buf.String()
	if !strings.Contains(output, "git remote set-url origin https://gitee.com/gitee/traceops.git") {
		t.Fatalf("expected remote set-url guidance in output, got: %s", output)
	}
}

func TestPrintRepoCreatePushDiagnosticsUsesCurrentBranchForPushHint(t *testing.T) {
	originalConfigDirFunc := config.ConfigDirImpl
	configDir := t.TempDir()
	config.SetConfigDirFunc(func() string { return configDir })
	t.Cleanup(func() {
		config.SetConfigDirFunc(originalConfigDirFunc)
	})

	originalFill := cmdruntime.GitCredentialFill
	originalHelper := cmdruntime.GitCredentialHelperGet
	originalInside := cmdruntime.GitIsInsideWorkTree
	originalRemoteGetURL := cmdruntime.GitRemoteGetURL
	originalLsRemote := cmdruntime.GitLsRemote
	originalCurrentBranch := cmdruntime.GitCurrentBranch
	t.Cleanup(func() {
		cmdruntime.GitCredentialFill = originalFill
		cmdruntime.GitCredentialHelperGet = originalHelper
		cmdruntime.GitIsInsideWorkTree = originalInside
		cmdruntime.GitRemoteGetURL = originalRemoteGetURL
		cmdruntime.GitLsRemote = originalLsRemote
		cmdruntime.GitCurrentBranch = originalCurrentBranch
	})

	if err := auth.Login("gitee.com", "test-token", "test-user"); err != nil {
		t.Fatalf("auth.Login() returned error: %v", err)
	}
	t.Cleanup(func() {
		_ = auth.Logout("gitee.com")
	})

	cmdruntime.GitCredentialHelperGet = func(context.Context) (string, error) { return "manager", nil }
	cmdruntime.GitCredentialFill = func(_ context.Context, host string) (config.HostAuth, error) {
		return config.HostAuth{Token: "test-token", User: "test-user"}, nil
	}
	cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) { return true, nil }
	cmdruntime.GitRemoteGetURL = func(_ context.Context, name string) (string, error) { return "", errors.New("no remote") }
	cmdruntime.GitLsRemote = func(_ context.Context, target string) error { return nil }
	cmdruntime.GitCurrentBranch = func(context.Context) (string, error) { return "master", nil }

	buf := new(bytes.Buffer)
	diag := collectRepoCreatePushDiagnostics(context.Background(), newRepository("gitee", "traceops", "https://gitee.com/gitee/traceops.git", ""), cloneURLModeHTTPS)
	renderRepoCreatePushDiagnostics(buf, diag)

	output := buf.String()
	if !strings.Contains(output, "git push -u origin master") {
		t.Fatalf("expected current branch push hint in output, got: %s", output)
	}
}

func TestPreferredRepoPushBranchFallsBackToMain(t *testing.T) {
	originalCurrentBranch := cmdruntime.GitCurrentBranch
	t.Cleanup(func() {
		cmdruntime.GitCurrentBranch = originalCurrentBranch
	})

	cmdruntime.GitCurrentBranch = func(context.Context) (string, error) { return "", errors.New("branch unavailable") }

	got := preferredRepoPushBranch(context.Background())
	if got != repoPrimaryBranch {
		t.Fatalf("preferredRepoPushBranch() = %q, want %q", got, repoPrimaryBranch)
	}
}

func TestCollectRepoCreatePushDiagnosticsShortCircuitsOnCanceledContext(t *testing.T) {
	originalInside := cmdruntime.GitIsInsideWorkTree
	t.Cleanup(func() { cmdruntime.GitIsInsideWorkTree = originalInside })

	insideCalled := false
	cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) {
		insideCalled = true
		return false, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	diag := collectRepoCreatePushDiagnostics(ctx, newRepository("gitee", "traceops", "https://gitee.com/gitee/traceops.git", ""), cloneURLModeHTTPS)
	if !errors.Is(diag.CanceledErr, context.Canceled) {
		t.Fatalf("diag.CanceledErr = %v, want context.Canceled", diag.CanceledErr)
	}
	if insideCalled {
		t.Fatal("collectRepoCreatePushDiagnostics should short-circuit before git probes on canceled context")
	}

	buf := new(bytes.Buffer)
	renderRepoCreatePushDiagnostics(buf, diag)
	if !strings.Contains(buf.String(), "Diagnostics skipped:") {
		t.Fatalf("expected skipped diagnostics output, got: %s", buf.String())
	}
}

func TestResolveRepoCloneURLFallsBackWhenCreateResponseOmitsCloneURL(t *testing.T) {
	got, err := resolveRepoCloneURL("gitee.com", "gitee", "traceops", "", "", cloneURLModeHTTPS)
	if err != nil {
		t.Fatalf("resolveRepoCloneURL() returned error: %v", err)
	}

	want := "https://gitee.com/gitee/traceops.git"
	if got != want {
		t.Fatalf("resolveRepoCloneURL() = %q, want %q", got, want)
	}
}

func TestResolveRepoCloneURLSupportsSSHMode(t *testing.T) {
	got, err := resolveRepoCloneURL("gitee.com", "gitee", "traceops", "", "", cloneURLModeSSH)
	if err != nil {
		t.Fatalf("resolveRepoCloneURL() returned error: %v", err)
	}

	want := "git@gitee.com:gitee/traceops.git"
	if got != want {
		t.Fatalf("resolveRepoCloneURL() = %q, want %q", got, want)
	}
}

func TestValidateCloneURLModeRejectsUnknownValue(t *testing.T) {
	err := validateCloneURLMode("ftp")
	if err == nil {
		t.Fatal("validateCloneURLMode() error = nil, want non-nil")
	}
}

func TestRepoCreateInputPreservesProvidedFlagsAcrossJSONRoundTrip(t *testing.T) {
	original := repoCreateInput{
		Name:                      "demo",
		Private:                   true,
		PrivateProvided:           true,
		Public:                    false,
		PublicProvided:            true,
		HasIssues:                 false,
		HasIssuesProvided:         true,
		HasWiki:                   false,
		HasWikiProvided:           true,
		CanComment:                false,
		CanCommentProvided:        true,
		GitignoreTemplate:         "Go",
		GitignoreTemplateProvided: true,
		LicenseTemplate:           "MIT",
		LicenseTemplateProvided:   true,
	}

	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var decoded repoCreateInput
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if decoded != original {
		t.Fatalf("JSON round-trip mismatch:\ngot:  %+v\nwant: %+v", decoded, original)
	}
}

func TestRepoCreateAndBootstrapCLIRejectInvalidVisibilityAndCloneMode(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "create_public",
			args: []string{"repo", "create", "--name", "demo", "--public"},
			want: "omit --public",
		},
		{
			name: "create_public_dry_run",
			args: []string{"repo", "create", "--name", "demo", "--public", "--dry-run"},
			want: "omit --public",
		},
		{
			name: "create_private_false",
			args: []string{"repo", "create", "--name", "demo", "--private=false"},
			want: "--private=true",
		},
		{
			name: "bootstrap_public_dry_run",
			args: []string{"repo", "bootstrap", "--name", "demo", "--public", "--dry-run"},
			want: "omit --public",
		},
		{
			name: "bootstrap_invalid_clone_mode",
			args: []string{"repo", "bootstrap", "--name", "demo", "--clone-url-mode", "ftp", "--dry-run"},
			want: "invalid clone url mode",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), repoTestGroups()...)
			root.SetOut(new(bytes.Buffer))
			root.SetErr(new(bytes.Buffer))
			root.SetArgs(tc.args)
			err := root.Execute()
			if err == nil {
				t.Fatalf("%v error = nil, want error containing %q", tc.args, tc.want)
			}
			rendered := cmdtest.RenderCLIError(err)
			if !strings.Contains(rendered, tc.want) {
				t.Fatalf("%v error = %q, want substring %q", tc.args, rendered, tc.want)
			}
		})
	}
}
