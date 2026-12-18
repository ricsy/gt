package cmdruntime

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"unicode"

	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
	"github.com/ricsy/gt/pkg/util"
)

// RepoResolver 定义从单个仓库标志值解析 owner/repo 的函数签名。
type RepoResolver func(context.Context, string) (string, string, error)

// GetClient 使用显式上下文、当前解析主机与已保存凭据构造 API Client。
func GetClient(ctx context.Context) (*api.Client, error) {
	host, err := ResolveCommandHostStrict()
	if err != nil {
		return nil, err
	}
	token, err := auth.GetToken(host)
	if err != nil {
		return nil, fmt.Errorf("authentication required: %w", err)
	}
	return NewCommandAPIClient(ctx, host, token), nil
}

// ResolveRepoClientWith 使用自定义仓库解析器获取 owner、repo 与绑定上下文的已认证 Client。
func ResolveRepoClientWith(ctx context.Context, repoValue string, resolver RepoResolver) (string, string, *api.Client, error) {
	owner, repoName, err := resolver(ctx, repoValue)
	if err != nil {
		return "", "", nil, err
	}
	client, err := GetClient(ctx)
	if err != nil {
		return "", "", nil, err
	}
	return owner, repoName, client, nil
}

// ResolveRepoClient 使用默认优先级解析仓库并返回绑定上下文的已认证 Client。
func ResolveRepoClient(ctx context.Context, repoFlag string) (string, string, *api.Client, error) {
	return ResolveRepoClientWith(ctx, repoFlag, ResolveRepoFlag)
}

// ResolveOwnerRepo 统一解析 --owner (-o) 与 --repo (-r) 组合：
// 支持 --repo owner/repo、-o owner -r repo，以及缺省自动回落（GT_REPO -> git origin -> default_repo）。
func ResolveOwnerRepo(ctx context.Context, ownerFlag, repoFlag string) (string, string, error) {
	ownerFlag = strings.TrimSpace(ownerFlag)
	repoFlag = strings.TrimSpace(repoFlag)

	if strings.Contains(repoFlag, "/") {
		owner, repoName, err := ResolveRepo(repoFlag)
		if err != nil {
			return "", "", err
		}
		if ownerFlag != "" && !strings.EqualFold(ownerFlag, owner) {
			return "", "", fmt.Errorf("--owner (%s) conflicts with --repo (%s)", ownerFlag, repoFlag)
		}
		return owner, repoName, nil
	}

	if ownerFlag != "" {
		if repoFlag == "" {
			return "", "", fmt.Errorf("--repo is required when --owner is specified")
		}
		return ResolveRepo(ownerFlag + "/" + repoFlag)
	}

	if repoFlag != "" {
		return ResolveRepo(repoFlag)
	}

	return ResolveRepoFlag(ctx, "")
}

// ResolveOwnerRepoClient 统一解析 --owner/-o 与 --repo/-r 并返回绑定上下文的已认证 Client。
func ResolveOwnerRepoClient(ctx context.Context, ownerFlag, repoFlag string) (string, string, *api.Client, error) {
	owner, repoName, err := ResolveOwnerRepo(ctx, ownerFlag, repoFlag)
	if err != nil {
		return "", "", nil, err
	}
	client, err := GetClient(ctx)
	if err != nil {
		return "", "", nil, err
	}
	return owner, repoName, client, nil
}

// ValidateExplicitOwnerRepo 在 --dry-run / Validate 阶段零网络校验显式传入的 --owner/-o 与 --repo/-r 组合。
// 若两参均为空则放行留待执行期自动解析；若任一参数非空则严格校验冲突、孤立 --owner、非法路径段及作用域限制。
func ValidateExplicitOwnerRepo(ownerFlag, repoFlag string) error {
	if strings.TrimSpace(ownerFlag) == "" && strings.TrimSpace(repoFlag) == "" {
		return nil
	}
	_, _, err := ResolveOwnerRepo(context.Background(), ownerFlag, repoFlag)
	return err
}

// FormatRepoTarget 统一格式化计划摘要展示的仓库目标文本，避免出现 owner/owner/repo 重复拼接。
func FormatRepoTarget(ownerFlag, repoFlag string) string {
	owner := strings.TrimSpace(ownerFlag)
	repo := strings.TrimSpace(repoFlag)
	if strings.Contains(repo, "/") {
		return repo
	}
	if owner != "" && repo != "" {
		return owner + "/" + repo
	}
	if repo != "" {
		return repo
	}
	if owner != "" {
		return owner
	}
	return "current repository"
}

// ResolveCommandHostStrict 按 --host -> GT_HOST -> default_host -> config.DefaultHost 严格解析并校验主机。
// 当 config.yml 读取返回非 os.IsNotExist 错误时 fail-closed 返回错误，绝不静默回落公网默认主机。
func ResolveCommandHostStrict() (string, error) {
	host := ""
	if CommandHost != "" {
		host = CommandHost
	} else if envHost := os.Getenv("GT_HOST"); envHost != "" {
		host = envHost
	} else {
		cfg, err := config.LoadConfig()
		if err != nil && !os.IsNotExist(err) {
			return "", fmt.Errorf("failed to load config: %w", err)
		}
		if cfg != nil && cfg.DefaultHost != "" {
			host = cfg.DefaultHost
		} else {
			host = config.DefaultHost
		}
	}

	if err := config.ValidateHost(host); err != nil {
		return "", err
	}
	return host, nil
}

