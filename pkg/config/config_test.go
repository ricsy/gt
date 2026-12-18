package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestConfigDir(t *testing.T) {
	dir := Dir()
	if dir == "" {
		t.Error("ConfigDir returned empty string")
	}
	if !filepath.IsAbs(dir) {
		t.Errorf("ConfigDir should return absolute path, got: %s", dir)
	}
}

func TestHostsFile(t *testing.T) {
	hostsFile := HostsFile()
	expectedSuffix := filepath.Join(".config", "gt", "hosts.yml")
	if !strings.HasSuffix(hostsFile, expectedSuffix) {
		t.Errorf("HostsFile() = %s, want suffix %s", hostsFile, expectedSuffix)
	}
}

func TestConfigFile(t *testing.T) {
	cfgFile := File()
	expectedSuffix := filepath.Join(".config", "gt", "config.yml")
	if !strings.HasSuffix(cfgFile, expectedSuffix) {
		t.Errorf("ConfigFile() = %s, want suffix %s", cfgFile, expectedSuffix)
	}
}

func TestLoadSaveHosts(t *testing.T) {
	tmpDir := t.TempDir()
	configDirFunc = func() string { return tmpDir }
	defer func() { configDirFunc = DefaultDir }()

	hosts := map[string]HostAuth{
		"gitee.com": {
			Token: "test-token",
			User:  "testuser",
		},
		"github.com": {
			Token: "gh-token",
			User:  "ghuser",
		},
	}

	if err := SaveHosts(hosts); err != nil {
		t.Fatalf("SaveHosts failed: %v", err)
	}

	loaded, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts failed: %v", err)
	}

	if len(loaded) != 2 {
		t.Errorf("expected 2 hosts, got %d", len(loaded))
	}

	if loaded["gitee.com"].Token != "test-token" {
		t.Errorf("gitee.com token = %s, want test-token", loaded["gitee.com"].Token)
	}

	if loaded["github.com"].User != "ghuser" {
		t.Errorf("github.com user = %s, want ghuser", loaded["github.com"].User)
	}
}

func TestLoadSaveConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configDirFunc = func() string { return tmpDir }
	defer func() { configDirFunc = DefaultDir }()

	cfg := &Config{
		DefaultRepo:        "my-repo",
		DefaultOwner:       "myowner",
		DefaultHost:        "gitee.example.com",
		RepoScopeMode:      "org",
		RepoScopeNamespace: "gitee",
	}

	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	loaded, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if loaded.DefaultRepo != "my-repo" {
		t.Errorf("DefaultRepo = %s, want my-repo", loaded.DefaultRepo)
	}

	if loaded.DefaultOwner != "myowner" {
		t.Errorf("DefaultOwner = %s, want myowner", loaded.DefaultOwner)
	}

	if loaded.DefaultHost != "gitee.example.com" {
		t.Errorf("DefaultHost = %s, want gitee.example.com", loaded.DefaultHost)
	}

	if loaded.RepoScopeMode != "org" {
		t.Errorf("RepoScopeMode = %s, want org", loaded.RepoScopeMode)
	}

	if loaded.RepoScopeNamespace != "gitee" {
		t.Errorf("RepoScopeNamespace = %s, want gitee", loaded.RepoScopeNamespace)
	}
}

func TestLoadHostsNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	configDirFunc = func() string { return tmpDir }
	defer func() { configDirFunc = DefaultDir }()

	hosts, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts failed for non-existent file: %v", err)
	}

	if _, ok := hosts["gitee.com"]; !ok {
		t.Errorf("expected default gitee.com entry in hosts map")
	}
}

func TestDefaultConfigUsesDefaultHost(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.DefaultHost != DefaultHost {
		t.Fatalf("DefaultHost = %s, want %s", cfg.DefaultHost, DefaultHost)
	}
}

func TestRepoGitHTTPSURL(t *testing.T) {
	got := RepoGitHTTPSURL("gitee.example.com", "owner", "repo")
	want := "https://gitee.example.com/owner/repo.git"
	if got != want {
		t.Fatalf("RepoGitHTTPSURL() = %s, want %s", got, want)
	}
}

func TestRepoGitSSHURL(t *testing.T) {
	got := RepoGitSSHURL("gitee.example.com", "owner", "repo")
	want := "git@gitee.example.com:owner/repo.git"
	if got != want {
		t.Fatalf("RepoGitSSHURL() = %s, want %s", got, want)
	}
}

