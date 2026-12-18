package api

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/cmdtest"
)

type cancelOnRoundTrip struct {
	called *bool
	cancel context.CancelFunc
}

func (t cancelOnRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	*t.called = true
	t.cancel()
	<-req.Context().Done()
	return nil, req.Context().Err()
}

func TestAPICommandAndFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
	apiNode := cmdtest.FindSubcommand(t, root, "api")
	cmdtest.AssertFlagsExist(t, apiNode, "body", "raw")

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"api", "GET", "/user", "--dry-run"})
	if err := root.Execute(); err != nil {
		t.Fatalf("api --dry-run error = %v", err)
	}
	if !strings.Contains(buf.String(), "Send GET request to /user") {
		t.Fatalf("unexpected api dry-run output: %s", buf.String())
	}
}

func TestAPIResolveEffectsDistinguishesReadAndMutatingMethods(t *testing.T) {
	cases := []struct {
		method string
		want   surface.Effect
	}{
		{method: "GET", want: surface.EffectExternalRead},
		{method: "head", want: surface.EffectExternalRead},
		{method: "OPTIONS", want: surface.EffectExternalRead},
		{method: "POST", want: surface.EffectExecute},
		{method: "DELETE", want: surface.EffectExecute},
	}
	for _, tc := range cases {
		effects, err := resolveAPIRequestEffects(apiRequestInput{Method: tc.method, Path: "/user"}, surface.ExecutionContext{})
		if err != nil {
			t.Fatalf("resolveAPIRequestEffects(%s) error = %v", tc.method, err)
		}
		if len(effects) != 1 || effects[0] != tc.want {
			t.Fatalf("resolveAPIRequestEffects(%s) = %v, want [%s]", tc.method, effects, tc.want)
		}
	}
}

func TestAPIExecutePropagatesContextCancellation(t *testing.T) {
	t.Setenv("GITEE_TOKEN", "test-token")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	originalHTTPClientFactory := cmdruntime.NewCommandHTTPClient
	t.Cleanup(func() {
		cmdruntime.NewCommandHTTPClient = originalHTTPClientFactory
	})

	roundTripCalled := false
	cmdruntime.NewCommandHTTPClient = func() *http.Client {
		return &http.Client{
			Transport: cancelOnRoundTrip{
				called: &roundTripCalled,
				cancel: cancel,
			},
		}
	}

	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations())
	root.SetOut(new(bytes.Buffer))
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"api", "GET", "/user"})

	err := root.ExecuteContext(ctx)
	if !roundTripCalled {
		t.Fatal("expected HTTP RoundTrip to be invoked before cancellation")
	}
	if err == nil {
		t.Fatal("api ExecuteContext() error = nil, want context.Canceled")
	}
	if !errors.Is(err, context.Canceled) && !strings.Contains(cmdtest.RenderCLIError(err), context.Canceled.Error()) {
		t.Fatalf("api ExecuteContext() error = %q, want context canceled", cmdtest.RenderCLIError(err))
	}
}
