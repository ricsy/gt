package cmdruntime

import (
	"context"
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ricsy/gt/pkg/config"
)

func TestSubprocessContextAppliesTimeoutAndHonorsParentDeadline(t *testing.T) {
	originalTimeout := RequestTimeout
	t.Cleanup(func() { RequestTimeout = originalTimeout })
	RequestTimeout = 2 * time.Second

	derived, cancel := SubprocessContext(context.Background())
	defer cancel()
	if _, hasDeadline := derived.Deadline(); !hasDeadline {
		t.Fatal("SubprocessContext(background) did not attach fallback deadline")
	}

	parentDeadline := time.Now().Add(200 * time.Millisecond)
	parent, parentCancel := context.WithDeadline(context.Background(), parentDeadline)
	defer parentCancel()

	child, childCancel := SubprocessContext(parent)
	defer childCancel()
	gotDeadline, ok := child.Deadline()
	if !ok || !gotDeadline.Equal(parentDeadline) {
		t.Fatalf("SubprocessContext(parent) deadline = %v (ok=%v), want %v", gotDeadline, ok, parentDeadline)
	}
}

func TestRunGitCommandHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := runGitCommand(ctx, nil, "rev-parse", "--is-inside-work-tree")
	if err == nil {
		t.Fatal("runGitCommand() with canceled context error = nil, want context.Canceled")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("runGitCommand() error = %v, want errors.Is(err, context.Canceled)", err)
	}
}

func TestRunAuthDoctorShortCircuitsOnContextCancellation(t *testing.T) {
	originalHelper := GitCredentialHelperGet
	originalTargets := GitCredentialTargetsList
	originalFill := GitCredentialFill
	originalInside := GitIsInsideWorkTree
	originalRemote := GitRemoteGetURL
	originalLsRemote := GitLsRemote
	t.Cleanup(func() {
		GitCredentialHelperGet = originalHelper
		GitCredentialTargetsList = originalTargets
		GitCredentialFill = originalFill
		GitIsInsideWorkTree = originalInside
		GitRemoteGetURL = originalRemote
		GitLsRemote = originalLsRemote
	})

	fillCalled := false
	GitCredentialHelperGet = func(ctx context.Context) (string, error) {
		return "", context.DeadlineExceeded
	}
	GitCredentialTargetsList = func(ctx context.Context, host string) ([]CredentialTarget, error) {
		fillCalled = true
		return nil, nil
	}
	GitCredentialFill = func(ctx context.Context, host string) (config.HostAuth, error) {
		fillCalled = true
		return config.HostAuth{}, nil
	}
	GitIsInsideWorkTree = func(ctx context.Context) (bool, error) {
		fillCalled = true
		return false, nil
	}
	GitRemoteGetURL = func(ctx context.Context, name string) (string, error) {
		fillCalled = true
		return "", nil
	}
	GitLsRemote = func(ctx context.Context, target string) error {
		fillCalled = true
		return nil
	}

	_, err := RunAuthDoctor(context.Background(), "gitee.com")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("RunAuthDoctor() error = %v, want context.DeadlineExceeded", err)
	}
	if fillCalled {
		t.Fatal("RunAuthDoctor() continued invoking subsequent git probes after timeout")
	}
}

