package repo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/pkg/api"
)

type repoCreatePushDiagnostics struct {
	Host                string
	CloneURLMode        string
	CloneURL            string
	CloneURLErr         error
	AuthReport          cmdruntime.AuthDoctorReport
	InsideWorkTree      bool
	WorkTreeErr         error
	OriginURL           string
	OriginErr           error
	ReachabilityChecked bool
	ReachabilityErr     error
	PreferredBranch     string
	CanceledErr         error
}

// collectRepoCreatePushDiagnostics 在执行上下文约束下采集建仓后的推送诊断数据，遇到取消或超时立即短路。
func collectRepoCreatePushDiagnostics(ctx context.Context, repo *api.Repository, cloneURLMode string) repoCreatePushDiagnostics {
	host, hostErr := cmdruntime.ResolveCommandHostStrict()
	if hostErr != nil {
		return repoCreatePushDiagnostics{
			CloneURLMode:    cloneURLMode,
			CloneURLErr:     hostErr,
			PreferredBranch: repoPrimaryBranch,
		}
	}
	diag := repoCreatePushDiagnostics{
		Host:            host,
		CloneURLMode:    cloneURLMode,
		PreferredBranch: repoPrimaryBranch,
	}

	cloneURL, err := resolveRepoCloneURL(host, repo.Owner.Login, repo.Name, repo.CloneURL, repo.SSHURL, cloneURLMode)
	if err != nil {
		diag.CloneURLErr = err
		return diag
	}
	diag.CloneURL = cloneURL

	report, err := cmdruntime.RunAuthDoctor(ctx, host)
	if err != nil {
		diag.CanceledErr = err
		return diag
	}
	diag.AuthReport = report

	insideWorkTree, workTreeErr := cmdruntime.GitIsInsideWorkTree(ctx)
	if termErr := cmdruntime.ContextTerminationError(ctx, workTreeErr); termErr != nil {
		diag.CanceledErr = termErr
		return diag
	}
	if workTreeErr != nil {
		diag.WorkTreeErr = workTreeErr
		return diag
	}
	diag.InsideWorkTree = insideWorkTree
	if !insideWorkTree {
		diag.PreferredBranch = preferredRepoPushBranch(ctx)
		return diag
	}

	originURL, originErr := cmdruntime.GitRemoteGetURL(ctx, "origin")
	if termErr := cmdruntime.ContextTerminationError(ctx, originErr); termErr != nil {
		diag.CanceledErr = termErr
		return diag
	}
	if originErr != nil {
		diag.OriginErr = originErr
		diag.PreferredBranch = preferredRepoPushBranch(ctx)
		return diag
	}
	diag.OriginURL = originURL

	if cloneURLMode == cloneURLModeSSH {
		return diag
	}
	if report.StoredAuthErr != "" || report.GitCredentialErr != "" || !report.AuthUserMatchesGit {
		return diag
	}

	targetURL := cloneURL
	if isSSHRemote(originURL) || originURL != cloneURL {
		targetURL = cloneURL
	}
	diag.ReachabilityChecked = true
	if err := cmdruntime.GitLsRemote(ctx, targetURL); err != nil {
		if termErr := cmdruntime.ContextTerminationError(ctx, err); termErr != nil {
			diag.CanceledErr = termErr
			return diag
		}
		diag.ReachabilityErr = err
	}
	return diag
}

