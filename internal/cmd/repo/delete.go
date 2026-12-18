package repo

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
	"golang.org/x/term"
)

type repoDeleteInput struct {
	Repo string `json:"repo"`
	Yes  bool   `json:"yes,omitempty"`
}

type repoDeleteOutput struct {
	FullName string `json:"full_name"`
}

type repoDeletionCommitSummary struct {
	LatestAt      string
	LatestTitle   string
	HasLatestInfo bool
}

func repoDeleteDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoDeleteInput, repoDeleteOutput]{
		ID:      "repo.delete",
		Summary: "Delete a repository",
		Path:    []string{"repo", "delete"},
		Effects: []surface.Effect{surface.EffectExecute},
		Arguments: []surface.CLIArgument{
			{Name: "repo", Description: "Repository (owner/repo)", Required: true},
		},
		Options: []surface.CLIOption{
			surfacecli.YesOption("y", "Delete without prompt only when the repository has no commit history"),
		},
		Decode: func(values surface.CLIValues) (repoDeleteInput, error) {
			return repoDeleteInput{
				Repo: surfacecli.Argument(values, "repo"),
				Yes:  surfacecli.BoolOption(values.Options, surface.CLIOptionYes),
			}, nil
		},
		Validate: func(input repoDeleteInput) error {
			_, _, err := resolveValidatedRepoTarget(input.Repo)
			return err
		},
		PlanSummary: func(input repoDeleteInput) string {
			return fmt.Sprintf("Delete repository %s", input.Repo)
		},
		Execute: func(input repoDeleteInput, execCtx surface.ExecutionContext) (repoDeleteOutput, error) {
			owner, repoName, client, err := cmdruntime.ResolveRepoClientWith(
				execCtx.ContextOrBackground(),
				input.Repo,
				func(_ context.Context, value string) (string, string, error) {
					return cmdruntime.ResolveRepo(value)
				},
			)
			if err != nil {
				return repoDeleteOutput{}, err
			}

			repo, err := client.GetRepo(owner, repoName)
			if err != nil {
				return repoDeleteOutput{}, fmt.Errorf("failed to get repo: %w", err)
			}

			var commitSummary *repoDeletionCommitSummary
			if repositoryHasCommitHistory(repo) {
				historySummary, err := client.GetRepoCommitHistorySummary(owner, repoName, repo.DefaultBranch)
				if err != nil {
					return repoDeleteOutput{}, fmt.Errorf("failed to inspect repo commit history before deletion: %w", err)
				}
				commitSummary = buildRepoDeletionCommitSummary(historySummary)
			}

			stdin, _, stderr := surfacecli.ExecutionStreams(execCtx)
			if err := confirmRepositoryDeletion(stdin, stderr, repo, commitSummary, input.Yes); err != nil {
				return repoDeleteOutput{}, err
			}

			if err := client.DeleteRepo(owner, repoName); err != nil {
				return repoDeleteOutput{}, fmt.Errorf("failed to delete repo: %w", err)
			}

			return repoDeleteOutput{FullName: repo.FullName}, nil
		},
		RenderText: func(output repoDeleteOutput, context surface.CLITextContext) error {
			_, err := fmt.Fprintf(context.Writer, "Deleted repository: %s\n", output.FullName)
			return err
		},
	})
}

func repositoryHasCommitHistory(repo *api.Repository) bool {
	if repo == nil {
		return false
	}
	return strings.TrimSpace(repo.DefaultBranch) != "" || strings.TrimSpace(repo.PushedAt) != ""
}

