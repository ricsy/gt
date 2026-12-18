package cmdtest

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/pkg/config"
	"github.com/spf13/cobra"
)

// RoundTripFunc 将函数适配为 http.RoundTripper，便于命令层零网络单测。
type RoundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip 执行自定义 HTTP 桩响应。
func (f RoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// ContractHandlerFunc 是带子测试上下文的 HTTP 桩处理函数，用于在 t.Run 子测试内安全执行断言。
type ContractHandlerFunc func(t *testing.T, req *http.Request) (*http.Response, error)

// Bind 将 ContractHandlerFunc 绑定到指定 *testing.T，适配 StubCommandHTTPClient 所需的 RoundTripFunc。
func (f ContractHandlerFunc) Bind(t *testing.T) RoundTripFunc {
	return func(req *http.Request) (*http.Response, error) {
		return f(t, req)
	}
}

// JSONResponse 构造标准 JSON HTTP 响应，简化 mock RoundTripper 编写。
func JSONResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// StubCommandHTTPClient 隔离 GITEE_TOKEN、GT_HOST、仓库作用域环境变量与默认配置目录，并替换 cmdruntime.NewCommandHTTPClient。
// 若调用方已提前通过 IsolateConfigDir / SetConfigDirFunc 指定隔离配置目录，则保留其配置不覆盖。
func StubCommandHTTPClient(t *testing.T, handler RoundTripFunc) {
	t.Helper()
	t.Setenv("GITEE_TOKEN", "test-token")
	t.Setenv("GT_HOST", "gitee.com")
	t.Setenv("GT_REPO", "")
	t.Setenv("GT_REPO_SCOPE_MODE", "")
	t.Setenv("GT_REPO_SCOPE_NAMESPACE", "")
	t.Setenv("GT_ENV_FILE", "")

	if config.Dir() == config.DefaultDir() {
		IsolateConfigDir(t)
	}

	originalHost := cmdruntime.CommandHost
	originalEnvFile := cmdruntime.CommandEnvFile
	originalFactory := cmdruntime.NewCommandHTTPClient
	cmdruntime.CommandHost = ""
	cmdruntime.CommandEnvFile = ""
	cmdruntime.NewCommandHTTPClient = func() *http.Client {
		return &http.Client{Transport: handler}
	}
	t.Cleanup(func() {
		cmdruntime.CommandHost = originalHost
		cmdruntime.CommandEnvFile = originalEnvFile
		cmdruntime.NewCommandHTTPClient = originalFactory
	})
}

// IsolateConfigDir 将 pkg/config 目录重定向到 t.TempDir()，避免读写宿主真实配置。
func IsolateConfigDir(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	config.SetConfigDirFunc(func() string {
		return tmpDir
	})
	t.Cleanup(func() {
		config.SetConfigDirFunc(config.DefaultDir)
	})
	return tmpDir
}

// ExecuteCommand 在内存缓冲区执行命令并返回 stdout、stderr 与原始错误。
func ExecuteCommand(root *cobra.Command, args ...string) (stdout, stderr string, err error) {
	outBuf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	root.SetOut(outBuf)
	root.SetErr(errBuf)
	root.SetArgs(args)
	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

// StubNoGitWorkTree 将 Git 工作区检测桩为不在 Git 仓库中，并在测试结束时恢复。
func StubNoGitWorkTree(t *testing.T) {
	t.Helper()
	orig := cmdruntime.GitIsInsideWorkTree
	cmdruntime.GitIsInsideWorkTree = func(context.Context) (bool, error) { return false, nil }
	t.Cleanup(func() {
		cmdruntime.GitIsInsideWorkTree = orig
	})
}

// AssertRequest 断言请求方法与路径完全匹配。
func AssertRequest(t *testing.T, req *http.Request, wantMethod, wantPath string) {
	t.Helper()
	if req.Method != wantMethod || req.URL.Path != wantPath {
		t.Fatalf("unexpected request: %s %s, want %s %s", req.Method, req.URL.Path, wantMethod, wantPath)
	}
}

// AssertQuery 断言请求的查询参数包含所有期望键值对。
func AssertQuery(t *testing.T, req *http.Request, want map[string]string) {
	t.Helper()
	q := req.URL.Query()
	for key, expected := range want {
		if got := q.Get(key); got != expected {
			t.Fatalf("query %q = %q, want %q (raw: %s)", key, got, expected, req.URL.RawQuery)
		}
	}
}

// DecodeJSONBody 读取并反序列化 JSON 请求体为 map。
func DecodeJSONBody(t *testing.T, req *http.Request) map[string]any {
	t.Helper()
	raw, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	return payload
}

// StaticJSONHandler 返回校验请求方法与路径后响应固定 JSON 的桩处理函数。
func StaticJSONHandler(wantMethod, wantPath string, status int, body string) ContractHandlerFunc {
	return func(t *testing.T, req *http.Request) (*http.Response, error) {
		t.Helper()
		AssertRequest(t, req, wantMethod, wantPath)
		return JSONResponse(status, body), nil
	}
}

// QueryJSONHandler 返回校验方法、路径与查询参数后响应固定 JSON 的桩处理函数。
func QueryJSONHandler(wantMethod, wantPath string, wantQuery map[string]string, status int, body string) ContractHandlerFunc {
	return func(t *testing.T, req *http.Request) (*http.Response, error) {
		t.Helper()
		AssertRequest(t, req, wantMethod, wantPath)
		AssertQuery(t, req, wantQuery)
		return JSONResponse(status, body), nil
	}
}

// StatusJSONHandler 返回不校验路径、直接响应固定状态码与 JSON 的桩处理函数。
func StatusJSONHandler(status int, body string) ContractHandlerFunc {
	return func(_ *testing.T, _ *http.Request) (*http.Response, error) {
		return JSONResponse(status, body), nil
	}
}
