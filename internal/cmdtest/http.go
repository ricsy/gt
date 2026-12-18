package cmdtest

import (
	"bytes"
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
