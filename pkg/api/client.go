package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/ricsy/gt/pkg/config"
	"github.com/ricsy/gt/pkg/util"
)

const (
	authHeaderPrefix = "token "
	// DefaultTimeout is the default timeout for API requests.
	DefaultTimeout = 30 * time.Second
)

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

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) (http.Header, []byte, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	targetURL := config.APIURL(c.host) + path
	req, err := http.NewRequestWithContext(c.requestContext(ctx), method, targetURL, reqBody)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.token != "" {
		req.Header.Set("Authorization", authHeaderPrefix+c.token)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to perform request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(respBody))
	}

	return resp.Header.Clone(), respBody, nil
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