func TestMaskTokenUnicodeRunes(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{in: "", want: ""},
		{in: "abc", want: "***"},
		{in: "abcd", want: "****"},
		{in: "abcdef", want: "ab**ef"},
		{in: "令牌测试", want: "****"},
		{in: "令牌一二三四", want: "令牌**三四"},
	}
	for _, tc := range cases {
		got := MaskToken(tc.in)
		if !utf8.ValidString(got) {
			t.Fatalf("MaskToken(%q) produced invalid UTF-8: %q", tc.in, got)
		}
		if got != tc.want {
			t.Errorf("MaskToken(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestGitCredentialRejectsControlCharInjection(t *testing.T) {
	origExec := execGitCommand
	called := false
	execGitCommand = func(ctx context.Context, stdin *strings.Reader, args ...string) (string, error) {
		called = true
		return "", nil
	}
	t.Cleanup(func() { execGitCommand = origExec })

	badValues := []string{
		"gitee.com\nhost=evil.com",
		"gitee.com\rhost=evil.com",
		"gitee.com\x00evil",
	}
	for _, bad := range badValues {
		if err := GitCredentialApprove(context.Background(), bad, "alice", "tok"); err == nil {
			t.Errorf("GitCredentialApprove(bad host %q) = nil, want error", bad)
		}
		if err := GitCredentialApprove(context.Background(), "gitee.com", bad, "tok"); err == nil {
			t.Errorf("GitCredentialApprove(bad user %q) = nil, want error", bad)
		}
		if err := GitCredentialApprove(context.Background(), "gitee.com", "alice", bad); err == nil {
			t.Errorf("GitCredentialApprove(bad token %q) = nil, want error", bad)
		}
		if _, err := GitCredentialFill(context.Background(), bad); err == nil {
			t.Errorf("GitCredentialFill(bad host %q) = nil, want error", bad)
		}
		if err := GitCredentialReject(context.Background(), bad, "alice"); err == nil {
			t.Errorf("GitCredentialReject(bad host %q) = nil, want error", bad)
		}
		if err := GitCredentialReject(context.Background(), "gitee.com", bad); err == nil {
			t.Errorf("GitCredentialReject(bad user %q) = nil, want error", bad)
		}
	}
	if called {
		t.Fatal("execGitCommand should not be invoked when credential inputs contain control characters")
	}
}

func TestGitCredentialFillStripsCRLF(t *testing.T) {
	origExec := execGitCommand
	execGitCommand = func(ctx context.Context, stdin *strings.Reader, args ...string) (string, error) {
		return "protocol=https\r\nhost=gitee.com\r\nusername=alice\r\npassword=secret-token\r\n", nil
	}
	t.Cleanup(func() { execGitCommand = origExec })

	got, err := GitCredentialFill(context.Background(), "gitee.com")
	if err != nil {
		t.Fatalf("GitCredentialFill() error = %v", err)
	}
	if got.User != "alice" || got.Token != "secret-token" {
		t.Fatalf("GitCredentialFill() = %+v, want {User:alice Token:secret-token}", got)
	}
}

func TestParseCmdkeyTargetsMatchesExactHostname(t *testing.T) {
	rawOutput := strings.Join([]string{
		"Currently stored credentials:",
		"",
		"    Target: LegacyGeneric:target=git:https://gitee.com",
		"    Type: Generic",
		"    User: alice",
		"",
		"    Target: LegacyGeneric:target=git:https://bob@gitee.com",
		"    Type: Generic",
		"    User: bob",
		"",
		"    Target: git:https://gitee.com/owner/repo",
		"    Type: Generic",
		"    User: charlie",
		"",
		"    Target: LegacyGeneric:target=git:https://mygitee.com",
		"    Type: Generic",
		"    User: decoy1",
		"",
		"    Target: LegacyGeneric:target=git:https://gitee.com.evil.com",
		"    Type: Generic",
		"    User: decoy2",
		"",
		"    Target: LegacyGeneric:target=git:https://evil.com/gitee.com",
		"    Type: Generic",
		"    User: decoy3",
		"",
		"    Target: LegacyGeneric:target=git:https://gitee.com@evil.com",
		"    Type: Generic",
		"    User: decoy4",
		"",
		"    Target: LegacyGeneric:target=git:https://gitee.com:443",
		"    Type: Generic",
		"    User: https443",
		"",
		"    Target: LegacyGeneric:target=git:https://gitee.com:8443",
		"    Type: Generic",
		"    User: nondefaultport",
		"",
		"    Target: LegacyGeneric:target=git:https://gitee.example.com:8443",
		"    Type: Generic",
		"    User: portuser",
	}, "\r\n")

	targets := parseCmdkeyTargets(rawOutput, "gitee.com")
	want := []CredentialTarget{
		{Target: "LegacyGeneric:target=git:https://gitee.com", User: "alice"},
		{Target: "LegacyGeneric:target=git:https://bob@gitee.com", User: "bob"},
		{Target: "git:https://gitee.com/owner/repo", User: "charlie"},
		{Target: "LegacyGeneric:target=git:https://gitee.com:443", User: "https443"},
	}
	if !reflect.DeepEqual(targets, want) {
		t.Fatalf("parseCmdkeyTargets(gitee.com) = %+v, want %+v", targets, want)
	}

	portTargets := parseCmdkeyTargets(rawOutput, "gitee.example.com:8443")
	wantPort := []CredentialTarget{
		{Target: "LegacyGeneric:target=git:https://gitee.example.com:8443", User: "portuser"},
	}
	if !reflect.DeepEqual(portTargets, wantPort) {
		t.Fatalf("parseCmdkeyTargets(port match) = %+v, want %+v", portTargets, wantPort)
	}
	if wrongPort := parseCmdkeyTargets(rawOutput, "gitee.example.com:9443"); len(wrongPort) != 0 {
		t.Fatalf("parseCmdkeyTargets(wrong port) = %+v, want empty", wrongPort)
	}

	if runtime.GOOS == "windows" {
		origCmdkey := execCmdkeyCommand
		execCmdkeyCommand = func(ctx context.Context, args ...string) (string, error) {
			return rawOutput, nil
		}
		t.Cleanup(func() { execCmdkeyCommand = origCmdkey })

		liveTargets, err := GitCredentialTargetsList(context.Background(), "gitee.com")
		if err != nil {
			t.Fatalf("GitCredentialTargetsList() error = %v", err)
		}
		if !reflect.DeepEqual(liveTargets, want) {
			t.Fatalf("GitCredentialTargetsList() = %+v, want %+v", liveTargets, want)
		}
	}
}

func TestGitCommandArgInjectionGuardAndDoubleDash(t *testing.T) {
	origExec := execGitCommand
	var recorded [][]string
	execGitCommand = func(ctx context.Context, stdin *strings.Reader, args ...string) (string, error) {
		cp := append([]string(nil), args...)
		recorded = append(recorded, cp)
		return "ok", nil
	}
	t.Cleanup(func() { execGitCommand = origExec })

	// 1. 拒绝所有以 '-' 开头的参数且不触发 git 调用
	if err := GitLsRemote(context.Background(), "--upload-pack=evil"); err == nil {
		t.Fatal("GitLsRemote(-arg) = nil, want error")
	}
	if _, err := GitRemoteGetURL(context.Background(), "--push"); err == nil {
		t.Fatal("GitRemoteGetURL(-arg) = nil, want error")
	}
	if err := GitRemoteSetURL(context.Background(), "--add", "https://gitee.com/a/b.git"); err == nil {
		t.Fatal("GitRemoteSetURL(-name) = nil, want error")
	}
	if err := GitRemoteSetURL(context.Background(), "origin", "--push"); err == nil {
		t.Fatal("GitRemoteSetURL(-target) = nil, want error")
	}
	if err := GitRemoteAdd(context.Background(), "-f", "https://gitee.com/a/b.git"); err == nil {
		t.Fatal("GitRemoteAdd(-name) = nil, want error")
	}
	if err := GitRemoteAdd(context.Background(), "origin", "--mirror"); err == nil {
		t.Fatal("GitRemoteAdd(-target) = nil, want error")
	}
	if err := GitPushUpstream(context.Background(), "--delete", "main"); err == nil {
		t.Fatal("GitPushUpstream(-remote) = nil, want error")
	}
	if err := GitPushUpstream(context.Background(), "origin", "--force"); err == nil {
		t.Fatal("GitPushUpstream(-branch) = nil, want error")
	}
	if len(recorded) != 0 {
		t.Fatalf("execGitCommand invoked %d times for rejected args: %+v", len(recorded), recorded)
	}

	// 2. 合法参数在位置参数前正确插入 "--"
	if err := GitLsRemote(context.Background(), "https://gitee.com/gitee/demo.git"); err != nil {
		t.Fatalf("GitLsRemote(valid) error = %v", err)
	}
	if _, err := GitRemoteGetURL(context.Background(), "origin"); err != nil {
		t.Fatalf("GitRemoteGetURL(valid) error = %v", err)
	}
	if err := GitRemoteSetURL(context.Background(), "origin", "https://gitee.com/gitee/demo.git"); err != nil {
		t.Fatalf("GitRemoteSetURL(valid) error = %v", err)
	}
	if err := GitRemoteAdd(context.Background(), "origin", "https://gitee.com/gitee/demo.git"); err != nil {
		t.Fatalf("GitRemoteAdd(valid) error = %v", err)
	}
	if err := GitPushUpstream(context.Background(), "origin", "main"); err != nil {
		t.Fatalf("GitPushUpstream(valid) error = %v", err)
	}

	wantArgs := [][]string{
		{"ls-remote", "--", "https://gitee.com/gitee/demo.git"},
		{"remote", "get-url", "--", "origin"},
		{"remote", "set-url", "--", "origin", "https://gitee.com/gitee/demo.git"},
		{"remote", "add", "--", "origin", "https://gitee.com/gitee/demo.git"},
		{"push", "-u", "--", "origin", "main"},
	}
	if !reflect.DeepEqual(recorded, wantArgs) {
		t.Fatalf("recorded git args = %+v, want %+v", recorded, wantArgs)
	}
}

func TestBuildGitCommandSetsSafeEnv(t *testing.T) {
	cmd := buildGitCommand(context.Background(), nil, "status")
	hasPrompt := false
	hasLocale := false
	for _, kv := range cmd.Env {
		if kv == "GIT_TERMINAL_PROMPT=0" {
			hasPrompt = true
		}
		if kv == "LC_ALL=C" {
			hasLocale = true
		}
	}
	if !hasPrompt || !hasLocale {
		t.Fatalf("buildGitCommand() Env missing required entries (GIT_TERMINAL_PROMPT=0: %v, LC_ALL=C: %v)", hasPrompt, hasLocale)
	}
}
