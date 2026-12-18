package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ensureUnsetEnvForTest(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		prev, existed := os.LookupEnv(key)
		_ = os.Unsetenv(key)
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(key, prev)
			} else {
				_ = os.Unsetenv(key)
			}
		})
	}
}

func TestResolveEnvFile(t *testing.T) {
	cases := []struct {
		name     string
		explicit string
		want     string
	}{
		{name: "prefers explicit path", explicit: "env.from.flag", want: "env.from.flag"},
		{name: "falls back to env var", explicit: "", want: "env.from.var"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GT_ENV_FILE", "env.from.var")
			if got := ResolveEnvFile(tc.explicit); got != tc.want {
				t.Fatalf("ResolveEnvFile(%q) = %q, want %q", tc.explicit, got, tc.want)
			}
		})
	}
}

func TestLoadEnvFileSetsMissingVariablesOnly(t *testing.T) {
	t.Setenv("GT_EXISTING", "keep-me")
	_ = os.Unsetenv("GT_FROM_FILE")
	_ = os.Unsetenv("GT_QUOTED")

	tmpDir := t.TempDir()
	envFile := filepath.Join(tmpDir, ".env.test")
	content := "GT_EXISTING=override-me\nGT_FROM_FILE=loaded\nexport GT_QUOTED=\"quoted value\"\n"
	if err := os.WriteFile(envFile, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := LoadEnvFile(envFile); err != nil {
		t.Fatalf("LoadEnvFile() error = %v", err)
	}

	if got := os.Getenv("GT_EXISTING"); got != "keep-me" {
		t.Fatalf("GT_EXISTING = %q, want %q", got, "keep-me")
	}
	if got := os.Getenv("GT_FROM_FILE"); got != "loaded" {
		t.Fatalf("GT_FROM_FILE = %q, want %q", got, "loaded")
	}
	if got := os.Getenv("GT_QUOTED"); got != "quoted value" {
		t.Fatalf("GT_QUOTED = %q, want %q", got, "quoted value")
	}
}

func TestEnvFileContract(t *testing.T) {
	t.Run("ResolveEnvFile trims explicit path and falls back to GT_ENV_FILE [tc-002-5]", func(t *testing.T) {
		t.Setenv("GT_ENV_FILE", "  /tmp/from-env.env  ")
		if got := ResolveEnvFile("  custom.env  "); got != "custom.env" {
			t.Fatalf("ResolveEnvFile(explicit) = %q, want custom.env", got)
		}
		if got := ResolveEnvFile("   "); got != "/tmp/from-env.env" {
			t.Fatalf("ResolveEnvFile(whitespace) = %q, want /tmp/from-env.env", got)
		}
	})

	t.Run("LoadEnvFile ignores empty path comments blank lines and preserves existing env [tc-002-6]", func(t *testing.T) {
		if err := LoadEnvFile("   "); err != nil {
			t.Fatalf("LoadEnvFile(blank) error = %v", err)
		}

		t.Setenv("GT_TEST_KEEP_EXISTING", "from-process")
		ensureUnsetEnvForTest(t, "GT_TEST_PLAIN", "GT_TEST_EXPORTED", "GT_TEST_SPACED")

		envFile := filepath.Join(t.TempDir(), ".env")
		content := strings.Join([]string{
			"",
			"   # comment line",
			"GT_TEST_KEEP_EXISTING=should-not-overwrite",
			"GT_TEST_PLAIN = plain-value",
			`export GT_TEST_EXPORTED="quoted with spaces"`,
			"export   GT_TEST_SPACED = unquoted-val",
		}, "\n")
		if err := os.WriteFile(envFile, []byte(content), 0600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}

		if err := LoadEnvFile(envFile); err != nil {
			t.Fatalf("LoadEnvFile() error = %v", err)
		}
		if got := os.Getenv("GT_TEST_KEEP_EXISTING"); got != "from-process" {
			t.Fatalf("GT_TEST_KEEP_EXISTING = %q, want from-process", got)
		}
		if got := os.Getenv("GT_TEST_PLAIN"); got != "plain-value" {
			t.Fatalf("GT_TEST_PLAIN = %q, want plain-value", got)
		}
		if got := os.Getenv("GT_TEST_EXPORTED"); got != "quoted with spaces" {
			t.Fatalf("GT_TEST_EXPORTED = %q, want quoted with spaces", got)
		}
		if got := os.Getenv("GT_TEST_SPACED"); got != "unquoted-val" {
			t.Fatalf("GT_TEST_SPACED = %q, want unquoted-val", got)
		}
	})

	t.Run("LoadEnvFile rejects missing file missing equals and empty key [tc-002-7]", func(t *testing.T) {
		tmpDir := t.TempDir()
		if err := LoadEnvFile(filepath.Join(tmpDir, "missing.env")); err == nil {
			t.Fatal("LoadEnvFile(missing) error = nil, want file open error")
		}

		noEquals := filepath.Join(tmpDir, "no-equals.env")
		if err := os.WriteFile(noEquals, []byte("INVALID_LINE\n"), 0600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
		if err := LoadEnvFile(noEquals); err == nil || !strings.Contains(err.Error(), "line 1: expected KEY=VALUE") {
			t.Fatalf("LoadEnvFile(no-equals) error = %v, want line 1 expected KEY=VALUE", err)
		}

		emptyKey := filepath.Join(tmpDir, "empty-key.env")
		if err := os.WriteFile(emptyKey, []byte("# ok\nexport =value\n"), 0600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
		if err := LoadEnvFile(emptyKey); err == nil || !strings.Contains(err.Error(), "line 2: empty key") {
			t.Fatalf("LoadEnvFile(empty-key) error = %v, want line 2 empty key", err)
		}
	})
}

func TestLoadEnvFileSingleQuotedAndLargeLine(t *testing.T) {
	ensureUnsetEnvForTest(t, "GT_SINGLE_MULTI", "GT_SINGLE_EMPTY", "GT_SINGLE_LITERAL", "GT_LARGE_VALUE")

	largeVal := strings.Repeat("x", 128*1024)
	envFile := filepath.Join(t.TempDir(), ".env.large")
	content := strings.Join([]string{
		"GT_SINGLE_MULTI='hello world'",
		"GT_SINGLE_EMPTY=''",
		`GT_SINGLE_LITERAL='line1\nline2'`,
		"GT_LARGE_VALUE=" + largeVal,
	}, "\n")
	if err := os.WriteFile(envFile, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := LoadEnvFile(envFile); err != nil {
		t.Fatalf("LoadEnvFile() error = %v", err)
	}
	if got := os.Getenv("GT_SINGLE_MULTI"); got != "hello world" {
		t.Fatalf("GT_SINGLE_MULTI = %q, want %q", got, "hello world")
	}
	if got := os.Getenv("GT_SINGLE_EMPTY"); got != "" {
		t.Fatalf("GT_SINGLE_EMPTY = %q, want empty string", got)
	}
	if got := os.Getenv("GT_SINGLE_LITERAL"); got != `line1\nline2` {
		t.Fatalf("GT_SINGLE_LITERAL = %q, want literal %q", got, `line1\nline2`)
	}
	if got := os.Getenv("GT_LARGE_VALUE"); len(got) != len(largeVal) || got != largeVal {
		t.Fatalf("GT_LARGE_VALUE length = %d, want %d", len(got), len(largeVal))
	}
}