func TestConfigFilesHostsAndURLsContract(t *testing.T) {
	t.Run("DefaultDir resolves under isolated HOME and USERPROFILE [tc-002-1]", func(t *testing.T) {
		isolatedHome := t.TempDir()
		t.Setenv("HOME", isolatedHome)
		t.Setenv("USERPROFILE", isolatedHome)

		configDirFunc = DefaultDir
		t.Cleanup(func() { configDirFunc = DefaultDir })

		want := filepath.Join(isolatedHome, ".config", "gt")
		if got := Dir(); got != want {
			t.Fatalf("Dir() = %q, want %q", got, want)
		}
		if got := File(); got != filepath.Join(want, "config.yml") {
			t.Fatalf("File() = %q, want config.yml under %q", got, want)
		}
		if got := HostsFile(); got != filepath.Join(want, "hosts.yml") {
			t.Fatalf("HostsFile() = %q, want hosts.yml under %q", got, want)
		}
	})

	t.Run("LoadConfig handles missing empty corrupted YAML and SaveConfig round-trip [tc-002-2]", func(t *testing.T) {
		tmpDir := t.TempDir()
		configDirFunc = func() string { return tmpDir }
		t.Cleanup(func() { configDirFunc = DefaultDir })

		missingCfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig(missing) error = %v", err)
		}
		if missingCfg.DefaultHost != DefaultHost {
			t.Fatalf("LoadConfig(missing).DefaultHost = %q, want %q", missingCfg.DefaultHost, DefaultHost)
		}

		if err := os.WriteFile(File(), []byte(""), 0600); err != nil {
			t.Fatalf("WriteFile(empty) error = %v", err)
		}
		emptyCfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig(empty) error = %v", err)
		}
		if emptyCfg.DefaultRepo != "" || emptyCfg.DefaultHost != DefaultHost {
			t.Fatalf("LoadConfig(empty) = %+v, want DefaultHost %q", emptyCfg, DefaultHost)
		}

		if err := os.WriteFile(File(), []byte("default_repo: gitee/demo\n"), 0600); err != nil {
			t.Fatalf("WriteFile(partial) error = %v", err)
		}
		partialCfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig(partial) error = %v", err)
		}
		if partialCfg.DefaultRepo != "gitee/demo" || partialCfg.DefaultHost != DefaultHost {
			t.Fatalf("LoadConfig(partial) = %+v, want DefaultRepo gitee/demo and DefaultHost %q", partialCfg, DefaultHost)
		}

		if err := os.WriteFile(File(), []byte("default_repo: [unclosed\n"), 0600); err != nil {
			t.Fatalf("WriteFile(corrupt) error = %v", err)
		}
		if _, err := LoadConfig(); err == nil {
			t.Fatal("LoadConfig(corrupt) error = nil, want YAML parse error")
		}

		want := &Config{
			DefaultRepo:        "gitee/demo",
			DefaultOwner:       "gitee",
			DefaultHost:        "gitee.example.com",
			RepoScopeMode:      "org",
			RepoScopeNamespace: "gitee",
		}
		if err := SaveConfig(want); err != nil {
			t.Fatalf("SaveConfig() error = %v", err)
		}
		got, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig(round-trip) error = %v", err)
		}
		if *got != *want {
			t.Fatalf("round-trip Config = %+v, want %+v", *got, *want)
		}
	})

	t.Run("LoadHosts handles missing empty null and corrupted YAML [tc-002-3]", func(t *testing.T) {
		tmpDir := t.TempDir()
		configDirFunc = func() string { return tmpDir }
		t.Cleanup(func() { configDirFunc = DefaultDir })

		if err := os.WriteFile(HostsFile(), []byte(""), 0600); err != nil {
			t.Fatalf("WriteFile(empty hosts) error = %v", err)
		}
		emptyHosts, err := LoadHosts()
		if err != nil {
			t.Fatalf("LoadHosts(empty) error = %v", err)
		}
		if _, ok := emptyHosts[DefaultHost]; !ok {
			t.Fatalf("LoadHosts(empty) missing default host %q: %+v", DefaultHost, emptyHosts)
		}

		if err := os.WriteFile(HostsFile(), []byte("null\n"), 0600); err != nil {
			t.Fatalf("WriteFile(null hosts) error = %v", err)
		}
		nullHosts, err := LoadHosts()
		if err != nil {
			t.Fatalf("LoadHosts(null) error = %v", err)
		}
		if _, ok := nullHosts[DefaultHost]; !ok {
			t.Fatalf("LoadHosts(null) missing default host %q: %+v", DefaultHost, nullHosts)
		}

		if err := os.WriteFile(HostsFile(), []byte("gitee.com: [broken\n"), 0600); err != nil {
			t.Fatalf("WriteFile(corrupt hosts) error = %v", err)
		}
		if _, err := LoadHosts(); err == nil {
			t.Fatal("LoadHosts(corrupt) error = nil, want YAML parse error")
		}
	})

	t.Run("APIURL WebURL and Git URL builders format host and repo uniformly [tc-002-4]", func(t *testing.T) {
		if got := WebURL("gitee.example.com"); got != "https://gitee.example.com" {
			t.Fatalf("WebURL() = %q, want https://gitee.example.com", got)
		}
		if got := APIURL("gitee.example.com"); got != "https://gitee.example.com/api/v5" {
			t.Fatalf("APIURL() = %q, want https://gitee.example.com/api/v5", got)
		}
		if got := RepoGitHTTPSURL("gitee.example.com", "gitee", "demo"); got != "https://gitee.example.com/gitee/demo.git" {
			t.Fatalf("RepoGitHTTPSURL() = %q", got)
		}
		if got := RepoGitSSHURL("gitee.example.com", "gitee", "demo"); got != "git@gitee.example.com:gitee/demo.git" {
			t.Fatalf("RepoGitSSHURL() = %q", got)
		}
	})
}

