package cmdruntime

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ricsy/gt/pkg/api"
)

func TestRuntimeContract(t *testing.T) {
	t.Run("EffectiveTimeout honors positive values and falls back on non-positive [tc-003-1]", func(t *testing.T) {
		original := RequestTimeout
		t.Cleanup(func() { RequestTimeout = original })

		RequestTimeout = 5 * time.Second
		if got := EffectiveTimeout(); got != 5*time.Second {
			t.Fatalf("EffectiveTimeout(5s) = %v, want 5s", got)
		}

		RequestTimeout = 0
		if got := EffectiveTimeout(); got != api.DefaultTimeout {
			t.Fatalf("EffectiveTimeout(0) = %v, want %v", got, api.DefaultTimeout)
		}

		RequestTimeout = -3 * time.Second
		if got := EffectiveTimeout(); got != api.DefaultTimeout {
			t.Fatalf("EffectiveTimeout(-3s) = %v, want %v", got, api.DefaultTimeout)
		}
	})

	t.Run("SubprocessContext handles nil parent preserves deadline and propagates cancel [tc-003-2]", func(t *testing.T) {
		original := RequestTimeout
		t.Cleanup(func() { RequestTimeout = original })
		RequestTimeout = 2 * time.Second

		ctxFromNil, cancelNil := SubprocessContext(nil) //nolint:staticcheck // 明确验证 nil parent 兜底契约
		defer cancelNil()
		if _, hasDeadline := ctxFromNil.Deadline(); !hasDeadline {
			t.Fatal("SubprocessContext(nil) did not attach fallback deadline")
		}

		parentCtx, parentCancel := context.WithCancel(context.Background())
		childCtx, childCancel := SubprocessContext(parentCtx)
		defer childCancel()

		parentCancel()
		select {
		case <-childCtx.Done():
		case <-time.After(time.Second):
			t.Fatal("SubprocessContext child did not cancel when parent canceled")
		}
	})

	t.Run("NewCommandAPIClient reuses NewCommandHTTPClient factory and binds context [tc-003-3]", func(t *testing.T) {
		originalFactory := NewCommandHTTPClient
		t.Cleanup(func() { NewCommandHTTPClient = originalFactory })

		factoryCalled := false
		var capturedAuth string
		NewCommandHTTPClient = func() *http.Client {
			factoryCalled = true
			return &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					capturedAuth = req.Header.Get("Authorization")
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(`{"login":"alice"}`)),
					}, nil
				}),
			}
		}

		client := NewCommandAPIClient(context.Background(), "gitee.com", "tok-runtime-1")
		if !factoryCalled {
			t.Fatal("NewCommandAPIClient did not invoke NewCommandHTTPClient")
		}
		if client.Token() != "tok-runtime-1" {
			t.Fatalf("client.Token() = %q, want tok-runtime-1", client.Token())
		}
		user, err := client.GetAuthenticatedUser()
		if err != nil {
			t.Fatalf("client.GetAuthenticatedUser() error = %v", err)
		}
		if user.Login != "alice" || capturedAuth != "token tok-runtime-1" {
			t.Fatalf("unexpected response/auth: user=%+v auth=%q", user, capturedAuth)
		}
	})

	t.Run("ResolveCommandEnvFile and LoadCommandEnvFile apply flag-first precedence [tc-003-4]", func(t *testing.T) {
		originalEnvFile := CommandEnvFile
		t.Cleanup(func() { CommandEnvFile = originalEnvFile })

		const envKey = "GT_RUNTIME_TEST_KEY"
		prevVal, existed := os.LookupEnv(envKey)
		_ = os.Unsetenv(envKey)
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(envKey, prevVal)
			} else {
				_ = os.Unsetenv(envKey)
			}
		})

		envPath := filepath.Join(t.TempDir(), "cmd.env")
		if err := os.WriteFile(envPath, []byte(envKey+"=loaded-from-cmdruntime\n"), 0600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}

		t.Setenv("GT_ENV_FILE", "  fallback.env  ")
		CommandEnvFile = ""
		if got := ResolveCommandEnvFile(); got != "fallback.env" {
			t.Fatalf("ResolveCommandEnvFile(env fallback) = %q, want fallback.env", got)
		}

		CommandEnvFile = envPath
		if got := ResolveCommandEnvFile(); got != envPath {
			t.Fatalf("ResolveCommandEnvFile(explicit) = %q, want %q", got, envPath)
		}
		if err := LoadCommandEnvFile(); err != nil {
			t.Fatalf("LoadCommandEnvFile() error = %v", err)
		}
		if got := os.Getenv(envKey); got != "loaded-from-cmdruntime" {
			t.Fatalf("%s = %q, want loaded-from-cmdruntime", envKey, got)
		}
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
