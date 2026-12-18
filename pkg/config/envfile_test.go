package config

import (
	"os"
	"path/filepath"
	"testing"
)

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
