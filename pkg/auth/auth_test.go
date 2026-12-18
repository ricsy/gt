package auth

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ricsy/gt/pkg/config"
)

var (
	originalHome           string
	originalHomeSet        bool
	originalUserProfile    string
	originalUserProfileSet bool
)

func TestMain(m *testing.M) {
	originalHome, originalHomeSet = os.LookupEnv("HOME")
	originalUserProfile, originalUserProfileSet = os.LookupEnv("USERPROFILE")

	tmpDir, err := os.MkdirTemp("", "gt-auth-test")
	if err != nil {
		os.Exit(1)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	_ = os.Setenv("HOME", tmpDir)
	_ = os.Setenv("USERPROFILE", tmpDir)
	_ = os.Unsetenv("GITEE_TOKEN")
	config.SetConfigDirFunc(func() string { return tmpDir })

	code := m.Run()

	if originalHomeSet {
		_ = os.Setenv("HOME", originalHome)
	} else {
		_ = os.Unsetenv("HOME")
	}
	if originalUserProfileSet {
		_ = os.Setenv("USERPROFILE", originalUserProfile)
	} else {
		_ = os.Unsetenv("USERPROFILE")
	}

	os.Exit(code)
}

func TestLogin(t *testing.T) {
	err := Login("gitee.com", "test-token", "testuser")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	hosts, err := config.LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts failed: %v", err)
	}

	auth, ok := hosts["gitee.com"]
	if !ok {
		t.Fatal("gitee.com not found in hosts")
	}
	if auth.Token != "test-token" {
		t.Errorf("token = %s, want test-token", auth.Token)
	}
	if auth.User != "testuser" {
		t.Errorf("user = %s, want testuser", auth.User)
	}
}

func TestLoginClearsDefaultRepoWhenUserChanges(t *testing.T) {
	host := "switch-user-test.example.com"
	cfg := config.DefaultConfig()
	cfg.DefaultRepo = "gitee/demo-repo"
	cfg.DefaultOwner = "legacy-owner"
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	if err := Login(host, "token-a", "user-a"); err != nil {
		t.Fatalf("first Login failed: %v", err)
	}
	if err := Login(host, "token-b", "user-b"); err != nil {
		t.Fatalf("second Login failed: %v", err)
	}

	loaded, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if loaded.DefaultRepo != "" {
		t.Fatalf("DefaultRepo = %q, want empty after user switch", loaded.DefaultRepo)
	}
	if loaded.DefaultOwner != "" {
		t.Fatalf("DefaultOwner = %q, want empty after user switch", loaded.DefaultOwner)
	}
}

func TestLoginKeepsDefaultRepoWhenUserStaysSame(t *testing.T) {
	host := "same-user-test.example.com"
	cfg := config.DefaultConfig()
	cfg.DefaultRepo = "gitee/demo-repo"
	cfg.DefaultOwner = "same-owner"
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	if err := Login(host, "token-a", "user-a"); err != nil {
		t.Fatalf("first Login failed: %v", err)
	}
	if err := Login(host, "token-b", "user-a"); err != nil {
		t.Fatalf("second Login failed: %v", err)
	}

	loaded, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if loaded.DefaultRepo != "gitee/demo-repo" {
		t.Fatalf("DefaultRepo = %q, want %q when user stays the same", loaded.DefaultRepo, "gitee/demo-repo")
	}
	if loaded.DefaultOwner != "same-owner" {
		t.Fatalf("DefaultOwner = %q, want %q when user stays the same", loaded.DefaultOwner, "same-owner")
	}
}

func TestLogout(t *testing.T) {
	// Use a fresh host to avoid pollution from other tests
	host := "logout-test.example.com"

	err := Login(host, "test-token", "testuser")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	err = Logout(host)
	if err != nil {
		t.Fatalf("Logout failed: %v", err)
	}

	hosts, err := config.LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts failed: %v", err)
	}

	if _, ok := hosts[host]; ok {
		t.Fatal("host should be removed after logout")
	}
}

func TestIsLoggedIn(t *testing.T) {
	host := "isloggedin-test.example.com"

	if IsLoggedIn(host) {
		t.Fatal("should not be logged in initially")
	}

	err := Login(host, "test-token", "testuser")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if !IsLoggedIn(host) {
		t.Fatal("should be logged in after Login")
	}

	err = Logout(host)
	if err != nil {
		t.Fatalf("Logout failed: %v", err)
	}

	if IsLoggedIn(host) {
		t.Fatal("should not be logged in after Logout")
	}
}

