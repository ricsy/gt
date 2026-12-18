package cmdruntime

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	// EnvInternalGitAskPass 启用 gt 内置无壳 GIT_ASKPASS 响应模式。
	EnvInternalGitAskPass = "GT_INTERNAL_GIT_ASKPASS" // #nosec G101 -- environment variable name, not a credential value
	// EnvGitUsername 传递内置 GIT_ASKPASS 所需的用户名。
	EnvGitUsername = "GT_GIT_USERNAME"
	// EnvGitPassword 传递内置 GIT_ASKPASS 所需的密码或令牌。
	EnvGitPassword = "GT_GIT_PASSWORD" // #nosec G101 -- environment variable name, not a credential value
)

// ValidateGitCredentialValue 拒绝包含 CR、LF 或 NUL 的 Git 凭据字段值，避免协议注入或截断。
func ValidateGitCredentialValue(field, value string) error {
	if strings.ContainsAny(value, "\r\n\x00") {
		return fmt.Errorf("invalid git %s: must not contain CR, LF, or NUL", field)
	}
	return nil
}

// ResolveGitAskPassResponse 根据 Git 传入的提示前缀返回对应用户名或密码。
// 仅按提示词前缀匹配 "username"（忽略大小写），避免 URL 路径中包含 "username" 子串时把用户名误作密码。
func ResolveGitAskPassResponse(prompt, username, password string) (string, error) {
	if err := ValidateGitCredentialValue("username", username); err != nil {
		return "", err
	}
	if err := ValidateGitCredentialValue("password", password); err != nil {
		return "", err
	}

	normalized := strings.ToLower(strings.TrimSpace(prompt))
	if strings.HasPrefix(normalized, "username") {
		return username, nil
	}
	return password, nil
}

// HandleInternalGitAskPass 在检测到 GT_INTERNAL_GIT_ASKPASS=1 时直接响应 Git 的 askpass 提示。
// 该路径绕过 cmd.exe/sh 临时脚本与 Cobra 命令树，彻底消除 Windows AutoRun 污染与批处理注入。
func HandleInternalGitAskPass(args []string, stdout io.Writer) (bool, int) {
	if os.Getenv(EnvInternalGitAskPass) != "1" {
		return false, 0
	}
	prompt := ""
	if len(args) > 0 {
		prompt = args[0]
	}
	response, err := ResolveGitAskPassResponse(prompt, os.Getenv(EnvGitUsername), os.Getenv(EnvGitPassword))
	if err != nil {
		return true, 1
	}
	if stdout == nil {
		stdout = os.Stdout
	}
	if _, err := io.WriteString(stdout, response+"\n"); err != nil {
		return true, 1
	}
	return true, 0
}
