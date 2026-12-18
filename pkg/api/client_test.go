package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ricsy/gt/pkg/api/response"
)

func TestNewClient(t *testing.T) {
	client := NewClient("gitee.com", "test-token")
	if client == nil {
		t.Error("NewClient returned nil")
	}
}

func TestNewClientUsesDefaultTimeout(t *testing.T) {
	client := NewClient("gitee.com", "test-token")

	if client.HTTPClient.Timeout != DefaultTimeout {
		t.Fatalf("expected default timeout %s, got %s", DefaultTimeout, client.HTTPClient.Timeout)
	}
}

func TestNewClientWithTimeout(t *testing.T) {
	timeout := 5 * time.Second

	client := NewClientWithTimeout("gitee.com", "test-token", timeout)

	if client.HTTPClient.Timeout != timeout {
		t.Fatalf("expected timeout %s, got %s", timeout, client.HTTPClient.Timeout)
	}
}

func TestDoAllowsEmptySuccessfulResponseBody(t *testing.T) {
	client := NewClient("gitee.com", "test-token")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       io.NopCloser(bytes.NewReader(nil)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	var response struct {
		Login string `json:"login"`
	}

	if err := client.Do(http.MethodGet, "/repos/owner/repo/collaborators/user", nil, &response); err != nil {
		t.Fatalf("client.Do() returned error for empty successful body: %v", err)
	}
}

func TestDoFromEndpointEncodesGetOptionsAsQuery(t *testing.T) {
	client := NewClient("gitee.com", "test-token")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path != "/api/v5/notifications/messages" {
				t.Fatalf("expected path /notifications/messages, got %s", req.URL.Path)
			}
			if req.URL.Query().Get("unread") != "true" {
				t.Fatalf("expected unread=true query, got %q", req.URL.RawQuery)
			}
			if req.URL.Query().Get("page") != "2" {
				t.Fatalf("expected page=2 query, got %q", req.URL.RawQuery)
			}
			if req.Body == nil {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"total_count":0,"list":[]}`)),
					Header:     make(http.Header),
					Request:    req,
				}, nil
			}

			body, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatalf("failed to read request body: %v", err)
			}
			if len(body) != 0 {
				t.Fatalf("expected empty GET body, got %q", string(body))
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"total_count":0,"list":[]}`)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	_, err := client.ListMessages(response.ListMessagesOptions{
		Unread:  BoolPtr(true),
		Page:    2,
		PerPage: 0,
	})
	if err != nil {
		t.Fatalf("client.ListMessages() returned error: %v", err)
	}
}

