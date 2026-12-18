package cmdruntime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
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
	runes := []rune(token)
	if len(runes) <= 4 {
		return strings.Repeat("*", len(runes))
	}
	return string(runes[:2]) + strings.Repeat("*", len(runes)-4) + string(runes[len(runes)-2:])
}

func validateGitCredentialField(name, value string) error {
	if strings.ContainsAny(value, "\r\n\x00") {
		return fmt.Errorf("invalid git credential %s: must not contain CR, LF, or NUL", name)
	}
	return nil
}

func validateGitPositionalArg(name, value string) error {
	if value == "" {
		return fmt.Errorf("invalid git %s: must not be empty", name)
	}
	if strings.HasPrefix(value, "-") {
		return fmt.Errorf("invalid git %s %q: must not start with '-'", name, value)
	}
	if strings.ContainsAny(value, "\r\n\x00") {
		return fmt.Errorf("invalid git %s: must not contain CR, LF, or NUL", name)
	}
	return nil
}

var (
	execGitCommand    = runGitCommand
	execCmdkeyCommand = runCmdkeyCommand
)

var GitCredentialApprove = func(ctx context.Context, host, username, token string) error {
	if err := validateGitCredentialField("host", host); err != nil {
		return err
	}
	if err := validateGitCredentialField("username", username); err != nil {
		return err
	}
	if err := validateGitCredentialField("token", token); err != nil {
		return err
	}

	payload := strings.Join([]string{
		"protocol=https",
		fmt.Sprintf("host=%s", host),
		fmt.Sprintf("username=%s", username),
		fmt.Sprintf("password=%s", token),
		"",
	}, "\n")

	if _, err := execGitCommand(ctx, strings.NewReader(payload), "credential", "approve"); err != nil {
		return fmt.Errorf("git credential approve failed: %w", err)
	}
	return nil
}

var GitCredentialFill = func(ctx context.Context, host string) (config.HostAuth, error) {
	if err := validateGitCredentialField("host", host); err != nil {
		return config.HostAuth{}, err
	}

	output, err := execGitCommand(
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
		line = strings.TrimSuffix(line, "\r")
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
	if err := validateGitCredentialField("host", host); err != nil {
		return err
	}
	if err := validateGitCredentialField("username", username); err != nil {
		return err
	}

	lines := []string{
		"protocol=https",
		fmt.Sprintf("host=%s", host),
	}
	if username != "" {
		lines = append(lines, fmt.Sprintf("username=%s", username))
	}
	lines = append(lines, "")

	_, err := execGitCommand(ctx, strings.NewReader(strings.Join(lines, "\n")), "credential", "reject")
	return err
}

var GitCredentialHelperGet = func(ctx context.Context) (string, error) {
	output, err := execGitCommand(ctx, nil, "config", "--get", "credential.helper")
	if err != nil {
		return "", err
	}
	return output, nil
}

var GitCredentialTargetsList = func(ctx context.Context, host string) ([]CredentialTarget, error) {
	if runtime.GOOS != "windows" {
		return nil, nil
	}

	output, err := execCmdkeyCommand(ctx, "/list")
	if err != nil {
		return nil, err
	}

	return parseCmdkeyTargets(output, host), nil
}

func parseCmdkeyTargets(output, expectedHost string) []CredentialTarget {
	var targets []CredentialTarget
	var current *CredentialTarget
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(strings.ReplaceAll(rawLine, "\r", ""))
		if strings.HasPrefix(line, "Target:") {
			target := strings.TrimSpace(strings.TrimPrefix(line, "Target:"))
			if matchCredentialTargetHost(target, expectedHost) {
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
	return targets
}

func matchCredentialTargetHost(target, expectedHost string) bool {
	expectedHost = strings.TrimSpace(expectedHost)
	if expectedHost == "" {
		return false
	}
	expectedURL, err := url.Parse(config.HTTPSURLPrefix + expectedHost)
	if err != nil || expectedURL.Hostname() == "" {
		return false
	}
	expectedHostname := expectedURL.Hostname()
	expectedPort := expectedURL.Port()

	candidate := strings.TrimSpace(target)
	if candidate == "" {
		return false
	}
	if idx := strings.Index(candidate, ":target="); idx >= 0 {
		prefix := candidate[:idx]
		if !strings.Contains(prefix, config.URLSchemeSeparator) {
			candidate = candidate[idx+len(":target="):]
		}
	}
	if len(candidate) >= 4 && strings.EqualFold(candidate[:4], "git:") {
		candidate = candidate[4:]
	}

	var parsed *url.URL
	if strings.Contains(candidate, config.URLSchemeSeparator) {
		parsed, err = url.Parse(candidate)
		if err != nil {
			return false
		}
	} else {
		parsed, err = url.Parse(config.HTTPSURLPrefix + candidate)
		if err != nil {
			return false
		}
	}

	if !strings.EqualFold(parsed.Hostname(), expectedHostname) {
		return false
	}
	parsedPort := parsed.Port()
	if expectedPort != "" {
		return parsedPort == expectedPort
	}
	if parsedPort == "" {
		return true
	}
	return strings.EqualFold(parsed.Scheme, "https") && parsedPort == "443"
}

var GitCredentialTargetDelete = func(ctx context.Context, target string) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	_, err := execCmdkeyCommand(ctx, "/delete:"+target)
	return err
}

var GitLsRemote = func(ctx context.Context, target string) error {
	if err := validateGitPositionalArg("target", target); err != nil {
		return err
	}
	_, err := execGitCommand(ctx, nil, "ls-remote", "--", target)
	return err
}

var GitRemoteGetURL = func(ctx context.Context, name string) (string, error) {
	if err := validateGitPositionalArg("remote name", name); err != nil {
		return "", err
	}
	return execGitCommand(ctx, nil, "remote", "get-url", "--", name)
}

var GitRemoteSetURL = func(ctx context.Context, name, target string) error {
	if err := validateGitPositionalArg("remote name", name); err != nil {
		return err
	}
	if err := validateGitPositionalArg("remote url", target); err != nil {
		return err
	}
	_, err := execGitCommand(ctx, nil, "remote", "set-url", "--", name, target)
	return err
}

var GitRemoteAdd = func(ctx context.Context, name, target string) error {
	if err := validateGitPositionalArg("remote name", name); err != nil {
		return err
	}
	if err := validateGitPositionalArg("remote url", target); err != nil {
		return err
	}
	_, err := execGitCommand(ctx, nil, "remote", "add", "--", name, target)
	return err
}

var GitCurrentBranch = func(ctx context.Context) (string, error) {
	return execGitCommand(ctx, nil, "branch", "--show-current")
}

var GitPushUpstream = func(ctx context.Context, remote, branch string) error {
	if err := validateGitPositionalArg("remote", remote); err != nil {
		return err
	}
	if err := validateGitPositionalArg("branch", branch); err != nil {
		return err
	}
	_, err := execGitCommand(ctx, nil, "push", "-u", "--", remote, branch)
	return err
}

var GitIsInsideWorkTree = func(ctx context.Context) (bool, error) {
	output, err := execGitCommand(ctx, nil, "rev-parse", "--is-inside-work-tree")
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

func buildGitCommand(ctx context.Context, stdin *strings.Reader, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...) // #nosec G204 -- invokes fixed git binary with structured subcommand args
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	if stdin != nil {
		cmd.Stdin = stdin
	}
	return cmd
}

func runGitCommand(ctx context.Context, stdin *strings.Reader, args ...string) (string, error) {
	runCtx, cancel := SubprocessContext(ctx)
	defer cancel()
	cmd := buildGitCommand(runCtx, stdin, args...)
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
