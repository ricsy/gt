package cmdruntime

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

// CredentialTarget 描述 Windows 凭据管理器中的单条匹配记录。
type CredentialTarget struct {
	Target string `json:"target"`
	User   string `json:"user,omitempty"`
}

// AuthDoctorReport 汇总主机认证、Git 凭据与当前工作区远端诊断结果。
type AuthDoctorReport struct {
	Host                    string             `json:"host"`
	StoredAuth              config.HostAuth    `json:"stored_auth"`
	StoredAuthErr           string             `json:"stored_auth_error,omitempty"`
	CredentialHelper        string             `json:"credential_helper,omitempty"`
	CredentialHelperErr     string             `json:"credential_helper_error,omitempty"`
	GitCredential           config.HostAuth    `json:"git_credential"`
	GitCredentialErr        string             `json:"git_credential_error,omitempty"`
	CredentialTargets       []CredentialTarget `json:"credential_targets,omitempty"`
	CredentialTargetsErr    string             `json:"credential_targets_error,omitempty"`
	CurrentDirectoryIsRepo  bool               `json:"current_directory_is_repo"`
	CurrentDirectoryRepoErr string             `json:"current_directory_repo_error,omitempty"`
	OriginURL               string             `json:"origin_url,omitempty"`
	OriginURLErr            string             `json:"origin_url_error,omitempty"`
	OriginAccessOK          bool               `json:"origin_access_ok"`
	OriginAccessErr         string             `json:"origin_access_error,omitempty"`
	AuthUserMatchesGit      bool               `json:"auth_user_matches_git"`
	ReadyForHTTPSGit        bool               `json:"ready_for_https_git"`
}

// MaskToken 对令牌做首尾保留、中间打码的脱敏展示。
func MaskToken(token string) string {
	if token == "" {
		return ""
	}
	if len(token) <= 4 {
		return strings.Repeat("*", len(token))
	}
	return token[:2] + strings.Repeat("*", len(token)-4) + token[len(token)-2:]
}

var GitCredentialApprove = func(ctx context.Context, host, username, token string) error {
	payload := strings.Join([]string{
		"protocol=https",
		fmt.Sprintf("host=%s", host),
		fmt.Sprintf("username=%s", username),
		fmt.Sprintf("password=%s", token),
		"",
	}, "\n")

	if _, err := runGitCommand(ctx, strings.NewReader(payload), "credential", "approve"); err != nil {
		return fmt.Errorf("git credential approve failed: %w", err)
	}
	return nil
}

var GitCredentialFill = func(ctx context.Context, host string) (config.HostAuth, error) {
	output, err := runGitCommand(
		ctx,
		strings.NewReader(strings.Join([]string{
			"protocol=https",
			fmt.Sprintf("host=%s", host),
			"",
		}, "\n")),
		"credential",
		"fill",
	)
	if err != nil {
		return config.HostAuth{}, fmt.Errorf("git credential fill failed: %w", err)
	}

	result := config.HostAuth{}
	for _, line := range strings.Split(output, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch key {
		case "username":
			result.User = value
		case "password":
			result.Token = value
		}
	}

	if result.User == "" || result.Token == "" {
		return config.HostAuth{}, fmt.Errorf("git credential fill returned incomplete credentials")
	}
	return result, nil
}

var GitCredentialReject = func(ctx context.Context, host, username string) error {
	lines := []string{
		"protocol=https",
		fmt.Sprintf("host=%s", host),
	}
	if username != "" {
		lines = append(lines, fmt.Sprintf("username=%s", username))
	}
	lines = append(lines, "")

	_, err := runGitCommand(ctx, strings.NewReader(strings.Join(lines, "\n")), "credential", "reject")
	return err
}

var GitCredentialHelperGet = func(ctx context.Context) (string, error) {
	output, err := runGitCommand(ctx, nil, "config", "--get", "credential.helper")
	if err != nil {
		return "", err
	}
	return output, nil
}

var GitCredentialTargetsList = func(ctx context.Context, host string) ([]CredentialTarget, error) {
	if runtime.GOOS != "windows" {
		return nil, nil
	}

	output, err := runCmdkeyCommand(ctx, "/list")
	if err != nil {
		return nil, err
	}

	var targets []CredentialTarget
	var current *CredentialTarget
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(strings.ReplaceAll(rawLine, "\r", ""))
		if strings.HasPrefix(line, "Target:") {
			target := strings.TrimSpace(strings.TrimPrefix(line, "Target:"))
			if strings.Contains(target, host) {
				targets = append(targets, CredentialTarget{Target: target})
				current = &targets[len(targets)-1]
			} else {
				current = nil
			}
			continue
		}
		if current != nil && strings.HasPrefix(line, "User:") {
			current.User = strings.TrimSpace(strings.TrimPrefix(line, "User:"))
		}
	}
	return targets, nil
}

var GitCredentialTargetDelete = func(ctx context.Context, target string) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	_, err := runCmdkeyCommand(ctx, "/delete:"+target)
	return err
}

var GitLsRemote = func(ctx context.Context, target string) error {
	_, err := runGitCommand(ctx, nil, "ls-remote", target)
	return err
}

var GitRemoteGetURL = func(ctx context.Context, name string) (string, error) {
	return runGitCommand(ctx, nil, "remote", "get-url", name)
}

