// Package cmdruntime 提供各命令子包共享的运行时配置、API Client 工厂、仓库解析与 Git 诊断能力。
package cmdruntime

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/config"
)

var (
	// RequestTimeout 控制当前命令调用使用的 HTTP 请求与子进程超时时长。
	RequestTimeout = api.DefaultTimeout
	// CommandHost 保存由全局 --host 传入的主机覆盖值。
	CommandHost string
	// CommandEnvFile 保存由全局 --env-file 传入的环境文件路径。
	CommandEnvFile string
)

// EffectiveTimeout 返回当前生效的超时时长，非正值时回退到默认超时。
func EffectiveTimeout() time.Duration {
	if RequestTimeout > 0 {
		return RequestTimeout
	}
	return api.DefaultTimeout
}

// SubprocessContext 基于显式父上下文派生带超时边界的子进程上下文。
func SubprocessContext(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	if _, hasDeadline := parent.Deadline(); hasDeadline {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, EffectiveTimeout())
}

// NewCommandAPIClient 使用显式上下文与当前超时设置构造已认证 API Client。
func NewCommandAPIClient(ctx context.Context, host, token string) *api.Client {
	client := api.NewClientWithTimeout(host, token, RequestTimeout).WithContext(ctx)
	client.HTTPClient = NewCommandHTTPClient()
	return client
}

// NewCommandHTTPClient 使用当前超时设置构造标准 HTTP Client。
var NewCommandHTTPClient = func() *http.Client {
	return &http.Client{Timeout: EffectiveTimeout()}
}

// ResolveCommandEnvFile 按 --env-file 优先、GT_ENV_FILE 其次的顺序解析环境文件路径。
func ResolveCommandEnvFile() string {
	if CommandEnvFile != "" {
		return CommandEnvFile
	}
	return strings.TrimSpace(os.Getenv("GT_ENV_FILE"))
}

// LoadCommandEnvFile 加载解析后的环境文件。
func LoadCommandEnvFile() error {
	return config.LoadEnvFile(ResolveCommandEnvFile())
}
