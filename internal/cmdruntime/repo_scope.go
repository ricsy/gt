package cmdruntime

import (
	"fmt"
	"os"
	"strings"

	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

const (
	RepoScopeModeNone     = ""
	RepoScopeModePersonal = "personal"
	RepoScopeModeOrg      = "org"
)

// RepoScope 描述仓库操作的命名空间锁定状态。
type RepoScope struct {
	Mode      string
	Namespace string
}

// LoadRepoScope 按环境变量优先、配置文件其次的顺序加载当前仓库作用域。
func LoadRepoScope() (RepoScope, error) {
	if envMode := strings.TrimSpace(os.Getenv("GT_REPO_SCOPE_MODE")); envMode != "" {
		scope := RepoScope{
			Mode:      envMode,
			Namespace: strings.TrimSpace(os.Getenv("GT_REPO_SCOPE_NAMESPACE")),
		}
		switch scope.Mode {
		case RepoScopeModePersonal:
			scope.Namespace = ""
			return scope, nil
		case RepoScopeModeOrg:
			if scope.Namespace == "" {
				return RepoScope{}, fmt.Errorf("repo scope mode org requires GT_REPO_SCOPE_NAMESPACE")
			}
			return scope, nil
		default:
			return RepoScope{}, fmt.Errorf("invalid repo scope mode: %s", scope.Mode)
		}
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		return RepoScope{}, err
	}

	scope := RepoScope{
		Mode:      strings.TrimSpace(cfg.RepoScopeMode),
		Namespace: strings.TrimSpace(cfg.RepoScopeNamespace),
	}

	switch scope.Mode {
	case RepoScopeModeNone, RepoScopeModePersonal:
		scope.Namespace = ""
		return scope, nil
	case RepoScopeModeOrg:
		if scope.Namespace == "" {
			return RepoScope{}, fmt.Errorf("repo scope mode org requires repo_scope_namespace")
		}
		return scope, nil
	default:
		return RepoScope{}, fmt.Errorf("invalid repo scope mode: %s", scope.Mode)
	}
}

// ResolvePersonalRepoOwner 返回当前已认证用户的登录名。
func ResolvePersonalRepoOwner() (string, error) {
	host, err := ResolveCommandHostStrict()
	if err != nil {
		return "", err
	}
	authInfo, err := auth.GetAuth(host)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(authInfo.User) == "" {
		return "", fmt.Errorf("authenticated user is empty")
	}
	return strings.TrimSpace(authInfo.User), nil
}

// ResolveScopedRepoOwner 返回当前锁定作用域对应的 owner（未锁定时为空）。
func ResolveScopedRepoOwner() (string, error) {
	scope, err := LoadRepoScope()
	if err != nil {
		return "", err
	}

	switch scope.Mode {
	case RepoScopeModeNone:
		return "", nil
	case RepoScopeModePersonal:
		return ResolvePersonalRepoOwner()
	case RepoScopeModeOrg:
		return scope.Namespace, nil
	default:
		return "", fmt.Errorf("invalid repo scope mode: %s", scope.Mode)
	}
}

// ResolveDefaultRepoOwner 解析默认 owner（优先锁定作用域，其次 default_owner 配置）。
func ResolveDefaultRepoOwner() (string, error) {
	scopedOwner, err := ResolveScopedRepoOwner()
	if err != nil {
		return "", err
	}
	if scopedOwner != "" {
		return scopedOwner, nil
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(cfg.DefaultOwner), nil
}

// EnforceRepoScopeOwner 校验请求的 owner 是否落在当前激活作用域内。
func EnforceRepoScopeOwner(owner string) error {
	scopedOwner, err := ResolveScopedRepoOwner()
	if err != nil {
		return err
	}
	if scopedOwner == "" || owner == "" || owner == scopedOwner {
		return nil
	}
	return fmt.Errorf("repo scope is locked to %s; requested owner %s is outside the active scope", scopedOwner, owner)
}

// ResolveRepoCreateNamespace 根据作用域规则解析建仓目标命名空间。
func ResolveRepoCreateNamespace(explicitNamespace string) (string, error) {
	namespace := strings.TrimSpace(explicitNamespace)
	scope, err := LoadRepoScope()
	if err != nil {
		return "", err
	}

	switch scope.Mode {
	case RepoScopeModeNone:
		return namespace, nil
	case RepoScopeModePersonal:
		if namespace != "" {
			personalOwner, err := ResolvePersonalRepoOwner()
			if err != nil {
				return "", err
			}
			if namespace != personalOwner {
				return "", fmt.Errorf("repo scope is personal; namespace %s is outside the active scope", namespace)
			}
		}
		return namespace, nil
	case RepoScopeModeOrg:
		if namespace != "" && namespace != scope.Namespace {
			return "", fmt.Errorf("repo scope is locked to org %s; namespace %s is outside the active scope", scope.Namespace, namespace)
		}
		return scope.Namespace, nil
	default:
		return "", fmt.Errorf("invalid repo scope mode: %s", scope.Mode)
	}
}

// DescribeRepoScope 返回人类可读的作用域描述文本。
func DescribeRepoScope(scope RepoScope) string {
	switch scope.Mode {
	case RepoScopeModePersonal:
		return RepoScopeModePersonal
	case RepoScopeModeOrg:
		return fmt.Sprintf("%s:%s", RepoScopeModeOrg, scope.Namespace)
	default:
		return "none"
	}
}
