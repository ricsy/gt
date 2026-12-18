package auth

import (
	"errors"
	"os"
	"strings"
	"sync"

	"github.com/ricsy/gt/pkg/config"
)

// ErrNotLoggedIn is returned when no authentication is found for the host
var ErrNotLoggedIn = errors.New("not logged in")

// Login saves authentication info for a host
func Login(host, token, username string) error {
	defer invalidateAuthCache()

	var previousUser string
	if err := config.UpdateHosts(func(hosts map[string]config.HostAuth) (bool, error) {
		previousUser = hosts[host].User
		hosts[host] = config.HostAuth{
			Token: token,
			User:  username,
		}
		return true, nil
	}); err != nil {
		return err
	}

	if previousUser != "" && previousUser != username {
		if err := config.UpdateConfig(func(cfg *config.Config) (bool, error) {
			updated := false
			if cfg.DefaultRepo != "" {
				cfg.DefaultRepo = ""
				updated = true
			}
			if cfg.DefaultOwner != "" {
				cfg.DefaultOwner = ""
				updated = true
			}
			return updated, nil
		}); err != nil {
			return err
		}
	}

	return nil
}

// Logout removes authentication info for a host
func Logout(host string) error {
	defer invalidateAuthCache()

	return config.UpdateHosts(func(hosts map[string]config.HostAuth) (bool, error) {
		if _, exists := hosts[host]; !exists {
			return false, nil
		}
		delete(hosts, host)
		return true, nil
	})
}

// CurrentUser returns the logged-in username for the host
func CurrentUser(host string) (string, error) {
	auth, err := GetAuth(host)
	if err != nil {
		return "", err
	}
	return auth.User, nil
}

// IsLoggedIn checks if the host has authentication info
func IsLoggedIn(host string) bool {
	_, err := GetAuth(host)
	return err == nil
}

// GetToken returns the token for the host
func GetToken(host string) (string, error) {
	if token := strings.TrimSpace(os.Getenv("GITEE_TOKEN")); token != "" {
		return token, nil
	}
	auth, err := GetAuth(host)
	if err != nil {
		return "", err
	}
	return auth.Token, nil
}

// GetAuthWithSource 返回指定主机的认证信息及来源（"env" 或 "stored"）。
// 当使用 GITEE_TOKEN 环境变量时，不从 hosts.yml 猜测历史用户名，避免跨账号误归因。
func GetAuthWithSource(host string) (config.HostAuth, string, error) {
	if token := strings.TrimSpace(os.Getenv("GITEE_TOKEN")); token != "" {
		return config.HostAuth{Token: token}, "env", nil
	}

	stored, err := GetAuth(host)
	if err != nil {
		return config.HostAuth{}, "", err
	}
	return stored, "stored", nil
}

var (
	authCache    map[string]config.HostAuth
	authCacheMu  sync.RWMutex
	authCacheErr error
)

func loadCachedHosts() (map[string]config.HostAuth, error) {
	authCacheMu.RLock()
	if authCache != nil {
		hosts := authCache
		authCacheMu.RUnlock()
		return hosts, nil
	}
	authCacheMu.RUnlock()

	authCacheMu.Lock()
	defer authCacheMu.Unlock()

	if authCache != nil {
		return authCache, nil
	}

	authCache, authCacheErr = config.LoadHosts()
	if authCacheErr != nil {
		return nil, authCacheErr
	}
	return authCache, nil
}

// GetAuth returns the HostAuth for the host (cached)
func GetAuth(host string) (config.HostAuth, error) {
	hosts, err := loadCachedHosts()
	if err != nil {
		return config.HostAuth{}, err
	}

	auth, ok := hosts[host]
	if !ok || auth.Token == "" {
		return config.HostAuth{}, ErrNotLoggedIn
	}

	return auth, nil
}

// invalidateAuthCache clears the auth cache (call after login/logout)
func invalidateAuthCache() {
	authCacheMu.Lock()
	authCache = nil
	authCacheErr = nil
	authCacheMu.Unlock()
}