var GitRemoteSetURL = func(ctx context.Context, name, target string) error {
	_, err := runGitCommand(ctx, nil, "remote", "set-url", name, target)
	return err
}

var GitRemoteAdd = func(ctx context.Context, name, target string) error {
	_, err := runGitCommand(ctx, nil, "remote", "add", name, target)
	return err
}

var GitCurrentBranch = func(ctx context.Context) (string, error) {
	return runGitCommand(ctx, nil, "branch", "--show-current")
}

var GitPushUpstream = func(ctx context.Context, remote, branch string) error {
	_, err := runGitCommand(ctx, nil, "push", "-u", remote, branch)
	return err
}

var GitIsInsideWorkTree = func(ctx context.Context) (bool, error) {
	output, err := runGitCommand(ctx, nil, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		if strings.Contains(err.Error(), "not a git repository") {
			return false, nil
		}
		return false, err
	}
	return strings.TrimSpace(output) == "true", nil
}

// ToJSON 将诊断报告编码为格式化 JSON。
func (r AuthDoctorReport) ToJSON() (string, error) {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// RunAuthDoctor 检查指定主机的本地凭据、Git 凭据助手与当前仓库远端可达性；遇到上下文取消或超时时立即短路返回。
func RunAuthDoctor(ctx context.Context, host string) (AuthDoctorReport, error) {
	report := AuthDoctorReport{Host: host}
	if termErr := ContextTerminationError(ctx, nil); termErr != nil {
		return report, termErr
	}

	if stored, err := auth.GetAuth(host); err != nil {
		report.StoredAuthErr = err.Error()
	} else {
		stored.Token = MaskToken(stored.Token)
		report.StoredAuth = stored
	}

	if helper, err := GitCredentialHelperGet(ctx); err != nil {
		if termErr := ContextTerminationError(ctx, err); termErr != nil {
			return report, termErr
		}
		report.CredentialHelperErr = err.Error()
	} else {
		report.CredentialHelper = helper
	}

	if targets, err := GitCredentialTargetsList(ctx, host); err != nil {
		if termErr := ContextTerminationError(ctx, err); termErr != nil {
			return report, termErr
		}
		report.CredentialTargetsErr = err.Error()
	} else {
		report.CredentialTargets = targets
	}

	if credential, err := GitCredentialFill(ctx, host); err != nil {
		if termErr := ContextTerminationError(ctx, err); termErr != nil {
			return report, termErr
		}
		report.GitCredentialErr = err.Error()
	} else {
		credential.Token = MaskToken(credential.Token)
		report.GitCredential = credential
	}

	if inside, err := GitIsInsideWorkTree(ctx); err != nil {
		if termErr := ContextTerminationError(ctx, err); termErr != nil {
			return report, termErr
		}
		report.CurrentDirectoryRepoErr = err.Error()
	} else {
		report.CurrentDirectoryIsRepo = inside
	}

	if report.CurrentDirectoryIsRepo {
		if origin, err := GitRemoteGetURL(ctx, "origin"); err != nil {
			if termErr := ContextTerminationError(ctx, err); termErr != nil {
				return report, termErr
			}
			report.OriginURLErr = err.Error()
		} else {
			report.OriginURL = origin
			if err := GitLsRemote(ctx, origin); err != nil {
				if termErr := ContextTerminationError(ctx, err); termErr != nil {
					return report, termErr
				}
				report.OriginAccessErr = err.Error()
			} else {
				report.OriginAccessOK = true
			}
		}
	}

	report.AuthUserMatchesGit = report.StoredAuthErr == "" &&
		report.GitCredentialErr == "" &&
		report.StoredAuth.User != "" &&
		report.StoredAuth.User == report.GitCredential.User

	report.ReadyForHTTPSGit =
		report.StoredAuthErr == "" &&
			report.CredentialHelperErr == "" &&
			report.GitCredentialErr == "" &&
			report.AuthUserMatchesGit

	return report, nil
}

func runGitCommand(ctx context.Context, stdin *strings.Reader, args ...string) (string, error) {
	runCtx, cancel := SubprocessContext(ctx)
	defer cancel()
	cmd := exec.CommandContext(runCtx, "git", args...) // #nosec G204 -- invokes fixed git binary with structured subcommand args
	if stdin != nil {
		cmd.Stdin = stdin
	}
	return executeSubprocessOutput(runCtx, cmd)
}

func runCmdkeyCommand(ctx context.Context, args ...string) (string, error) {
	runCtx, cancel := SubprocessContext(ctx)
	defer cancel()
	cmd := exec.CommandContext(runCtx, "cmdkey", args...) // #nosec G204 -- invokes fixed Windows cmdkey binary without shell
	return executeSubprocessOutput(runCtx, cmd)
}

func executeSubprocessOutput(ctx context.Context, cmd *exec.Cmd) (string, error) {
	output, err := cmd.CombinedOutput()
	trimmed := strings.TrimSpace(string(output))
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			if trimmed == "" {
				return "", fmt.Errorf("%w: %w", ctxErr, err)
			}
			return "", fmt.Errorf("%w: %w: %s", ctxErr, err, trimmed)
		}
		if trimmed == "" {
			return "", err
		}
		return "", fmt.Errorf("%w: %s", err, trimmed)
	}
	return trimmed, nil
}
