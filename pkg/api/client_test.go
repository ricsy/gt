package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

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

func TestEndpointBuildEscapesStringPathSegments(t *testing.T) {
	t.Run("escapes_special_characters_and_preserves_integers", func(t *testing.T) {
		cases := []struct {
			name     string
			endpoint Endpoint
			args     []interface{}
			want     string
		}{
			{
				name:     "branch_with_slash",
				endpoint: Branches.Get,
				args:     []interface{}{"gitee", "demo", "feature/login"},
				want:     "/repos/gitee/demo/branches/feature%2Flogin",
			},
			{
				name:     "branch_with_query_and_fragment",
				endpoint: Branches.Get,
				args:     []interface{}{"gitee", "demo", "bug?a=1#frag"},
				want:     "/repos/gitee/demo/branches/bug%3Fa=1%23frag",
			},
			{
				name:     "branch_with_traversal",
				endpoint: Branches.Get,
				args:     []interface{}{"gitee", "demo", "../user"},
				want:     "/repos/gitee/demo/branches/..%2Fuser",
			},
			{
				name:     "label_with_percent_and_space",
				endpoint: Labels.Get,
				args:     []interface{}{"gitee", "demo", "100% done"},
				want:     "/repos/gitee/demo/labels/100%25%20done",
			},
			{
				name:     "integer_segment_preserved",
				endpoint: PRs.Get,
				args:     []interface{}{"gitee", "demo", 42},
				want:     "/repos/gitee/demo/pulls/42",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := tc.endpoint.Build(tc.args...); got != tc.want {
					t.Fatalf("Build() = %q, want %q", got, tc.want)
				}
			})
		}
	})

	t.Run("request_raw_path_preserves_escaped_segments", func(t *testing.T) {
		cases := []struct {
			name            string
			branch          string
			wantEscapedPath string
			wantRawPath     string
		}{
			{
				name:            "slash",
				branch:          "feature/login",
				wantEscapedPath: "/api/v5/repos/gitee/demo/branches/feature%2Flogin",
				wantRawPath:     "/api/v5/repos/gitee/demo/branches/feature%2Flogin",
			},
			{
				name:            "query_and_fragment",
				branch:          "bug?a=1#frag",
				wantEscapedPath: "/api/v5/repos/gitee/demo/branches/bug%3Fa=1%23frag",
				// net/url 仅在默认 EscapedPath 无法还原编码（如 %2F）时保留非空 RawPath；? 与 # 由 EscapedPath 自动转义。
				wantRawPath: "",
			},
			{
				name:            "traversal",
				branch:          "../user",
				wantEscapedPath: "/api/v5/repos/gitee/demo/branches/..%2Fuser",
				wantRawPath:     "/api/v5/repos/gitee/demo/branches/..%2Fuser",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				client := NewClient("gitee.com", "test-token")
				client.HTTPClient = &http.Client{
					Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
						if req.URL.RawPath != tc.wantRawPath {
							t.Fatalf("req.URL.RawPath = %q, want %q", req.URL.RawPath, tc.wantRawPath)
						}
						if req.URL.EscapedPath() != tc.wantEscapedPath {
							t.Fatalf("req.URL.EscapedPath() = %q, want %q", req.URL.EscapedPath(), tc.wantEscapedPath)
						}
						if req.URL.RequestURI() != tc.wantEscapedPath {
							t.Fatalf("req.URL.RequestURI() = %q, want %q", req.URL.RequestURI(), tc.wantEscapedPath)
						}
						if req.URL.RawQuery != "" {
							t.Fatalf("req.URL.RawQuery = %q, want empty", req.URL.RawQuery)
						}
						if req.URL.Fragment != "" {
							t.Fatalf("req.URL.Fragment = %q, want empty", req.URL.Fragment)
						}
						return &http.Response{
							StatusCode: http.StatusOK,
							Body:       io.NopCloser(strings.NewReader(`{"name":"ok"}`)),
							Header:     make(http.Header),
							Request:    req,
						}, nil
					}),
				}

				if _, err := client.GetBranch("gitee", "demo", tc.branch); err != nil {
					t.Fatalf("GetBranch(%q) error = %v", tc.branch, err)
				}
			})
		}
	})
}

