package api

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestClientWithContextPropagatesCancellationWithoutMutatingBase(t *testing.T) {
	base := NewClient("gitee.com", "test-token")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	canceled := base.WithContext(ctx)
	if base.ctx != nil {
		t.Fatal("WithContext mutated base client ctx")
	}

	called := false
	canceled.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			called = true
			cancel()
			<-req.Context().Done()
			return nil, req.Context().Err()
		}),
	}

	err := canceled.Do("GET", "/user", nil, nil)
	if !called {
		t.Fatal("expected RoundTrip to be called")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Do() error = %v, want context.Canceled", err)
	}
}