func TestCurrentUser(t *testing.T) {
	host := "currentuser-test.example.com"

	_, err := CurrentUser(host)
	if err != ErrNotLoggedIn {
		t.Fatalf("CurrentUser on non-logged-in host = %v, want ErrNotLoggedIn", err)
	}

	err = Login(host, "test-token", "testuser")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	user, err := CurrentUser(host)
	if err != nil {
		t.Fatalf("CurrentUser failed: %v", err)
	}
	if user != "testuser" {
		t.Errorf("user = %s, want testuser", user)
	}
}

func TestGetToken(t *testing.T) {
	host := "gettoken-test.example.com"

	_, err := GetToken(host)
	if err != ErrNotLoggedIn {
		t.Fatalf("GetToken on non-logged-in host = %v, want ErrNotLoggedIn", err)
	}

	err = Login(host, "my-secret-token", "testuser")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	token, err := GetToken(host)
	if err != nil {
		t.Fatalf("GetToken failed: %v", err)
	}
	if token != "my-secret-token" {
		t.Errorf("token = %s, want my-secret-token", token)
	}
}

func TestGetAuth(t *testing.T) {
	host := "getauth-test.example.com"

	_, err := GetAuth(host)
	if err != ErrNotLoggedIn {
		t.Fatalf("GetAuth on non-logged-in host = %v, want ErrNotLoggedIn", err)
	}

	err = Login(host, "test-token", "testuser")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	auth, err := GetAuth(host)
	if err != nil {
		t.Fatalf("GetAuth failed: %v", err)
	}
	if auth.Token != "test-token" || auth.User != "testuser" {
		t.Errorf("GetAuth = %+v, want {Token:test-token User:testuser}", auth)
	}
}

func TestLoginMultipleHosts(t *testing.T) {
	err := Login("gitee.com", "token1", "user1")
	if err != nil {
		t.Fatalf("Login gitee.com failed: %v", err)
	}
	err = Login("github.com", "token2", "user2")
	if err != nil {
		t.Fatalf("Login github.com failed: %v", err)
	}

	if !IsLoggedIn("gitee.com") {
		t.Fatal("gitee.com should be logged in")
	}
	if !IsLoggedIn("github.com") {
		t.Fatal("github.com should be logged in")
	}

	user1, _ := CurrentUser("gitee.com")
	user2, _ := CurrentUser("github.com")
	if user1 != "user1" || user2 != "user2" {
		t.Errorf("users = %s, %s, want user1, user2", user1, user2)
	}

	err = Logout("gitee.com")
	if err != nil {
		t.Fatalf("Logout gitee.com failed: %v", err)
	}

	if IsLoggedIn("gitee.com") {
		t.Fatal("gitee.com should not be logged in after logout")
	}
	if !IsLoggedIn("github.com") {
		t.Fatal("github.com should still be logged in")
	}
}