func TestClientStructuredStatusErrorAndRedaction(t *testing.T) {
	t.Run("not_found_and_rate_limit_helpers", func(t *testing.T) {
		client := NewClient("gitee.com", "super-secret-token-value")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				h := make(http.Header)
				if strings.HasSuffix(req.URL.Path, "/not-found") {
					return &http.Response{
						StatusCode: http.StatusNotFound,
						Body:       io.NopCloser(strings.NewReader(`{"message":"Not Found"}`)),
						Header:     h,
						Request:    req,
					}, nil
				}
				h.Set("Retry-After", " 120 ")
				return &http.Response{
					StatusCode: http.StatusTooManyRequests,
					Body:       io.NopCloser(strings.NewReader(`{"message":"rate limited"}`)),
					Header:     h,
					Request:    req,
				}, nil
			}),
		}

		err404 := client.DoContext(context.Background(), http.MethodGet, "/not-found", nil, nil)
		if !IsNotFound(err404) {
			t.Fatalf("IsNotFound(%v) = false, want true", err404)
		}
		if IsRateLimited(err404) {
			t.Fatalf("IsRateLimited(%v) = true, want false", err404)
		}
		if !IsNotFound(fmt.Errorf("wrapped: %w", err404)) {
			t.Fatal("expected IsNotFound to unwrap wrapped StatusError")
		}

		err429 := client.DoContext(context.Background(), http.MethodGet, "/rate-limit", nil, nil)
		if !IsRateLimited(err429) {
			t.Fatalf("IsRateLimited(%v) = false, want true", err429)
		}
		if IsNotFound(err429) {
			t.Fatalf("IsNotFound(%v) = true, want false", err429)
		}
		var apiErr *StatusError
		if !errors.As(err429, &apiErr) {
			t.Fatalf("expected *StatusError, got %T", err429)
		}
		if apiErr.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("StatusCode = %d, want 429", apiErr.StatusCode)
		}
		if apiErr.RetryAfter != "120" {
			t.Fatalf("RetryAfter = %q, want %q", apiErr.RetryAfter, "120")
		}
	})

	t.Run("truncates_body_excerpt_and_redacts_token", func(t *testing.T) {
		secretToken := "gt_live_secret_token_9876543210"
		client := NewClient("gitee.com", secretToken)

		// 构造包含客户端 token、Authorization 模式与跨 1024 字节边界多字节中文的超大错误响应。
		prefix := "Authorization: token " + secretToken + " "
		middle := strings.Repeat("汉", 340) // 1020 bytes
		rawBody := prefix + middle + secretToken + strings.Repeat("x", 2000)

		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusUnauthorized,
					Body:       io.NopCloser(strings.NewReader(rawBody)),
					Header:     make(http.Header),
					Request:    req,
				}, nil
			}),
		}

		err := client.DoContext(context.Background(), http.MethodGet, "/user", nil, nil)
		var apiErr *StatusError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *StatusError, got %T (%v)", err, err)
		}
		if len(apiErr.BodyExcerpt) > maxErrorBodyBytes {
			t.Fatalf("len(BodyExcerpt) = %d, want <= %d", len(apiErr.BodyExcerpt), maxErrorBodyBytes)
		}
		if !utf8.ValidString(apiErr.BodyExcerpt) {
			t.Fatal("BodyExcerpt is not valid UTF-8 after truncation")
		}
		if strings.Contains(apiErr.BodyExcerpt, secretToken) || strings.Contains(err.Error(), secretToken) {
			t.Fatalf("secret token leaked in StatusError: %q", err.Error())
		}
		if !strings.Contains(err.Error(), "unexpected status code: 401, body: ") {
			t.Fatalf("error string %q does not match expected format", err.Error())
		}
	})
}

type countingZeroReader struct {
	remaining int64
	readBytes int64
}

func (r *countingZeroReader) Read(p []byte) (int, error) {
	if r.remaining <= 0 {
		return 0, io.EOF
	}
	n := int64(len(p))
	if n > r.remaining {
		n = r.remaining
	}
	for i := int64(0); i < n; i++ {
		p[i] = 'a'
	}
	r.remaining -= n
	r.readBytes += n
	return int(n), nil
}

