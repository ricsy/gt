package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/pkg/config"
	"github.com/ricsy/gt/pkg/util"
)

const (
	authHeaderPrefix = "token "
	// DefaultTimeout is the default timeout for API requests.
	DefaultTimeout = 30 * time.Second
	// MaxResponseBytes 限制单次 API 响应可读取的最大字节数（10 MiB）。
	MaxResponseBytes int64 = 10 << 20
	// maxErrorBodyBytes 限制 StatusError.BodyExcerpt 保留的最大字节数。
	maxErrorBodyBytes = 1024
	// errorBodyRedactWindowBytes 限制脱敏前读取的错误体窗口，兼顾跨 1024 边界的敏感串识别与性能。
	errorBodyRedactWindowBytes = maxErrorBodyBytes * 4
)

// StatusError 表示非 2xx HTTP 响应的结构化 API 错误。
type StatusError struct {
	StatusCode  int
	RetryAfter  string
	BodyExcerpt string
}

// Error 返回兼容既有格式的状态码与脱敏摘要信息。
func (e *StatusError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("unexpected status code: %d, body: %s", e.StatusCode, e.BodyExcerpt)
}

// IsNotFound 判断错误链中是否包含 HTTP 404 StatusError。
func IsNotFound(err error) bool {
	var apiErr *StatusError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// IsRateLimited 判断错误链中是否包含 HTTP 429 StatusError。
func IsRateLimited(err error) bool {
	var apiErr *StatusError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests
}

type Client struct {
	host       string
	token      string
	ctx        context.Context
	HTTPClient *http.Client
}

func NewClient(host, token string) *Client {
	return NewClientWithTimeout(host, token, DefaultTimeout)
}

// NewClientWithTimeout creates a new Gitee API client with the provided timeout.
func NewClientWithTimeout(host, token string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	return &Client{
		host:       host,
		token:      token,
		HTTPClient: &http.Client{Timeout: timeout},
	}
}

// BoolPtr returns a pointer to a bool value
func BoolPtr(b bool) *bool {
	return &b
}

// IntPtr returns a pointer to an int value.
func IntPtr(v int) *int {
	return &v
}

func StringPtr(s string) *string {
	return &s
}

// Token returns the client's auth token (needed by api command for raw requests).
func (c *Client) Token() string {
	return c.token
}

// WithContext returns a shallow copy of Client bound to ctx for subsequent requests.
func (c *Client) WithContext(ctx context.Context) *Client {
	cloned := *c
	cloned.ctx = ctx
	return &cloned
}

func (c *Client) defaultContext() context.Context {
	if c.ctx != nil {
		return c.ctx
	}
	return context.Background()
}

func (c *Client) requestContext(ctx context.Context) context.Context {
	if ctx != nil {
		return ctx
	}
	return c.defaultContext()
}

func (c *Client) Do(method, path string, body interface{}, response interface{}) error {
	return c.DoContext(c.defaultContext(), method, path, body, response)
}

// DoContext performs an HTTP request bound to ctx and decodes the JSON response if provided.
func (c *Client) DoContext(ctx context.Context, method, path string, body interface{}, response interface{}) error {
	_, respBody, err := c.doRequest(ctx, method, path, body)
	if err != nil {
		return err
	}

	// 某些存在性检查接口会返回 204 No Content，此时不应继续按 JSON 反序列化。
	if len(respBody) == 0 {
		return nil
	}

	if response != nil {
		if err := json.Unmarshal(respBody, response); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// DoRawContext 对给定原始 API 路径发起受检 HTTP 请求，复用 Client 的认证头、host 校验、响应上限与结构化错误。
func (c *Client) DoRawContext(ctx context.Context, method, rawPath string, body []byte) (int, http.Header, []byte, error) {
	if err := ValidateRawPath(rawPath); err != nil {
		return 0, nil, nil, err
	}

	var reqBody io.Reader
	if len(body) > 0 {
		reqBody = bytes.NewReader(body)
	}

	return c.doRawRequest(ctx, method, rawPath, reqBody)
}

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) (http.Header, []byte, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	_, headers, respBody, err := c.doRawRequest(ctx, method, path, reqBody)
	if err != nil {
		return nil, nil, err
	}
	return headers, respBody, nil
}

func (c *Client) doRawRequest(ctx context.Context, method, path string, reqBody io.Reader) (int, http.Header, []byte, error) {
	if err := config.ValidateHost(c.host); err != nil {
		return 0, nil, nil, fmt.Errorf("invalid API host: %w", err)
	}

	targetURL := config.APIURL(c.host) + path
	req, err := http.NewRequestWithContext(c.requestContext(ctx), method, targetURL, reqBody)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	if req.URL == nil || req.URL.Host != c.host {
		resolvedHost := ""
		if req.URL != nil {
			resolvedHost = req.URL.Host
		}
		return 0, nil, nil, fmt.Errorf("failed to create request: resolved host %q does not match configured host %q", resolvedHost, c.host)
	}

	if c.token != "" {
		req.Header.Set("Authorization", authHeaderPrefix+c.token)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: DefaultTimeout}
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("failed to perform request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	headers := resp.Header.Clone()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil {
		return resp.StatusCode, headers, nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if int64(len(respBody)) > MaxResponseBytes {
		return resp.StatusCode, headers, nil, fmt.Errorf("response body exceeds maximum allowed size of %d bytes", MaxResponseBytes)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &StatusError{
			StatusCode:  resp.StatusCode,
			RetryAfter:  strings.TrimSpace(resp.Header.Get("Retry-After")),
			BodyExcerpt: formatErrorBodyExcerpt(respBody, c.token),
		}
		return resp.StatusCode, headers, nil, apiErr
	}

	return resp.StatusCode, headers, respBody, nil
}

// ValidateRawPath 校验原始 API 路径格式与路径段遍历风险，放行如 /compare/{base}...{head} 的合法路径段及查询参数。
func ValidateRawPath(rawPath string) error {
	if rawPath == "" || !strings.HasPrefix(rawPath, "/") {
		return fmt.Errorf("invalid raw API path %q: must start with '/'", rawPath)
	}
	if strings.Contains(rawPath, config.URLSchemeSeparator) {
		return fmt.Errorf("invalid raw API path %q: must not contain URL scheme", rawPath)
	}
	for _, r := range rawPath {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("invalid raw API path %q: must not contain whitespace or control characters", rawPath)
		}
	}

	pathOnly := rawPath
	if idx := strings.IndexAny(pathOnly, "?#"); idx >= 0 {
		pathOnly = pathOnly[:idx]
	}
	for _, seg := range strings.Split(pathOnly, "/") {
		if seg == "" {
			continue
		}
		if seg == ".." || strings.Contains(seg, `\`) {
			return fmt.Errorf("invalid raw API path %q: must not contain path traversal", rawPath)
		}
		unescaped, err := url.PathUnescape(seg)
		if err != nil {
			return fmt.Errorf("invalid raw API path %q: %w", rawPath, err)
		}
		if unescaped == ".." || strings.ContainsAny(unescaped, `/\`) {
			return fmt.Errorf("invalid raw API path %q: must not contain path traversal", rawPath)
		}
	}
	return nil
}

func formatErrorBodyExcerpt(body []byte, token string) string {
	if len(body) == 0 {
		return ""
	}
	window := body
	if len(window) > errorBodyRedactWindowBytes {
		window = window[:errorBodyRedactWindowBytes]
	}
	var redacted string
	if token != "" {
		redacted = surface.RedactString(string(window), token)
	} else {
		redacted = surface.RedactString(string(window))
	}
	return truncateUTF8Bytes(redacted, maxErrorBodyBytes)
}

func truncateUTF8Bytes(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	end := maxBytes
	for end > 0 && !utf8.ValidString(s[:end]) {
		end--
	}
	return s[:end]
}

// DoFromEndpoint performs an HTTP request from an Endpoint, auto-extracting method
func (c *Client) DoFromEndpoint(e Endpoint, pathArgs []interface{}, body interface{}, response interface{}) error {
	return c.DoFromEndpointContext(c.defaultContext(), e, pathArgs, body, response)
}

// DoFromEndpointContext performs an HTTP request bound to ctx.
func (c *Client) DoFromEndpointContext(ctx context.Context, e Endpoint, pathArgs []interface{}, body interface{}, response interface{}) error {
	return c.doFromEndpointContextWithQuery(ctx, e, pathArgs, "", body, response)
}

func (c *Client) doFromEndpointContextWithQuery(ctx context.Context, e Endpoint, pathArgs []interface{}, query string, body interface{}, response interface{}) error {
	// 先完成路径模板渲染，再拼接预构建查询串，避免已 URL 编码的 %XX 被 fmt.Sprintf 破坏。
	path := e.Build(pathArgs...)
	bodyQuery := ""
	if e.Method == GET && body != nil {
		var err error
		bodyQuery, err = buildQueryFromRequest(body)
		if err != nil {
			return err
		}
		body = nil
	}

	if combinedQuery := joinQueries(query, bodyQuery); combinedQuery != "" {
		if strings.Contains(path, "?") {
			path += "&" + combinedQuery
		} else {
			path += "?" + combinedQuery
		}
	}

	return c.DoContext(ctx, string(e.Method), path, body, response)
}

func joinQueries(parts ...string) string {
	var nonEmpty []string
	for _, part := range parts {
		trimmed := strings.TrimPrefix(strings.TrimSpace(part), "?")
		if trimmed != "" {
			nonEmpty = append(nonEmpty, trimmed)
		}
	}
	return strings.Join(nonEmpty, "&")
}

// buildQueryFromRequest 将 GET 请求的结构化参数编码为查询字符串，避免被错误发送为请求体。
func buildQueryFromRequest(body interface{}) (string, error) {
	values := url.Values{}
	if err := appendQueryValues(values, reflect.ValueOf(body)); err != nil {
		return "", err
	}
	return values.Encode(), nil
}

// appendQueryValues 展开结构体字段为查询参数：省略 nil 指针与带 omitempty 的非指针零值，保留显式传入的非 nil 指针零值。
func appendQueryValues(values url.Values, value reflect.Value) error {
	if !value.IsValid() {
		return nil
	}

	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		value = value.Elem()
	}

	if value.Kind() != reflect.Struct {
		return fmt.Errorf("failed to encode GET query params: unsupported type %T", value.Interface())
	}

	valueType := value.Type()
	for i := 0; i < value.NumField(); i++ {
		field := value.Field(i)
		structField := valueType.Field(i)
		if !structField.IsExported() {
			continue
		}

		tagName, omitEmpty := parseJSONTag(structField.Tag.Get("json"))
		if tagName == "" || tagName == "-" {
			continue
		}

		wasPointer := false
		if field.Kind() == reflect.Pointer {
			if field.IsNil() {
				continue
			}
			wasPointer = true
			field = field.Elem()
		}

		if !wasPointer && omitEmpty && field.IsZero() {
			continue
		}

		values.Set(tagName, formatQueryValue(field))
	}

	return nil
}

func parseJSONTag(tag string) (string, bool) {
	if tag == "" {
		return "", false
	}

	parts := strings.Split(tag, ",")
	name := parts[0]
	omitEmpty := false
	for _, option := range parts[1:] {
		if option == "omitempty" {
			omitEmpty = true
			break
		}
	}
	return name, omitEmpty
}

func formatQueryValue(value reflect.Value) string {
	switch value.Kind() {
	case reflect.Bool:
		return strconv.FormatBool(value.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(value.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(value.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(value.Float(), 'f', -1, 64)
	case reflect.String:
		return value.String()
	default:
		return fmt.Sprint(value.Interface())
	}
}

func (c *Client) doFromEndpointWithQuery(e Endpoint, pathArgs []interface{}, query string, body interface{}, response interface{}) error {
	return c.doFromEndpointContextWithQuery(c.defaultContext(), e, pathArgs, query, body, response)
}

func buildOptionalQuery(params ...string) string {
	query := util.BuildQuery(params...)
	if query == "" {
		return ""
	}
	return "?" + query
}

func paginationParams(page, perPage int) []string {
	var params []string
	if page > 0 {
		params = append(params, "page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params = append(params, "per_page", strconv.Itoa(perPage))
	}
	return params
}
