package cmdruntime

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestResolveGitAskPassResponse(t *testing.T) {
	t.Run("matches_username_only_by_prefix", func(t *testing.T) {
		got, err := ResolveGitAskPassResponse("Username for 'https://gitee.com': ", "alice", "secret-pw")
		if err != nil || got != "alice" {
			t.Fatalf("username prompt = (%q, %v), want (alice, nil)", got, err)
		}

		// URL 路径中包含 "username" 子串时必须仍按 Password 提示返回密码。
		got, err = ResolveGitAskPassResponse("Password for 'https://gitee.com/my-username/repo.git': ", "alice", "secret-pw")
		if err != nil || got != "secret-pw" {
			t.Fatalf("password prompt with username substring = (%q, %v), want (secret-pw, nil)", got, err)
		}

		// 恶意批处理元字符仅作为普通字符串处理，不经任何 shell。
		got, err = ResolveGitAskPassResponse(`Password for "https://a&echo PWNED>marker&b": `, "alice", `tok&sec!^%"123`)
		if err != nil || got != `tok&sec!^%"123` {
			t.Fatalf("meta-char prompt = (%q, %v)", got, err)
		}
	})

	t.Run("rejects_control_characters_in_credentials", func(t *testing.T) {
		for _, bad := range []string{"a\nb", "a\rb", "a\x00b"} {
			if _, err := ResolveGitAskPassResponse("Username for 'https://gitee.com': ", bad, "ok"); err == nil {
				t.Fatalf("expected error for invalid username %q", bad)
			}
			if _, err := ResolveGitAskPassResponse("Password for 'https://gitee.com': ", "ok", bad); err == nil {
				t.Fatalf("expected error for invalid password %q", bad)
			}
		}
	})
}

func TestHandleInternalGitAskPassWritesExactBytes(t *testing.T) {
	t.Setenv(EnvInternalGitAskPass, "1")
	t.Setenv(EnvGitUsername, "alice")
	t.Setenv(EnvGitPassword, `tok&sec!^%"123`)

	var out bytes.Buffer
	handled, code := HandleInternalGitAskPass([]string{"Password for 'https://gitee.com/my-username/repo.git': "}, &out)
	if !handled || code != 0 {
		t.Fatalf("HandleInternalGitAskPass = (%v, %d), want (true, 0)", handled, code)
	}
	// 严格逐字节断言（禁止 TrimSpace，确保无 \x0c 等污染前导字节）。
	if got := out.String(); got != "tok&sec!^%\"123\n" {
		t.Fatalf("raw askpass output = %q (bytes=%x), want exact password + LF", got, out.Bytes())
	}
}

func TestInternalGitAskPassEndToEndWithRealGitHTTP401(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git binary not available")
	}

	binName := "gt-askpass-test"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), binName)
	buildCmd := exec.Command("go", "build", "-o", binPath, "../..")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build gt binary failed: %v\n%s", err, string(out))
	}

	wantUser := "alice"
	wantPass := `tok&sec!^%"123`
	var receivedAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Gitee"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		receivedAuth = authHeader
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		_, _ = w.Write([]byte("001e# service=git-upload-pack\n00000000"))
	}))
	defer srv.Close()

	// 在仓库路径中刻意放入 my-username 验证 F3 前缀匹配与 Windows AutoRun 无 \x0c 污染；
	// 通过 -c credential.helper= 与空全局配置绕过宿主 Git Credential Manager，确保真实走 GIT_ASKPASS。
	emptyGitConfig := filepath.Join(t.TempDir(), "empty.gitconfig")
	if err := os.WriteFile(emptyGitConfig, nil, 0o600); err != nil {
		t.Fatalf("write empty gitconfig: %v", err)
	}
	cmd := exec.Command("git", "-c", "credential.helper=", "ls-remote", "--", srv.URL+"/my-username/demo.git")
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(k) {
		case "GIT_ASKPASS", "GIT_TERMINAL_PROMPT", "GIT_CONFIG_GLOBAL", "GIT_CONFIG_NOSYSTEM",
			"LC_ALL", EnvInternalGitAskPass, EnvGitUsername, EnvGitPassword:
			continue
		}
		env = append(env, kv)
	}
	env = append(env,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL="+emptyGitConfig,
		"GIT_TERMINAL_PROMPT=0",
		"LC_ALL=C",
		"GIT_ASKPASS="+binPath,
		EnvInternalGitAskPass+"=1",
		EnvGitUsername+"="+wantUser,
		EnvGitPassword+"="+wantPass,
	)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git ls-remote with built-in askpass failed: %v (receivedAuth=%q)\n%s", err, receivedAuth, string(out))
	}

	const prefix = "Basic "
	if !strings.HasPrefix(receivedAuth, prefix) {
		t.Fatalf("Authorization header = %q, want Basic ...", receivedAuth)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(receivedAuth, prefix))
	if err != nil {
		t.Fatalf("base64 decode Authorization failed: %v", err)
	}
	wantDecoded := wantUser + ":" + wantPass
	if string(decoded) != wantDecoded {
		t.Fatalf("decoded Basic Auth = %q (hex=%x), want %q (hex=%x)", string(decoded), decoded, wantDecoded, []byte(wantDecoded))
	}
}