// renderRepoCreatePushDiagnostics 将已采集的推送诊断结果纯渲染为文本输出。
func renderRepoCreatePushDiagnostics(w io.Writer, diag repoCreatePushDiagnostics) {
	if w == nil {
		return
	}

	_, _ = fmt.Fprintln(w, "Push diagnostics:")
	_, _ = fmt.Fprintln(w, "- Repository creation: success")
	if diag.CloneURLErr != nil {
		_, _ = fmt.Fprintf(w, "- Remote URL: unavailable (%v)\n", diag.CloneURLErr)
		return
	}
	_, _ = fmt.Fprintf(w, "- Suggested remote URL: %s\n", diag.CloneURL)
	if diag.CanceledErr != nil {
		_, _ = fmt.Fprintf(w, "- Diagnostics skipped: %v\n", diag.CanceledErr)
		return
	}

	report := diag.AuthReport
	if diag.CloneURLMode == cloneURLModeHTTPS {
		if report.StoredAuthErr != "" {
			_, _ = fmt.Fprintf(w, "- HTTPS auth: missing stored auth for %s. Run: gt auth login --username <name> --token <token>\n", diag.Host)
		} else if report.GitCredentialErr != "" || !report.AuthUserMatchesGit {
			_, _ = fmt.Fprintf(w, "- HTTPS auth: not ready for git push. Run: gt auth setup --overwrite\n")
		} else {
			_, _ = fmt.Fprintf(w, "- HTTPS auth: ready\n")
		}
	} else {
		_, _ = fmt.Fprintf(w, "- Remote mode: SSH (gt does not validate SSH agent keys here)\n")
	}

	if diag.WorkTreeErr != nil {
		_, _ = fmt.Fprintf(w, "- Local repository check: failed (%v)\n", diag.WorkTreeErr)
		return
	}
	if !diag.InsideWorkTree {
		_, _ = fmt.Fprintf(w, "- Local repository check: current directory is not a git worktree\n")
		_, _ = fmt.Fprintf(w, "- Next steps:\n")
		_, _ = fmt.Fprintf(w, "  git remote add origin %s\n", diag.CloneURL)
		_, _ = fmt.Fprintf(w, "  git push -u origin %s\n", diag.PreferredBranch)
		return
	}

	if diag.OriginErr != nil {
		_, _ = fmt.Fprintf(w, "- Origin remote: missing\n")
		_, _ = fmt.Fprintf(w, "- Next steps:\n")
		_, _ = fmt.Fprintf(w, "  git remote add origin %s\n", diag.CloneURL)
		_, _ = fmt.Fprintf(w, "  git push -u origin %s\n", diag.PreferredBranch)
		return
	}

	if diag.OriginURL == diag.CloneURL {
		_, _ = fmt.Fprintf(w, "- Origin remote: already points to the new repository\n")
	} else {
		_, _ = fmt.Fprintf(w, "- Origin remote: points to %s\n", diag.OriginURL)
		_, _ = fmt.Fprintf(w, "- Update command:\n")
		_, _ = fmt.Fprintf(w, "  git remote set-url origin %s\n", diag.CloneURL)
	}

	if diag.CloneURLMode == cloneURLModeSSH {
		_, _ = fmt.Fprintf(w, "- SSH reachability: skipped\n")
		return
	}

	if report.StoredAuthErr != "" || report.GitCredentialErr != "" || !report.AuthUserMatchesGit {
		_, _ = fmt.Fprintf(w, "- HTTPS reachability: skipped until auth is fixed\n")
		return
	}

	if diag.ReachabilityErr != nil {
		_, _ = fmt.Fprintf(w, "- HTTPS reachability: failed (%v)\n", diag.ReachabilityErr)
		_, _ = fmt.Fprintf(w, "- Recommendation: run gt auth setup --overwrite\n")
		return
	}

	if diag.ReachabilityChecked {
		_, _ = fmt.Fprintf(w, "- HTTPS reachability: ok\n")
	}
}

func isSSHRemote(remoteURL string) bool {
	return strings.HasPrefix(remoteURL, "git@") || strings.HasPrefix(remoteURL, "ssh://")
}

func preferredRepoPushBranch(ctx context.Context) string {
	branch, err := cmdruntime.GitCurrentBranch(ctx)
	if err != nil || strings.TrimSpace(branch) == "" {
		return repoPrimaryBranch
	}

	return strings.TrimSpace(branch)
}
