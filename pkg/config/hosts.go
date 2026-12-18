package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

// HostAuth holds authentication info for a host
type HostAuth struct {
	Token string `yaml:"token" json:"token,omitempty"`
	User  string `yaml:"user" json:"user,omitempty"`
}

const (
	DefaultHost        = "gitee.com"
	URLSchemeSeparator = "://"
	HTTPSURLPrefix     = "https://"
)

// ValidateHost 校验主机名是否为合法的纯 hostname（或 IP）加可选 :port，拒绝 scheme、用户信息、路径、查询、片段、空白及控制字符。
func ValidateHost(host string) error {
	if host == "" {
		return fmt.Errorf("invalid host: host is empty")
	}
	for _, r := range host {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("invalid host %q: contains whitespace or control character", host)
		}
	}
	if strings.Contains(host, URLSchemeSeparator) || strings.ContainsAny(host, "@/?#\\") {
		return fmt.Errorf("invalid host %q: must be hostname with optional :port", host)
	}

	hostname := host
	switch {
	case strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]"):
		ipStr := host[1 : len(host)-1]
		if ip := net.ParseIP(ipStr); ip == nil || !strings.Contains(ipStr, ":") {
			return fmt.Errorf("invalid host %q: invalid IPv6 address", host)
		}
		hostname = ipStr
	case strings.Contains(host, ":"):
		h, portStr, err := net.SplitHostPort(host)
		if err != nil {
			return fmt.Errorf("invalid host %q: %w", host, err)
		}
		if h == "" || portStr == "" {
			return fmt.Errorf("invalid host %q: empty hostname or port", host)
		}
		for i := 0; i < len(portStr); i++ {
			if portStr[i] < '0' || portStr[i] > '9' {
				return fmt.Errorf("invalid host %q: invalid port %q", host, portStr)
			}
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("invalid host %q: port out of range", host)
		}
		hostname = h
	}

	if ip := net.ParseIP(hostname); ip == nil {
		if len(hostname) > 253 || strings.HasPrefix(hostname, ".") || strings.HasSuffix(hostname, ".") {
			return fmt.Errorf("invalid host %q: invalid hostname", host)
		}
		for _, label := range strings.Split(hostname, ".") {
			if len(label) == 0 || len(label) > 63 {
				return fmt.Errorf("invalid host %q: invalid hostname label", host)
			}
			if label[0] == '-' || label[len(label)-1] == '-' {
				return fmt.Errorf("invalid host %q: hostname label cannot start or end with '-'", host)
			}
			for i := 0; i < len(label); i++ {
				if !isHostnameLabelChar(label[i]) {
					return fmt.Errorf("invalid host %q: invalid character in hostname", host)
				}
			}
		}
	}

	parsed, err := url.Parse(HTTPSURLPrefix + host)
	if err != nil || parsed.Host != host || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("invalid host %q: malformed host", host)
	}
	return nil
}

func isHostnameLabelChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-'
}

// APIURL returns the base API URL for a given host.
func APIURL(host string) string {
	return WebURL(host) + "/api/v5"
}

// WebURL returns the browser-facing base URL for a given host.
func WebURL(host string) string {
	return HTTPSURLPrefix + host
}

// RepoGitHTTPSURL returns the HTTPS clone URL for a repository.
func RepoGitHTTPSURL(host, owner, repo string) string {
	return fmt.Sprintf("%s/%s/%s.git", WebURL(host), owner, repo)
}

func RepoGitSSHURL(host, owner, repo string) string {
	return fmt.Sprintf("git@%s:%s/%s.git", host, owner, repo)
}