func TestClientEnforcesMaxResponseBytes(t *testing.T) {
	t.Run("rejects_response_larger_than_limit", func(t *testing.T) {
		bodyReader := &countingZeroReader{remaining: MaxResponseBytes + 4096}
		client := NewClient("gitee.com", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bodyReader),
					Header:     make(http.Header),
					Request:    req,
				}, nil
			}),
		}

		err := client.DoContext(context.Background(), http.MethodGet, "/user", nil, nil)
		if err == nil || !strings.Contains(err.Error(), "exceeds maximum allowed size") {
			t.Fatalf("expected oversized response error, got %v", err)
		}
		if bodyReader.readBytes > MaxResponseBytes+1 {
			t.Fatalf("readBytes = %d, want <= %d", bodyReader.readBytes, MaxResponseBytes+1)
		}
	})

	t.Run("allows_response_exactly_at_limit", func(t *testing.T) {
		bodyReader := &countingZeroReader{remaining: MaxResponseBytes}
		client := NewClient("gitee.com", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bodyReader),
					Header:     make(http.Header),
					Request:    req,
				}, nil
			}),
		}

		status, _, body, err := client.DoRawContext(context.Background(), http.MethodGet, "/user", nil)
		if err != nil {
			t.Fatalf("DoRawContext() error = %v", err)
		}
		if status != http.StatusOK || int64(len(body)) != MaxResponseBytes {
			t.Fatalf("got status=%d len=%d, want 200 and %d", status, len(body), MaxResponseBytes)
		}
	})
}