// ResolveCommandHost 按 --host -> GT_HOST -> default_host -> config.DefaultHost 解析主机。
func ResolveCommandHost() string {
	if CommandHost != "" {
		return CommandHost
	}
	if envHost := os.Getenv("GT_HOST"); envHost != "" {
		return envHost
	}
	cfg, err := config.LoadConfig()
	if err == nil && cfg.DefaultHost != "" {
		return cfg.DefaultHost
	}
	return config.DefaultHost
}

// ResolveRepoFlag 按 flag -> GT_REPO -> git origin -> default_repo 解析仓库。
func ResolveRepoFlag(ctx context.Context, repoFlag string) (owner, repoName string, err error) {
	repo := repoFlag
	if repo == "" {
		repo = os.Getenv("GT_REPO")
	}
	if repo == "" {
		host, hostErr := ResolveCommandHostStrict()
		if hostErr != nil {
			return "", "", hostErr
		}
		repo, err = ResolveRepoFromGitRemote(ctx, host)
		if err != nil {
			return "", "", err
		}
	}
	if repo == "" {
		cfg, loadErr := config.LoadConfig()
		if loadErr != nil && !os.IsNotExist(loadErr) {
			return "", "", fmt.Errorf("failed to load config: %w", loadErr)
		}
		if cfg != nil && cfg.DefaultRepo != "" {
			repo = cfg.DefaultRepo
		}
	}
	return ResolveRepo(repo)
}

// ResolveRepo 解析并校验 owner/repo 字符串，无 owner 时按作用域或默认 owner 补全。
func ResolveRepo(repo string) (owner, repoName string, err error) {
	if repo == "" {
		return "", "", fmt.Errorf("repo is required: use --repo, set GT_REPO, or configure default_repo")
	}

	if !strings.Contains(repo, "/") {
		defaultOwner, err := ResolveDefaultRepoOwner()
		if err != nil {
			return "", "", err
		}
		if defaultOwner == "" {
			return "", "", fmt.Errorf("owner is required: use owner/repo, configure default_owner, or enter repo scope mode")
		}
		owner = defaultOwner
		repoName = repo
	} else {
		owner, repoName = util.SplitOwnerRepo(repo)
	}

	if owner == "" || repoName == "" {
		return "", "", fmt.Errorf("invalid repo format: owner/repo expected")
	}
	if err := validateRepoSegment("owner", owner); err != nil {
		return "", "", err
	}
	if err := validateRepoSegment("repo", repoName); err != nil {
		return "", "", err
	}
	if err := EnforceRepoScopeOwner(owner); err != nil {
		return "", "", err
	}
	return owner, repoName, nil
}

func validateRepoSegment(label, value string) error {
	if value == "" {
		return fmt.Errorf("invalid %s: must not be empty", label)
	}
	if strings.Contains(value, "..") {
		return fmt.Errorf("invalid %s %q: must not contain '..'", label, value)
	}
	if strings.ContainsAny(value, "?#/\\") {
		return fmt.Errorf("invalid %s %q: contains forbidden character", label, value)
	}
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("invalid %s %q: contains whitespace or control character", label, value)
		}
	}
	return nil
}

// ResolveRepoFromGitRemote 从当前工作树 origin 远端地址解析同主机的 owner/repo。
func ResolveRepoFromGitRemote(ctx context.Context, host string) (string, error) {
	if termErr := ContextTerminationError(ctx, nil); termErr != nil {
		return "", termErr
	}
	insideWorkTree, err := GitIsInsideWorkTree(ctx)
	if termErr := ContextTerminationError(ctx, err); termErr != nil {
		return "", termErr
	}
	if err != nil || !insideWorkTree {
		return "", nil
	}
	originURL, err := GitRemoteGetURL(ctx, "origin")
	if termErr := ContextTerminationError(ctx, err); termErr != nil {
		return "", termErr
	}
	if err != nil {
		return "", nil
	}
	return ParseRepoFromRemoteURL(originURL, host)
}

// ContextTerminationError 在上下文已取消/超时或错误链包含取消/超时信号时返回对应错误。
func ContextTerminationError(ctx context.Context, err error) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	return nil
}

// ParseRepoFromRemoteURL 解析与预期主机匹配的 HTTPS 或 SSH 远端仓库路径。
func ParseRepoFromRemoteURL(remoteURL, expectedHost string) (string, error) {
	remoteURL = strings.TrimSpace(remoteURL)
	expectedHost = strings.TrimSpace(expectedHost)
	if remoteURL == "" || expectedHost == "" {
		return "", nil
	}

	if strings.HasPrefix(remoteURL, "git@") {
		parts := strings.SplitN(strings.TrimPrefix(remoteURL, "git@"), ":", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], expectedHost) {
			return "", nil
		}
		return normalizeRemoteRepoPath(parts[1]), nil
	}

	parsed, err := url.Parse(remoteURL)
	if err != nil {
		return "", nil
	}
	if !strings.EqualFold(parsed.Hostname(), expectedHost) {
		return "", nil
	}
	return normalizeRemoteRepoPath(parsed.Path), nil
}

func normalizeRemoteRepoPath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.TrimPrefix(path, "/")
	path = strings.TrimSuffix(path, ".git")
	if strings.Count(path, "/") != 1 {
		return ""
	}
	return path
}
