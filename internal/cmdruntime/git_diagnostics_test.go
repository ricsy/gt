package cmdruntime

import (
	"context"
	"errors"
	"testing"
	"time"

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