func TestHostAuthJSONTags(t *testing.T) {
	full, err := json.Marshal(HostAuth{Token: "tok", User: "alice"})
	if err != nil {
		t.Fatalf("json.Marshal(full) error = %v", err)
	}
	if string(full) != `{"token":"tok","user":"alice"}` {
		t.Fatalf("json.Marshal(full) = %s, want {\"token\":\"tok\",\"user\":\"alice\"}", full)
	}

	empty, err := json.Marshal(HostAuth{})
	if err != nil {
		t.Fatalf("json.Marshal(empty) error = %v", err)
	}
	if string(empty) != `{}` {
		t.Fatalf("json.Marshal(empty) = %s, want {}", empty)
	}
}

func TestValidateHost(t *testing.T) {
	valid := []string{
		"gitee.com",
		"gitee.example.com",
		"gitee.example.com:8443",
		"localhost",
		"localhost:3000",
		"127.0.0.1",
		"127.0.0.1:8080",
		"[::1]",
		"[::1]:8443",
	}
	for _, host := range valid {
		if err := ValidateHost(host); err != nil {
			t.Errorf("ValidateHost(%q) = %v, want nil", host, err)
		}
	}

	invalid := []string{
		"",
		" ",
		" gitee.com",
		"gitee.com ",
		"gitee.com\n",
		"gitee.com\r",
		"gitee.com\x00",
		"https://gitee.com",
		"http://gitee.com",
		"user@gitee.com",
		"gitee.com/owner",
		"gitee.com\\owner",
		"gitee.com?a=1",
		"gitee.com#frag",
		"gitee.com:0",
		"gitee.com:70000",
		"gitee.com:abc",
		"gitee.com:",
		":8080",
		"-bad.example.com",
		"bad-.example.com",
		"a..b.example.com",
		".gitee.com",
		"gitee.com.",
		"::1",
		"[127.0.0.1]:8080",
	}
	for _, host := range invalid {
		if err := ValidateHost(host); err == nil {
			t.Errorf("ValidateHost(%q) = nil, want error", host)
		}
	}
}

func TestConcurrentSaveConfigAndSaveHosts(t *testing.T) {
	tmpDir := t.TempDir()
	configDirFunc = func() string { return tmpDir }
	t.Cleanup(func() { configDirFunc = DefaultDir })

	const workers = 8
	const iterations = 5

	var wg sync.WaitGroup
	errCh := make(chan error, workers*iterations*2)

	for w := 0; w < workers; w++ {
		w := w
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				cfg := &Config{
					DefaultHost:  DefaultHost,
					DefaultOwner: fmt.Sprintf("owner-%d-%d", w, i),
					DefaultRepo:  fmt.Sprintf("owner-%d/repo-%d", w, i),
				}
				if err := SaveConfig(cfg); err != nil {
					errCh <- fmt.Errorf("SaveConfig worker=%d iter=%d: %w", w, i, err)
				}
				hosts := map[string]HostAuth{
					DefaultHost: {
						Token: fmt.Sprintf("tok-%d-%d", w, i),
						User:  fmt.Sprintf("user-%d-%d", w, i),
					},
				}
				if err := SaveHosts(hosts); err != nil {
					errCh <- fmt.Errorf("SaveHosts worker=%d iter=%d: %w", w, i, err)
				}
			}
		}()
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	loadedCfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() after concurrent writes error = %v", err)
	}
	if loadedCfg.DefaultHost != DefaultHost {
		t.Fatalf("LoadConfig().DefaultHost = %q, want %q", loadedCfg.DefaultHost, DefaultHost)
	}
	loadedHosts, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts() after concurrent writes error = %v", err)
	}
	if loadedHosts[DefaultHost].Token == "" {
		t.Fatalf("LoadHosts() missing token after concurrent writes: %+v", loadedHosts)
	}
}
