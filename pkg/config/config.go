package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/ricsy/command-surface-go/statefile"
	"go.yaml.in/yaml/v4"
)

const (
	configDirName  = "gt"
	hostsFileName  = "hosts.yml"
	configFileName = "config.yml"
)

// DefaultDir is the actual implementation of Dir.
func DefaultDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.Getenv("HOME")
	}
	return filepath.Join(home, ".config", configDirName)
}

// configDirFunc is the Dir implementation (can be overridden for testing)
var configDirFunc = DefaultDir

// SetConfigDirFunc overrides Dir for testing
func SetConfigDirFunc(fn func() string) {
	configDirFunc = fn
}

// Dir returns the gt config directory path (~/.config/gt)
func Dir() string {
	return configDirFunc()
}

// HostsFile returns the hosts.yml path
func HostsFile() string {
	return filepath.Join(Dir(), hostsFileName)
}

// File returns the config.yml path
func File() string {
	return filepath.Join(Dir(), configFileName)
}

// LoadHosts reads and parses hosts.yml
func LoadHosts() (map[string]HostAuth, error) {
	data, err := os.ReadFile(HostsFile())
	if err != nil {
		if os.IsNotExist(err) {
			return defaultHosts(), nil
		}
		return nil, err
	}

	var hosts map[string]HostAuth
	if err := yaml.Unmarshal(data, &hosts); err != nil {
		return nil, err
	}

	if hosts == nil {
		return defaultHosts(), nil
	}

	return hosts, nil
}

// SaveHosts writes hosts to hosts.yml
func SaveHosts(hosts map[string]HostAuth) error {
	data, err := yaml.Marshal(hosts)
	if err != nil {
		return err
	}

	return writeStateFile(HostsFile(), data)
}

// LoadConfig reads and parses config.yml
func LoadConfig() (*Config, error) {
	data, err := os.ReadFile(File())
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if strings.TrimSpace(cfg.DefaultHost) == "" {
		cfg.DefaultHost = DefaultHost
	}

	return &cfg, nil
}

// SaveConfig writes config to config.yml
func SaveConfig(cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return writeStateFile(File(), data)
}

func writeStateFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	ctx := context.Background()
	lockPath := path + ".lock"
	return statefile.WithLock(ctx, lockPath, 0, func() error {
		return statefile.WriteFile(ctx, path, data, statefile.WithFileMode(0o600))
	})
}

// defaultHosts returns default hosts map with gitee.com
func defaultHosts() map[string]HostAuth {
	return map[string]HostAuth{
		"gitee.com": {},
	}
}