func TestGetNotificationCountEncodesUnreadAsQuery(t *testing.T) {
	client := NewClient("gitee.com", "test-token")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path != "/api/v5/notifications/count" {
				t.Fatalf("expected path /notifications/count, got %s", req.URL.Path)
			}
			if req.URL.Query().Get("unread") != "true" {
				t.Fatalf("expected unread=true query, got %q", req.URL.RawQuery)
			}
			if req.Body != nil {
				body, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("failed to read request body: %v", err)
				}
				if len(body) != 0 {
					t.Fatalf("expected empty GET body, got %q", string(body))
				}
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"total_count":1,"notification_count":0,"message_count":1}`)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	count, err := client.GetNotificationCount(BoolPtr(true))
	if err != nil {
		t.Fatalf("client.GetNotificationCount() returned error: %v", err)
	}
	if count.MessageCount != 1 {
		t.Fatalf("expected message count 1, got %d", count.MessageCount)
	}
}

func TestDoOmitsAuthorizationHeaderWhenTokenIsEmpty(t *testing.T) {
	client := NewClient("gitee.com", "")
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if got := req.Header.Get("Authorization"); got != "" {
				t.Fatalf("expected empty Authorization header, got %q", got)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{}`)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	var response struct{}
	if err := client.Do(http.MethodGet, "/repos/gitee/demo", nil, &response); err != nil {
		t.Fatalf("client.Do() returned error: %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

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

func TestNewClientWithTimeoutFallsBackToDefault(t *testing.T) {
	t.Run("zero_and_negative_timeout_fallback [tc-004-1]", func(t *testing.T) {
		for _, timeout := range []time.Duration{0, -5 * time.Second} {
			client := NewClientWithTimeout("gitee.com", "test-token", timeout)
			if client.HTTPClient.Timeout != DefaultTimeout {
				t.Fatalf("timeout %s: got %s, want %s", timeout, client.HTTPClient.Timeout, DefaultTimeout)
			}
			if client.Token() != "test-token" {
				t.Fatalf("Token() = %q, want %q", client.Token(), "test-token")
			}
		}
	})
}

func TestDoContextSerializesBodyAndHeaders(t *testing.T) {
	t.Run("post_patch_put_json_body_and_headers [tc-004-1]", func(t *testing.T) {
		for _, method := range []string{http.MethodPost, http.MethodPatch, http.MethodPut} {
			t.Run(method, func(t *testing.T) {
				client := NewClient("gitee.com", "test-token")
				client.HTTPClient = &http.Client{
					Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
						if req.Method != method {
							t.Fatalf("method = %s, want %s", req.Method, method)
						}
						if got := req.Header.Get("Authorization"); got != "token test-token" {
							t.Fatalf("Authorization = %q, want %q", got, "token test-token")
						}
						if got := req.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
							t.Fatalf("Content-Type = %q, want %q", got, "application/json; charset=utf-8")
						}
						raw, err := io.ReadAll(req.Body)
						if err != nil {
							t.Fatalf("read body: %v", err)
						}
						if string(raw) != `{"title":"demo"}` {
							t.Fatalf("body = %q, want %q", string(raw), `{"title":"demo"}`)
						}
						return &http.Response{
							StatusCode: http.StatusOK,
							Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
							Header:     make(http.Header),
							Request:    req,
						}, nil
					}),
				}

				var out struct {
					OK bool `json:"ok"`
				}
				err := client.DoContext(context.Background(), method, "/repos/gitee/demo/issues", map[string]string{"title": "demo"}, &out)
				if err != nil {
					t.Fatalf("DoContext() error = %v", err)
				}
				if !out.OK {
					t.Fatal("expected out.OK = true")
				}
			})
		}
	})

	t.Run("empty_204_preserves_zero_response [tc-004-1]", func(t *testing.T) {
		client := NewClient("gitee.com", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusNoContent,
					Body:       io.NopCloser(bytes.NewReader(nil)),
					Header:     make(http.Header),
					Request:    req,
				}, nil
			}),
		}

		out := struct {
			Login string `json:"login"`
		}{Login: "keep"}
		if err := client.DoContext(context.Background(), http.MethodDelete, "/user/following/alice", nil, &out); err != nil {
			t.Fatalf("DoContext() error = %v", err)
		}
		if out.Login != "keep" {
			t.Fatalf("expected existing value preserved on empty body, got %q", out.Login)
		}
	})
}