func confirmRepositoryDeletion(stdin io.Reader, stderr io.Writer, repo *api.Repository, commitSummary *repoDeletionCommitSummary, allowNonInteractive bool) error {
	if repo == nil {
		return fmt.Errorf("repository is required")
	}

	fullRepoName := repo.FullName
	if fullRepoName == "" {
		fullRepoName = strings.Trim(repo.Owner.Login+"/"+repo.Name, "/")
	}

	if !repositoryHasCommitHistory(repo) {
		_, _ = fmt.Fprintf(stderr, "No commit history detected for %s.\n", fullRepoName)
		if allowNonInteractive {
			_, _ = fmt.Fprintf(stderr, "Proceeding with deletion because -y/--yes is allowed only for repositories without commit history.\n")
			return nil
		}
		return promptRepositoryDeletionConfirmation(stdin, stderr, fullRepoName, nil)
	}

	return promptRepositoryDeletionConfirmation(stdin, stderr, fullRepoName, commitSummary)
}

func promptRepositoryDeletionConfirmation(stdin io.Reader, stderr io.Writer, fullRepoName string, commitSummary *repoDeletionCommitSummary) error {
	file, ok := stdin.(*os.File)
	if !ok || !term.IsTerminal(int(file.Fd())) {
		if commitSummary != nil {
			return fmt.Errorf("repository %s has commit history (%s); rerun in an interactive terminal and type the full repository name to confirm deletion", fullRepoName, formatRepoDeletionCommitSummary(commitSummary))
		}
		return fmt.Errorf("repository deletion requires confirmation; rerun interactively or pass --yes only for repositories without commit history")
	}

	_, _ = fmt.Fprint(stderr, buildRepositoryDeletionPrompt(fullRepoName, commitSummary))

	reader := bufio.NewReader(stdin)
	confirmation, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("failed to read deletion confirmation: %w", err)
	}

	if strings.TrimSpace(confirmation) != fullRepoName {
		return fmt.Errorf("deletion aborted: confirmation did not match %s", fullRepoName)
	}

	return nil
}

func buildRepositoryDeletionPrompt(fullRepoName string, commitSummary *repoDeletionCommitSummary) string {
	var builder strings.Builder
	if commitSummary != nil {
		_, _ = fmt.Fprintf(&builder, "Repository %s has commit history and will be permanently deleted.\n", fullRepoName)
		_, _ = fmt.Fprintf(&builder, "Commit history: %s.\n", formatRepoDeletionCommitSummary(commitSummary))
	}
	builder.WriteString("Do not type yes. Enter the full repository name to confirm deletion.\n")
	_, _ = fmt.Fprintf(&builder, "Confirmation (expected: %s): ", fullRepoName)
	return builder.String()
}

func buildRepoDeletionCommitSummary(historySummary *api.RepoCommitHistorySummary) *repoDeletionCommitSummary {
	if historySummary == nil {
		return nil
	}

	summary := &repoDeletionCommitSummary{}
	if historySummary.Latest == nil {
		return summary
	}

	latestAt := strings.TrimSpace(historySummary.Latest.Commit.Committer.Date)
	if latestAt == "" {
		latestAt = strings.TrimSpace(historySummary.Latest.Commit.Author.Date)
	}

	latestTitle := extractCommitTitle(historySummary.Latest.Commit.Message)
	summary.LatestAt = latestAt
	summary.LatestTitle = latestTitle
	summary.HasLatestInfo = latestAt != "" || latestTitle != ""
	return summary
}

func formatRepoDeletionCommitSummary(summary *repoDeletionCommitSummary) string {
	if summary == nil {
		return "commit history detected"
	}

	if summary.HasLatestInfo {
		switch {
		case summary.LatestAt != "" && summary.LatestTitle != "":
			return fmt.Sprintf("latest %s - %s", summary.LatestAt, summary.LatestTitle)
		case summary.LatestAt != "":
			return fmt.Sprintf("latest %s", summary.LatestAt)
		case summary.LatestTitle != "":
			return fmt.Sprintf("latest %s", summary.LatestTitle)
		}
	}
	return "commit history detected"
}

func extractCommitTitle(message string) string {
	message = strings.TrimSpace(message)
	if message == "" {
		return ""
	}

	if newlineIndex := strings.IndexByte(message, '\n'); newlineIndex >= 0 {
		message = message[:newlineIndex]
	}

	return strings.TrimSpace(message)
}
