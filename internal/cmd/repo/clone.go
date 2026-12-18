package repo

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"unicode"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

type repoCloneInput struct {
	Repo      string `json:"repo"`
	Directory string `json:"directory,omitempty"`
}

type repoCloneOutput struct {
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	Directory string `json:"directory,omitempty"`
}

// runGitCloneCommand 是执行 git clone 子进程的包内替换点，便于单元测试断言参数与环境变量。
var runGitCloneCommand = func(ctx context.Context, args []string, env []string, stdout, stderr io.Writer) error {
	runCtx, cancel := cmdruntime.SubprocessContext(ctx)
	defer cancel()

	gitExec := exec.CommandContext(runCtx, "git", args...) // #nosec G204 -- invokes fixed git binary with structured clone args without shell
	gitExec.Env = env
	gitExec.Stdout = stdout
	gitExec.Stderr = stderr
	return gitExec.Run()
}

// resolveAskPassExecutable 返回供 GIT_ASKPASS 直接启动的当前 gt 可执行文件路径（测试可替换）。
var resolveAskPassExecutable = os.Executable

func repoCloneDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoCloneInput, repoCloneOutput]{
		ID:      "repo.clone",
		Summary: "Clone a repository",
		Path:    []string{"repo", "clone"},
		Effects: []surface.Effect{surface.EffectExecute},
		Arguments: []surface.CLIArgument{
			{Name: "repo", Description: "Repository (owner/repo)", Required: true},
			{Name: "directory", Description: "Target directory", Required: false},
		},
		Decode: func(values surface.CLIValues) (repoCloneInput, error) {
			return repoCloneInput{
				Repo:      surfacecli.Argument(values, "repo"),
				Directory: surfacecli.Argument(values, "directory"),
			}, nil
		},
		Validate: validateRepoCloneInput,
		PlanSummary: func(input repoCloneInput) string {
			if input.Directory != "" {
				return fmt.Sprintf("Clone repository %s into %s", input.Repo, input.Directory)
			}
			return fmt.Sprintf("Clone repository %s", input.Repo)
		},
		Execute: func(input repoCloneInput, execCtx surface.ExecutionContext) (repoCloneOutput, error) {
			owner, repoName, err := resolveValidatedRepoTarget(input.Repo)
			if err != nil {
				return repoCloneOutput{}, err
			}

			host, err := cmdruntime.ResolveCommandHostStrict()
			if err != nil {
				return repoCloneOutput{}, err
			}
			cloneURL := config.RepoGitHTTPSURL(host, owner, repoName)

			gitArgs := []string{"clone", "--", cloneURL}
			if input.Directory != "" {
				gitArgs = append(gitArgs, input.Directory)
			}

			env := baseGitCloneEnv(os.Environ())
			if username, token, ok := resolveCloneCredentials(host); ok {
				if err := cmdruntime.ValidateGitCredentialValue("username", username); err != nil {
					return repoCloneOutput{}, err
				}
				if err := cmdruntime.ValidateGitCredentialValue("password", token); err != nil {
					return repoCloneOutput{}, err
				}
				exePath, err := resolveAskPassExecutable()
				if err != nil {
					return repoCloneOutput{}, fmt.Errorf("failed to resolve executable for git askpass: %w", err)
				}
				// 清空本次调用的 credential.helper，避免宿主 GCM 拦截导致 GITEE_TOKEN 失效或弹出交互框。
				gitArgs = append([]string{"-c", "credential.helper="}, gitArgs...)
				env = setEnvVar(env, "GIT_ASKPASS", exePath)
				env = setEnvVar(env, cmdruntime.EnvInternalGitAskPass, "1")
				env = setEnvVar(env, cmdruntime.EnvGitUsername, username)
				env = setEnvVar(env, cmdruntime.EnvGitPassword, token)
			}

			_, stdout, stderr := surfacecli.ExecutionStreams(execCtx)
			if err := runGitCloneCommand(execCtx.ContextOrBackground(), gitArgs, env, stdout, stderr); err != nil {
				return repoCloneOutput{}, fmt.Errorf("git clone failed: %w", err)
			}

			return repoCloneOutput{
				Owner:     owner,
				Repo:      repoName,
				Directory: input.Directory,
			}, nil
		},
		RenderText: func(output repoCloneOutput, context surface.CLITextContext) error {
			if output.Directory != "" {
				_, err := fmt.Fprintf(context.Writer, "Cloned %s/%s into %s\n", output.Owner, output.Repo, output.Directory)
				return err
			}
			_, err := fmt.Fprintf(context.Writer, "Cloned %s/%s\n", output.Owner, output.Repo)
			return err
		},
	})
}

func validateRepoCloneInput(input repoCloneInput) error {
	if _, _, err := resolveValidatedRepoTarget(input.Repo); err != nil {
		return err
	}
	if _, err := cmdruntime.ResolveCommandHostStrict(); err != nil {
		return err
	}
	if strings.HasPrefix(input.Directory, "-") || strings.HasPrefix(strings.TrimSpace(input.Directory), "-") {
		return fmt.Errorf("invalid target directory %q: must not start with '-'", input.Directory)
	}
	return nil
}

func resolveValidatedRepoTarget(raw string) (string, string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", fmt.Errorf("invalid repo format: owner/repo expected")
	}
	if strings.HasPrefix(trimmed, "-") || strings.Contains(trimmed, config.URLSchemeSeparator) || strings.Count(trimmed, "/") > 1 {
		return "", "", fmt.Errorf("invalid repo format %q: owner/repo expected", raw)
	}
	for _, r := range trimmed {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", "", fmt.Errorf("invalid repo format %q: must not contain whitespace or control characters", raw)
		}
	}

	owner, repoName, err := cmdruntime.ResolveRepo(trimmed)
	if err != nil {
		return "", "", err
	}
	if err := validateRepoSegment(owner); err != nil {
		return "", "", fmt.Errorf("invalid repo format %q: %w", raw, err)
	}
	if err := validateRepoSegment(repoName); err != nil {
		return "", "", fmt.Errorf("invalid repo format %q: %w", raw, err)
	}
	return owner, repoName, nil
}

func validateRepoSegment(segment string) error {
	if segment == "" || segment == "." || segment == ".." || strings.HasPrefix(segment, "-") || strings.ContainsAny(segment, `/\"&`) {
		return fmt.Errorf("invalid repository segment %q", segment)
	}
	return nil
}

func resolveCloneCredentials(host string) (username, token string, ok bool) {
	authInfo, source, err := auth.GetAuthWithSource(host)
	if err != nil || strings.TrimSpace(authInfo.Token) == "" {
		return "", "", false
	}

	user := strings.TrimSpace(authInfo.User)
	if user == "" {
		if source == "env" {
			user = "oauth2"
		} else {
			user = "git"
		}
	}
	return user, strings.TrimSpace(authInfo.Token), true
}

func baseGitCloneEnv(base []string) []string {
	env := append([]string(nil), base...)
	env = setEnvVar(env, "GIT_TERMINAL_PROMPT", "0")
	env = setEnvVar(env, "LC_ALL", "C")
	return env
}

func setEnvVar(env []string, key, value string) []string {
	entry := key + "=" + value
	for i, item := range env {
		existingKey, _, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		if envKeyEqual(existingKey, key) {
			env[i] = entry
			return env
		}
	}
	return append(env, entry)
}

func envKeyEqual(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