func TestDoContextErrors(t *testing.T) {
	t.Run("non_2xx_status_returns_error [tc-004-2]", func(t *testing.T) {
		for _, status := range []int{http.StatusBadRequest, http.StatusNotFound, http.StatusInternalServerError} {
			client := NewClient("gitee.com", "test-token")
			client.HTTPClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: status,
						Body:       io.NopCloser(strings.NewReader(`{"message":"err"}`)),
						Header:     make(http.Header),
						Request:    req,
					}, nil
				}),
			}

			var out map[string]any
			err := client.DoContext(context.Background(), http.MethodGet, "/repos/gitee/demo", nil, &out)
			if err == nil {
				t.Fatalf("status %d: expected error, got nil", status)
			}
			if !strings.Contains(err.Error(), "unexpected status code:") || !strings.Contains(err.Error(), `{"message":"err"}`) {
				t.Fatalf("unexpected error message: %v", err)
			}
		}
	})

	t.Run("invalid_json_response_returns_error [tc-004-2]", func(t *testing.T) {
		client := NewClient("gitee.com", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{broken`)),
					Header:     make(http.Header),
					Request:    req,
				}, nil
			}),
		}

		var out map[string]any
		err := client.DoContext(context.Background(), http.MethodGet, "/repos/gitee/demo", nil, &out)
		if err == nil || !strings.Contains(err.Error(), "failed to unmarshal response") {
			t.Fatalf("expected unmarshal error, got %v", err)
		}
	})

	t.Run("unmarshalable_request_body_returns_error [tc-004-2]", func(t *testing.T) {
		client := NewClient("gitee.com", "test-token")
		err := client.DoContext(context.Background(), http.MethodPost, "/repos/gitee/demo/issues", make(chan int), nil)
		if err == nil || !strings.Contains(err.Error(), "failed to marshal request body") {
			t.Fatalf("expected marshal error, got %v", err)
		}
	})

	t.Run("invalid_path_control_char_returns_error [tc-004-2]", func(t *testing.T) {
		client := NewClient("gitee.com", "test-token")
		err := client.DoContext(context.Background(), http.MethodGet, "/user\x7f", nil, nil)
		if err == nil || !strings.Contains(err.Error(), "failed to create request") {
			t.Fatalf("expected request creation error, got %v", err)
		}
	})
}

func TestBuildQueryFromRequestAndPointerZeroValues(t *testing.T) {
	t.Run("rejects_non_struct_input [tc-004-2]", func(t *testing.T) {
		for _, bad := range []any{42, "raw", []string{"a"}} {
			if _, err := buildQueryFromRequest(bad); err == nil || !strings.Contains(err.Error(), "failed to encode GET query params") {
				t.Fatalf("input %#v: expected encode error, got %v", bad, err)
			}
		}

		q, err := buildQueryFromRequest(nil)
		if err != nil || q != "" {
			t.Fatalf("nil input: got (%q, %v), want (\"\", nil)", q, err)
		}
		var nilPtr *ListCheckRunsOptions
		q, err = buildQueryFromRequest(nilPtr)
		if err != nil || q != "" {
			t.Fatalf("nil struct pointer: got (%q, %v), want (\"\", nil)", q, err)
		}
	})

	t.Run("preserves_non_nil_zero_pointers [tc-004-3]", func(t *testing.T) {
		type queryPayload struct {
			PtrBool      *bool   `json:"ptr_bool,omitempty"`
			PtrInt       *int    `json:"ptr_int,omitempty"`
			PtrStr       *string `json:"ptr_str,omitempty"`
			NilPtr       *bool   `json:"nil_ptr,omitempty"`
			OmitZeroInt  int     `json:"omit_zero_int,omitempty"`
			KeepZeroInt  int     `json:"keep_zero_int"`
			UintVal      uint    `json:"uint_val"`
			FloatVal     float64 `json:"float_val"`
			IgnoredField string  `json:"-"`
			Untagged     string
			unexported   string
		}

		zeroBool := false
		zeroInt := 0
		emptyStr := ""

		client := NewClient("gitee.com", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				q := req.URL.Query()
				if !q.Has("ptr_bool") || q.Get("ptr_bool") != "false" {
					t.Fatalf("ptr_bool = %q (has=%v), want false", q.Get("ptr_bool"), q.Has("ptr_bool"))
				}
				if !q.Has("ptr_int") || q.Get("ptr_int") != "0" {
					t.Fatalf("ptr_int = %q (has=%v), want 0", q.Get("ptr_int"), q.Has("ptr_int"))
				}
				if !q.Has("ptr_str") || q.Get("ptr_str") != "" {
					t.Fatalf("ptr_str = %q (has=%v), want empty string", q.Get("ptr_str"), q.Has("ptr_str"))
				}
				if q.Has("nil_ptr") || q.Has("omit_zero_int") || q.Has("-") || q.Has("Untagged") || q.Has("unexported") {
					t.Fatalf("unexpected omitted query params in %q", req.URL.RawQuery)
				}
				if q.Get("keep_zero_int") != "0" || q.Get("uint_val") != "2" || q.Get("float_val") != "1.5" {
					t.Fatalf("unexpected scalar values in %q", req.URL.RawQuery)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{}`)),
					Header:     make(http.Header),
					Request:    req,
				}, nil
			}),
		}

		err := client.doFromEndpointContextWithQuery(
			context.Background(),
			Endpoint{Method: GET, Path: "/repos/%s/%s/issues"},
			[]any{"gitee", "demo"},
			"",
			&queryPayload{
				PtrBool:      &zeroBool,
				PtrInt:       &zeroInt,
				PtrStr:       &emptyStr,
				UintVal:      2,
				FloatVal:     1.5,
				IgnoredField: "skip",
				Untagged:     "skip",
				unexported:   "skip",
			},
			nil,
		)
		if err != nil {
			t.Fatalf("doFromEndpointContextWithQuery() error = %v", err)
		}
	})

	t.Run("explicit_context_overrides_client_context [tc-004-3]", func(t *testing.T) {
		client := NewClient("gitee.com", "test-token").WithContext(context.Background())
		reqCtx, cancel := context.WithCancel(context.Background())
		cancel()

		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if err := req.Context().Err(); err == nil {
					t.Fatal("expected canceled request context")
				}
				return nil, req.Context().Err()
			}),
		}

		err := client.DoFromEndpointContext(reqCtx, Users.Get, nil, nil, nil)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("DoFromEndpointContext() error = %v, want context.Canceled", err)
		}
	})

	t.Run("join_queries_and_optional_query [tc-004-3]", func(t *testing.T) {
		if got := joinQueries("?a=1", " ", "?b=2", ""); got != "a=1&b=2" {
			t.Fatalf("joinQueries() = %q, want %q", got, "a=1&b=2")
		}
		if got := buildOptionalQuery(); got != "" {
			t.Fatalf("buildOptionalQuery() = %q, want empty", got)
		}
	})
}