func TestClientRejectsInvalidHost(t *testing.T) {
	invalidHosts := []string{
		"",
		"   ",
		"https://gitee.com",
		"http://gitee.com",
		"evil@gitee.com",
		"gitee.com/evil",
		"gitee.com?foo=bar",
		"gitee.com#frag",
		"gitee.com extra",
		"gitee.com\r\nX-Inject: 1",
		"gitee.com\t",
		"gitee.com\\evil",
		"gitee.com:",
		"gitee.com:0",
		"gitee.com:70000",
		":443",
	}

	for _, host := range invalidHosts {
		t.Run(fmt.Sprintf("host=%q", host), func(t *testing.T) {
			called := false
			client := NewClient(host, "secret-token")
			client.HTTPClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					called = true
					return nil, errors.New("unexpected network call")
				}),
			}

			if err := client.DoContext(context.Background(), http.MethodGet, "/user", nil, nil); err == nil {
				t.Fatalf("DoContext(host=%q) expected error, got nil", host)
			}
			if _, _, _, err := client.DoRawContext(context.Background(), http.MethodGet, "/user", nil); err == nil {
				t.Fatalf("DoRawContext(host=%q) expected error, got nil", host)
			}
			if called {
				t.Fatalf("Transport was invoked for invalid host %q", host)
			}
		})
	}

	t.Run("accepts_host_with_port", func(t *testing.T) {
		client := NewClient("gitee.example.com:8443", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Host != "gitee.example.com:8443" {
					t.Fatalf("req.URL.Host = %q, want gitee.example.com:8443", req.URL.Host)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{}`)),
					Header:     make(http.Header),
					Request:    req,
				}, nil
			}),
		}

		if err := client.DoContext(context.Background(), http.MethodGet, "/user", nil, nil); err != nil {
			t.Fatalf("DoContext() with host:port error = %v", err)
		}
	})
}

func TestDoRawContext(t *testing.T) {
	t.Run("sends_raw_request_and_returns_response", func(t *testing.T) {
		client := NewClient("gitee.com", "raw-secret-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost {
					t.Fatalf("method = %q, want POST", req.Method)
				}
				if req.URL.String() != "https://gitee.com/api/v5/repos/gitee/demo/issues?state=open" {
					t.Fatalf("URL = %q", req.URL.String())
				}
				if got := req.Header.Get("Authorization"); got != "token raw-secret-token" {
					t.Fatalf("Authorization = %q, want %q", got, "token raw-secret-token")
				}
				rawBody, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("read body: %v", err)
				}
				if string(rawBody) != `{"title":"raw"}` {
					t.Fatalf("request body = %q", string(rawBody))
				}
				h := make(http.Header)
				h.Set("X-Trace", "abc")
				return &http.Response{
					StatusCode: http.StatusCreated,
					Body:       io.NopCloser(strings.NewReader(`{"id":1}`)),
					Header:     h,
					Request:    req,
				}, nil
			}),
		}

		status, headers, body, err := client.DoRawContext(
			context.Background(),
			http.MethodPost,
			"/repos/gitee/demo/issues?state=open",
			[]byte(`{"title":"raw"}`),
		)
		if err != nil {
			t.Fatalf("DoRawContext() error = %v", err)
		}
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201", status)
		}
		if headers.Get("X-Trace") != "abc" {
			t.Fatalf("X-Trace header = %q, want abc", headers.Get("X-Trace"))
		}
		if string(body) != `{"id":1}` {
			t.Fatalf("body = %q, want %q", string(body), `{"id":1}`)
		}
	})

	t.Run("allows_compare_triple_dot_and_query_dots", func(t *testing.T) {
		for _, validPath := range []string{
			"/repos/gitee/demo/compare/main...dev",
			"/repos/gitee/demo/issues?q=a..b",
		} {
			if err := ValidateRawPath(validPath); err != nil {
				t.Fatalf("ValidateRawPath(%q) = %v, want nil", validPath, err)
			}
		}
	})

	t.Run("rejects_invalid_raw_paths", func(t *testing.T) {
		invalidPaths := []string{
			"",
			"user",
			"https://evil.com/user",
			"/../user",
			"/repos/gitee/../secret",
			"/repos/gitee/%2e%2e/secret",
			"/repos/gitee/%2E%2E/secret",
			"/repos/gitee/%2fsecret",
			"/repos/gitee/%5csecret",
			"/https://evil.com/user",
			"/user\r\nX-Inject: 1",
			"/user\x7f",
		}

		for _, rawPath := range invalidPaths {
			t.Run(fmt.Sprintf("path=%q", rawPath), func(t *testing.T) {
				called := false
				client := NewClient("gitee.com", "secret-token")
				client.HTTPClient = &http.Client{
					Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
						called = true
						return nil, errors.New("unexpected network call")
					}),
				}

				if _, _, _, err := client.DoRawContext(context.Background(), http.MethodGet, rawPath, nil); err == nil {
					t.Fatalf("DoRawContext(path=%q) expected error, got nil", rawPath)
				}
				if called {
					t.Fatalf("Transport was invoked for invalid rawPath %q", rawPath)
				}
			})
		}
	})
}

func TestDeleteReleaseRejectsInvalidID(t *testing.T) {
	for _, invalidID := range []int64{0, -1} {
		t.Run(fmt.Sprintf("id=%d", invalidID), func(t *testing.T) {
			deleteCalled := false
			client := NewClient("gitee.com", "test-token")
			client.HTTPClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Method == http.MethodDelete {
						deleteCalled = true
						return nil, errors.New("unexpected DELETE request")
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(fmt.Sprintf(`{"id":%d,"tag_name":"v0.0.0"}`, invalidID))),
						Header:     make(http.Header),
						Request:    req,
					}, nil
				}),
			}

			err := client.DeleteRelease("gitee", "demo", "v0.0.0")
			if err == nil || !strings.Contains(err.Error(), "invalid id") {
				t.Fatalf("DeleteRelease() error = %v, want invalid id error", err)
			}
			if deleteCalled {
				t.Fatalf("DELETE should not be called when release id = %d", invalidID)
			}
		})
	}

	t.Run("escapes_tag_and_deletes_valid_id", func(t *testing.T) {
		var seen []string
		client := NewClient("gitee.com", "test-token")
		client.HTTPClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				seen = append(seen, req.Method+" "+req.URL.EscapedPath())
				if req.Method == http.MethodGet {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"id":99,"tag_name":"release/v1.0"}`)),
						Header:     make(http.Header),
						Request:    req,
					}, nil
				}
				return &http.Response{
					StatusCode: http.StatusNoContent,
					Body:       io.NopCloser(bytes.NewReader(nil)),
					Header:     make(http.Header),
					Request:    req,
				}, nil
			}),
		}

		if err := client.DeleteRelease("gitee", "demo", "release/v1.0"); err != nil {
			t.Fatalf("DeleteRelease() error = %v", err)
		}
		if len(seen) != 2 ||
			seen[0] != "GET /api/v5/repos/gitee/demo/releases/tags/release%2Fv1.0" ||
			seen[1] != "DELETE /api/v5/repos/gitee/demo/releases/99" {
			t.Fatalf("unexpected requests: %#v", seen)
		}
	})
}