func TestAuthCredentialsAndIsolationContract(t *testing.T) {
	t.Run("windows userprofile and home isolation resolves config dir [tc-001-1]", func(t *testing.T) {
		isolatedHome := t.TempDir()
		t.Setenv("HOME", isolatedHome)
		t.Setenv("USERPROFILE", isolatedHome)

		prevDir := config.Dir()
		config.SetConfigDirFunc(config.DefaultDir)
		t.Cleanup(func() {
			config.SetConfigDirFunc(func() string { return prevDir })
			invalidateAuthCache()
		})

		wantDir := filepath.Join(isolatedHome, ".config", "gt")
		if got := config.Dir(); got != wantDir {
			t.Fatalf("config.Dir() = %q, want %q", got, wantDir)
		}

		host := "profile-iso.example.com"
		if err := Login(host, "iso-token", "alice"); err != nil {
			t.Fatalf("Login() error = %v", err)
		}
		t.Cleanup(func() { _ = Logout(host) })

		if _, err := os.Stat(filepath.Join(wantDir, "hosts.yml")); err != nil {
			t.Fatalf("expected hosts.yml under isolated profile dir: %v", err)
		}
		if err := Logout(host); err != nil {
			t.Fatalf("first Logout() error = %v", err)
		}
		if err := Logout(host); err != nil {
			t.Fatalf("idempotent Logout() error = %v", err)
		}
		if IsLoggedIn(host) {
			t.Fatalf("expected %s to remain logged out after idempotent Logout", host)
		}
	})

	t.Run("env GITEE_TOKEN overrides cache and stored credentials without mutating file [tc-001-2]", func(t *testing.T) {
		host := "env-override.example.com"
		if err := Login(host, "stored-token", "alice"); err != nil {
			t.Fatalf("Login() error = %v", err)
		}
		t.Cleanup(func() { _ = Logout(host) })

		// 预热内存缓存后再设置环境变量，验证 GITEE_TOKEN 优先级高于缓存与磁盘文件。
		cached, err := GetAuth(host)
		if err != nil || cached.Token != "stored-token" {
			t.Fatalf("GetAuth() = %+v, err = %v", cached, err)
		}

		t.Setenv("GITEE_TOKEN", "env-priority-token")
		got, err := GetToken(host)
		if err != nil || got != "env-priority-token" {
			t.Fatalf("GetToken(logged-in) = %q, err = %v, want env-priority-token", got, err)
		}

		unauthGot, err := GetToken("unauthenticated.example.com")
		if err != nil || unauthGot != "env-priority-token" {
			t.Fatalf("GetToken(unauthenticated) = %q, err = %v, want env-priority-token", unauthGot, err)
		}

		// 验证磁盘上的 hosts.yml 未被环境变量改写。
		hosts, err := config.LoadHosts()
		if err != nil {
			t.Fatalf("LoadHosts() error = %v", err)
		}
		if hosts[host].Token != "stored-token" {
			t.Fatalf("hosts[%s].Token = %q, want stored-token", host, hosts[host].Token)
		}
	})

	t.Run("switching user clears default_repo and default_owner while same or first login preserves them [tc-001-3]", func(t *testing.T) {
		host := "user-switch-contract.example.com"
		_ = Logout(host)
		t.Cleanup(func() { _ = Logout(host) })

		cfg := config.DefaultConfig()
		cfg.DefaultRepo = "gitee/demo"
		cfg.DefaultOwner = "gitee"
		if err := config.SaveConfig(cfg); err != nil {
			t.Fatalf("SaveConfig() error = %v", err)
		}

		// 首次登录（previousUser == ""）应保留既有默认配置。
		if err := Login(host, "tok-1", "alice"); err != nil {
			t.Fatalf("first Login() error = %v", err)
		}
		afterFirst, err := config.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if afterFirst.DefaultRepo != "gitee/demo" || afterFirst.DefaultOwner != "gitee" {
			t.Fatalf("first login altered defaults: %+v", afterFirst)
		}

		// 同用户重登应保留默认配置。
		if err := Login(host, "tok-2", "alice"); err != nil {
			t.Fatalf("same-user Login() error = %v", err)
		}
		afterSame, err := config.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if afterSame.DefaultRepo != "gitee/demo" || afterSame.DefaultOwner != "gitee" {
			t.Fatalf("same-user login altered defaults: %+v", afterSame)
		}

		// 切换用户必须清理默认仓库与默认 owner，并刷新缓存中的当前用户。
		if err := Login(host, "tok-3", "bob"); err != nil {
			t.Fatalf("switch-user Login() error = %v", err)
		}
		afterSwitch, err := config.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if afterSwitch.DefaultRepo != "" || afterSwitch.DefaultOwner != "" {
			t.Fatalf("expected cleared defaults after user switch, got %+v", afterSwitch)
		}
		user, err := CurrentUser(host)
		if err != nil || user != "bob" {
			t.Fatalf("CurrentUser() = %q, err = %v, want bob", user, err)
		}
	})

	t.Run("empty stored token is rejected as ErrNotLoggedIn [tc-001-4]", func(t *testing.T) {
		host := "empty-token.example.com"
		hosts, err := config.LoadHosts()
		if err != nil {
			t.Fatalf("LoadHosts() error = %v", err)
		}
		hosts[host] = config.HostAuth{Token: "", User: "alice"}
		if err := config.SaveHosts(hosts); err != nil {
			t.Fatalf("SaveHosts() error = %v", err)
		}
		invalidateAuthCache()
		t.Cleanup(func() { _ = Logout(host) })

		if IsLoggedIn(host) {
			t.Fatalf("IsLoggedIn(%s) = true for empty token, want false", host)
		}
		if _, err := GetAuth(host); err != ErrNotLoggedIn {
			t.Fatalf("GetAuth(%s) error = %v, want ErrNotLoggedIn", host, err)
		}
		if _, err := GetToken(host); err != ErrNotLoggedIn {
			t.Fatalf("GetToken(%s) error = %v, want ErrNotLoggedIn", host, err)
		}
	})
}
