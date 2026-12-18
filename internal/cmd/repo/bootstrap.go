package repo

import (
	"fmt"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/config"
)

const (
	cloneURLModeHTTPS = "https"
	cloneURLModeSSH   = "ssh"
)

type repoBootstrapInput struct {
	repoCreateInput
	RemoteName string `json:"remote_name,omitempty"`
	Push       bool   `json:"push"`
}

type repoBootstrapOutput struct {
	Repository *api.Repository `json:"repository"`
	RemoteName string          `json:"remote_name"`
	CloneURL   string          `json:"clone_url"`
	Pushed     bool            `json:"pushed"`
	Branch     string          `json:"branch,omitempty"`
}

func validateCloneURLMode(mode string) error {
	switch mode {
	case "", cloneURLModeHTTPS, cloneURLModeSSH:
		return nil
	default:
		return fmt.Errorf("invalid clone url mode %q: expected https or ssh", mode)
	}
}

func resolveRepoCloneURL(host string, repoOwner, repoName, httpsURL, sshURL, mode string) (string, error) {
	if err := validateCloneURLMode(mode); err != nil {
		return "", err
	}

	switch mode {
	case cloneURLModeSSH:
		if sshURL != "" {
			return sshURL, nil
		}
		return config.RepoGitSSHURL(host, repoOwner, repoName), nil
	default:
		if httpsURL != "" {
			return httpsURL, nil
		}
		return config.RepoGitHTTPSURL(host, repoOwner, repoName), nil
	}
}

func repoBootstrapDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoBootstrapInput, repoBootstrapOutput]{
		ID:      "repo.bootstrap",
		Summary: "Create a repository and connect the current git worktree",
		Path:    []string{"repo", "bootstrap"},
		Effects: []surface.Effect{surface.EffectExecute},
		Options: append(
			repoCreateCLIOptionList("Remote URL mode to configure: https or ssh"),
			surface.CLIOption{Name: "remote-name", Description: "Remote name to create or update", Kind: surface.CLIValueString, Default: "origin"},
			surface.CLIOption{Name: "push", Description: "Push the current branch after wiring the remote", Kind: surface.CLIValueBool, Default: true},
		),
		Decode: func(values surface.CLIValues) (repoBootstrapInput, error) {
			return repoBootstrapInput{
				repoCreateInput: decodeRepoCreateInput(values),
				RemoteName:      surfacecli.StringOption(values.Options, "remote-name"),
				Push:            surfacecli.BoolOption(values.Options, "push"),
			}, nil
		},
		Validate: func(input repoBootstrapInput) error {
			if err := validateRepoCreateInput(input.repoCreateInput); err != nil {
				return err
			}
			if err := validateCloneURLMode(input.CloneURLMode); err != nil {
				return err
			}
			remoteName := strings.TrimSpace(input.RemoteName)
			if remoteName == "" {
				return fmt.Errorf("remote name cannot be empty")
			}
			if strings.HasPrefix(remoteName, "-") {
				return fmt.Errorf("invalid remote name %q: must not start with '-'", input.RemoteName)
			}
			return nil
		},
		PlanSummary: func(input repoBootstrapInput) string {
			return fmt.Sprintf("Create repository %s and connect remote %s", input.Name, input.RemoteName)
		},
		Execute: func(input repoBootstrapInput, execCtx surface.ExecutionContext) (repoBootstrapOutput, error) {
			ctx := execCtx.ContextOrBackground()
			host, err := cmdruntime.ResolveCommandHostStrict()
			if err != nil {
				return repoBootstrapOutput{}, err
			}
			if err := validateCloneURLMode(input.CloneURLMode); err != nil {
				return repoBootstrapOutput{}, err
			}

			insideWorkTree, err := cmdruntime.GitIsInsideWorkTree(ctx)
			if err != nil {
				return repoBootstrapOutput{}, fmt.Errorf("failed to inspect current git worktree: %w", err)
			}
			if !insideWorkTree {
				return repoBootstrapOutput{}, fmt.Errorf("current directory is not a git worktree")
			}

			var branch string
			if input.Push {
				branch, err = cmdruntime.GitCurrentBranch(ctx)
				if err != nil {
					return repoBootstrapOutput{}, fmt.Errorf("failed to detect current branch: %w", err)
				}
				if branch == "" {
					return repoBootstrapOutput{}, fmt.Errorf("current branch is empty")
				}

				if input.CloneURLMode == "" || input.CloneURLMode == cloneURLModeHTTPS {
					report, err := cmdruntime.RunAuthDoctor(ctx, host)
					if err != nil {
						return repoBootstrapOutput{}, fmt.Errorf("HTTPS auth diagnostics canceled: %w", err)
					}
					if report.StoredAuthErr != "" {
						return repoBootstrapOutput{}, fmt.Errorf("HTTPS auth is not ready: run gt auth login --username <name> --token <token>")
					}
					if report.GitCredentialErr != "" || !report.AuthUserMatchesGit {
						return repoBootstrapOutput{}, fmt.Errorf("HTTPS git credentials are not ready: run gt auth setup --overwrite")
					}
				}
			}

			repo, err := createRepoFromInput(ctx, input.repoCreateInput)
			if err != nil {
				return repoBootstrapOutput{}, err
			}

			cloneURL, err := resolveRepoCloneURL(host, repo.Owner.Login, repo.Name, repo.CloneURL, repo.SSHURL, input.CloneURLMode)
			if err != nil {
				return repoBootstrapOutput{}, err
			}

			if originURL, err := cmdruntime.GitRemoteGetURL(ctx, input.RemoteName); err != nil {
				if termErr := cmdruntime.ContextTerminationError(ctx, err); termErr != nil {
					return repoBootstrapOutput{}, fmt.Errorf("repository created at %s, but remote inspection canceled: %w", repo.HTMLURL, termErr)
				}
				if err := cmdruntime.GitRemoteAdd(ctx, input.RemoteName, cloneURL); err != nil {
					return repoBootstrapOutput{}, fmt.Errorf("repository created at %s, but failed to add remote %s: %w", repo.HTMLURL, input.RemoteName, err)
				}
			} else if originURL != cloneURL {
				if err := cmdruntime.GitRemoteSetURL(ctx, input.RemoteName, cloneURL); err != nil {
					return repoBootstrapOutput{}, fmt.Errorf("repository created at %s, but failed to update remote %s: %w", repo.HTMLURL, input.RemoteName, err)
				}
			}

			if !input.Push {
				return repoBootstrapOutput{
					Repository: repo,
					RemoteName: input.RemoteName,
					CloneURL:   cloneURL,
					Pushed:     false,
				}, nil
			}

			if err := cmdruntime.GitPushUpstream(ctx, input.RemoteName, branch); err != nil {
				return repoBootstrapOutput{}, fmt.Errorf("repository created at %s, remote configured to %s, but push failed: %w", repo.HTMLURL, cloneURL, err)
			}

			return repoBootstrapOutput{
				Repository: repo,
				RemoteName: input.RemoteName,
				CloneURL:   cloneURL,
				Pushed:     true,
				Branch:     branch,
			}, nil
		},
		RenderText: func(output repoBootstrapOutput, context surface.CLITextContext) error {
			_, _ = fmt.Fprintf(context.Writer, "Repository created: %s\n", output.Repository.HTMLURL)
			_, _ = fmt.Fprintf(context.Writer, "Remote %s: %s\n", output.RemoteName, output.CloneURL)
			if !output.Pushed {
				_, err := fmt.Fprintln(context.Writer, "Bootstrap: remote configured, push skipped")
				return err
			}
			_, err := fmt.Fprintf(context.Writer, "Bootstrap: pushed %s to %s/%s\n", output.Branch, output.RemoteName, output.Branch)
			return err
		},
	})
}
