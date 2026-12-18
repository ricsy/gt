package repo

import (
	"fmt"
	"net/url"
	"os/exec"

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
		PlanSummary: func(input repoCloneInput) string {
			if input.Directory != "" {
				return fmt.Sprintf("Clone repository %s into %s", input.Repo, input.Directory)
			}
			return fmt.Sprintf("Clone repository %s", input.Repo)
		},
		Execute: func(input repoCloneInput, execCtx surface.ExecutionContext) (repoCloneOutput, error) {
			owner, repoName, err := cmdruntime.ResolveRepo(input.Repo)
			if err != nil {
				return repoCloneOutput{}, err
			}

			host := cmdruntime.ResolveCommandHost()
			cloneURL := config.RepoGitHTTPSURL(host, owner, repoName)
			if authenticatedURL, err := buildAuthenticatedCloneURL(host, cloneURL); err == nil && authenticatedURL != "" {
				cloneURL = authenticatedURL
			}

			gitArgs := []string{"clone", cloneURL}
			if input.Directory != "" {
				gitArgs = append(gitArgs, input.Directory)
			}

			_, stdout, stderr := surfacecli.ExecutionStreams(execCtx)
			gitExec := exec.CommandContext(execCtx.ContextOrBackground(), "git", gitArgs...) // #nosec G204 -- invokes fixed git binary with clone args without shell
			gitExec.Stdout = stdout
			gitExec.Stderr = stderr

			if err := gitExec.Run(); err != nil {
				return repoCloneOutput{}, fmt.Errorf("git clone failed: %w", err)
			}

			return repoCloneOutput{
				Owner:     owner,
				Repo:      repoName,
				Directory: input.Directory,
			}, nil
		},
		RenderText: func(_ repoCloneOutput, _ surface.CLITextContext) error {
			return nil
		},
	})
}

func buildAuthenticatedCloneURL(host, cloneURL string) (string, error) {
	authInfo, err := auth.GetAuth(host)
	if err != nil || authInfo.Token == "" || authInfo.User == "" {
		return "", err
	}

	parsed, err := url.Parse(cloneURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse clone URL: %w", err)
	}
	parsed.User = url.UserPassword(authInfo.User, authInfo.Token)
	return parsed.String(), nil
}
