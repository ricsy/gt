// Package auth 提供主机认证、令牌查询与凭据诊断命令的声明与执行逻辑。
package auth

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
	pkgauth "github.com/ricsy/gt/pkg/auth"
	"golang.org/x/term"
)

func resolveAuthHostForPlan() string {
	return cmdruntime.ResolveCommandHost()
}

type authLoginInput struct {
	Token         string `json:"token,omitempty"`
	TokenProvided bool   `json:"token_provided,omitempty"`
	Username      string `json:"username,omitempty"`
}

type authLogoutInput struct {
	CleanupGit bool `json:"cleanup_git,omitempty"`
}

type authHostInput struct{}

type authTokenInput struct {
	Show bool `json:"show,omitempty"`
}

type authSetupInput struct {
	Overwrite bool `json:"overwrite,omitempty"`
}

type authDoctorInput struct{}

type authStatusOutput struct {
	Host     string `json:"host"`
	LoggedIn bool   `json:"logged_in"`
	User     string `json:"user,omitempty"`
	Source   string `json:"source,omitempty"`
}

type authTokenOutput struct {
	Host  string `json:"host"`
	Token string `json:"token"`
}

// SurfaceDeclarations 返回 auth 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		authLoginDeclaration(),
		authLogoutDeclaration(),
		authStatusDeclaration(),
		authTokenDeclaration(),
		authSetupDeclaration(),
		authDoctorDeclaration(),
	}
}

func authLoginDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[authLoginInput, surfacecli.ActionResult]{
		ID:          "auth.login",
		Summary:     "Login to a host",
		Description: "Login to a git host with a token.",
		Path:        []string{"auth", "login"},
		Effects:     []surface.Effect{surface.EffectWrite},
		Options: []surface.CLIOption{
			{Name: "token", Shorthand: "t", Description: "Authentication token", Kind: surface.CLIValueString},
			{Name: "username", Shorthand: "u", Description: "Username", Kind: surface.CLIValueString},
		},
		Decode: func(values surface.CLIValues) (authLoginInput, error) {
			return authLoginInput{
				Token:         surfacecli.StringOption(values.Options, "token"),
				TokenProvided: surfacecli.Provided(values, "token"),
				Username:      surfacecli.StringOption(values.Options, "username"),
			}, nil
		},
		Validate: func(input authLoginInput) error {
			if _, err := cmdruntime.ResolveCommandHostStrict(); err != nil {
				return err
			}
			if input.TokenProvided && strings.TrimSpace(input.Token) == "" {
				return fmt.Errorf("token cannot be empty")
			}
			return nil
		},
		PlanSummary: func(_ authLoginInput) string {
			return fmt.Sprintf("Store authentication credentials for %s", resolveAuthHostForPlan())
		},
		Execute: func(input authLoginInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			host, err := cmdruntime.ResolveCommandHostStrict()
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			token := strings.TrimSpace(input.Token)
			if token == "" {
				if input.TokenProvided {
					return surfacecli.ActionResult{}, fmt.Errorf("token cannot be empty")
				}
				stdin, _, stderr := surfacecli.ExecutionStreams(execCtx)
				readToken, err := readTokenFromStreams(stdin, stderr, host)
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				token = readToken
			}
			username := input.Username
			if username == "" {
				username = "user"
			}

			if err := pkgauth.Login(host, token, username); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to login: %w", err)
			}

			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Logged in to %s\n", host),
				Data:    map[string]string{"host": host, "username": username},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func authLogoutDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[authLogoutInput, surfacecli.ActionResult]{
		ID:          "auth.logout",
		Summary:     "Logout from a host",
		Description: "Remove authentication for a git host.",
		Path:        []string{"auth", "logout"},
		Effects:     []surface.Effect{surface.EffectWrite},
		Options: []surface.CLIOption{
			{Name: "cleanup-git", Description: "Also clear git credentials for the current host", Kind: surface.CLIValueBool},
		},
		Decode: func(values surface.CLIValues) (authLogoutInput, error) {
			return authLogoutInput{
				CleanupGit: surfacecli.BoolOption(values.Options, "cleanup-git"),
			}, nil
		},
		Validate: func(_ authLogoutInput) error {
			_, err := cmdruntime.ResolveCommandHostStrict()
			return err
		},
		PlanSummary: func(_ authLogoutInput) string {
			return fmt.Sprintf("Remove authentication for %s", resolveAuthHostForPlan())
		},
		Execute: func(input authLogoutInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			ctx := execCtx.ContextOrBackground()
			host, err := cmdruntime.ResolveCommandHostStrict()
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if !pkgauth.IsLoggedIn(host) {
				return surfacecli.ActionResult{}, fmt.Errorf("not logged in to %s", host)
			}

			authInfo, _ := pkgauth.GetAuth(host)
			if err := pkgauth.Logout(host); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to logout: %w", err)
			}

			if input.CleanupGit {
				if err := clearGitCredentialsForHost(ctx, host, authInfo.User); err != nil {
					return surfacecli.ActionResult{}, fmt.Errorf("logged out from %s but failed to clear git credentials: %w", host, err)
				}
				return surfacecli.ActionResult{
					Message: fmt.Sprintf("Logged out from %s and cleared git credentials\n", host),
					Data:    map[string]any{"host": host, "cleanup_git": true},
				}, nil
			}

			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Logged out from %s\n", host),
				Data:    map[string]any{"host": host, "cleanup_git": false},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func authStatusDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[authHostInput, authStatusOutput]{
		ID:          "auth.status",
		Summary:     "Show authentication status",
		Description: "Show the current authentication status for a host.",
		Path:        []string{"auth", "status"},
		Effects:     []surface.Effect{surface.EffectRead},
		Decode: func(_ surface.CLIValues) (authHostInput, error) {
			return authHostInput{}, nil
		},
		Handler: func(_ authHostInput, _ surface.ExecutionContext) (authStatusOutput, error) {
			host, err := cmdruntime.ResolveCommandHostStrict()
			if err != nil {
				return authStatusOutput{}, err
			}
			a, source, err := pkgauth.GetAuthWithSource(host)
			if err != nil {
				if errors.Is(err, pkgauth.ErrNotLoggedIn) {
					return authStatusOutput{Host: host, LoggedIn: false}, nil
				}
				return authStatusOutput{}, err
			}
			return authStatusOutput{Host: host, LoggedIn: true, User: a.User, Source: source}, nil
		},
		RenderText: func(output authStatusOutput, context surface.CLITextContext) error {
			if !output.LoggedIn {
				_, err := fmt.Fprintf(context.Writer, "Not logged in to %s\n", output.Host)
				return err
			}
			if output.Source == "env" {
				_, err := fmt.Fprintf(context.Writer, "Logged in to %s (source: env)\n", output.Host)
				return err
			}
			source := output.Source
			if source == "" {
				source = "stored"
			}
			_, err := fmt.Fprintf(context.Writer, "Logged in to %s as %s (source: %s)\n", output.Host, output.User, source)
			return err
		},
	})
}

func authTokenDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[authTokenInput, authTokenOutput]{
		ID:          "auth.token",
		Summary:     "Show authentication token",
		Description: "Show the authentication token for a host. Output is masked unless --show is used.",
		Path:        []string{"auth", "token"},
		Effects:     []surface.Effect{surface.EffectRead},
		Options: []surface.CLIOption{
			{Name: "show", Description: "Print the full token value", Kind: surface.CLIValueBool},
		},
		Decode: func(values surface.CLIValues) (authTokenInput, error) {
			return authTokenInput{
				Show: surfacecli.BoolOption(values.Options, "show"),
			}, nil
		},
		Handler: func(input authTokenInput, _ surface.ExecutionContext) (authTokenOutput, error) {
			host, err := cmdruntime.ResolveCommandHostStrict()
			if err != nil {
				return authTokenOutput{}, err
			}
			token, err := pkgauth.GetToken(host)
			if err != nil {
				return authTokenOutput{}, fmt.Errorf("failed to get token: %w", err)
			}
			if !input.Show {
				token = cmdruntime.MaskToken(token)
			}
			return authTokenOutput{Host: host, Token: token}, nil
		},
		RenderText: func(output authTokenOutput, context surface.CLITextContext) error {
			_, err := fmt.Fprintln(context.Writer, output.Token)
			return err
		},
	})
}

func authSetupDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[authSetupInput, surfacecli.ActionResult]{
		ID:          "auth.setup",
		Summary:     "Configure git credentials for a host",
		Description: "Write the current host token into git credential storage for HTTPS git operations.",
		Path:        []string{"auth", "setup"},
		Effects:     []surface.Effect{surface.EffectWrite, surface.EffectExecute},
		Options: []surface.CLIOption{
			{Name: "overwrite", Description: "Clear existing git credentials for the host before writing the new one", Kind: surface.CLIValueBool},
		},
		Decode: func(values surface.CLIValues) (authSetupInput, error) {
			return authSetupInput{
				Overwrite: surfacecli.BoolOption(values.Options, "overwrite"),
			}, nil
		},
		Validate: func(_ authSetupInput) error {
			_, err := cmdruntime.ResolveCommandHostStrict()
			return err
		},
		PlanSummary: func(_ authSetupInput) string {
			return fmt.Sprintf("Configure git credentials for %s", resolveAuthHostForPlan())
		},
		Execute: func(input authSetupInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			ctx := execCtx.ContextOrBackground()
			host, err := cmdruntime.ResolveCommandHostStrict()
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			authInfo, err := pkgauth.GetAuth(host)
			if err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to get stored auth: %w", err)
			}
			if authInfo.User == "" {
				return surfacecli.ActionResult{}, fmt.Errorf("stored auth for %s does not include a username; run gt auth login --username <name>", host)
			}
			if authInfo.Token == "" {
				return surfacecli.ActionResult{}, fmt.Errorf("stored auth for %s does not include a token", host)
			}

			if input.Overwrite {
				if err := clearGitCredentialsForHost(ctx, host, authInfo.User); err != nil {
					return surfacecli.ActionResult{}, fmt.Errorf("failed to clear existing git credentials: %w", err)
				}
			}

			if err := cmdruntime.GitCredentialApprove(ctx, host, authInfo.User, authInfo.Token); err != nil {
				return surfacecli.ActionResult{}, err
			}

			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Configured git credentials for %s as %s\n", host, authInfo.User),
				Data:    map[string]string{"host": host, "user": authInfo.User},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func authDoctorDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[authDoctorInput, cmdruntime.AuthDoctorReport]{
		ID:          "auth.doctor",
		Summary:     "Diagnose git authentication for a host",
		Description: "Inspect stored auth, git credential state, and local git remote access for a host.",
		Path:        []string{"auth", "doctor"},
		Effects:     []surface.Effect{surface.EffectRead},
		Decode: func(_ surface.CLIValues) (authDoctorInput, error) {
			return authDoctorInput{}, nil
		},
		Handler: func(_ authDoctorInput, execCtx surface.ExecutionContext) (cmdruntime.AuthDoctorReport, error) {
			ctx := execCtx.ContextOrBackground()
			host, err := cmdruntime.ResolveCommandHostStrict()
			if err != nil {
				return cmdruntime.AuthDoctorReport{}, err
			}
			report, err := cmdruntime.RunAuthDoctor(ctx, host)
			if err != nil {
				return cmdruntime.AuthDoctorReport{}, err
			}

			if report.StoredAuthErr != "" {
				return cmdruntime.AuthDoctorReport{}, surface.WithStructuredResult(report, fmt.Errorf("doctor found issues: run gt auth login --username <name> --token <token>"))
			}
			if report.GitCredentialErr != "" || !report.AuthUserMatchesGit {
				return cmdruntime.AuthDoctorReport{}, surface.WithStructuredResult(report, fmt.Errorf("doctor found issues: run gt auth setup --overwrite"))
			}
			return report, nil
		},
		RenderText: func(output cmdruntime.AuthDoctorReport, context surface.CLITextContext) error {
			renderAuthDoctorText(context.Writer, output.Host, output)
			if output.ReadyForHTTPSGit {
				_, err := fmt.Fprintln(context.Writer, "Doctor: OK")
				return err
			}
			return nil
		},
	})
}

func renderAuthDoctorText(w io.Writer, host string, report cmdruntime.AuthDoctorReport) {
	_, _ = fmt.Fprintf(w, "Host: %s\n", host)
	if report.StoredAuthErr != "" {
		_, _ = fmt.Fprintf(w, "Stored auth: missing (%s)\n", report.StoredAuthErr)
	} else {
		_, _ = fmt.Fprintf(w, "Stored auth: ok as %s\n", report.StoredAuth.User)
	}

	if report.CredentialHelperErr != "" {
		_, _ = fmt.Fprintf(w, "Git credential helper: unavailable (%s)\n", report.CredentialHelperErr)
	} else if report.CredentialHelper == "" {
		_, _ = fmt.Fprintf(w, "Git credential helper: not configured\n")
	} else {
		_, _ = fmt.Fprintf(w, "Git credential helper: %s\n", report.CredentialHelper)
	}

	if report.GitCredentialErr != "" {
		_, _ = fmt.Fprintf(w, "Git credential lookup: failed (%s)\n", report.GitCredentialErr)
	} else {
		_, _ = fmt.Fprintf(w, "Git credential lookup: ok as %s\n", report.GitCredential.User)
	}

	if len(report.CredentialTargets) > 1 {
		_, _ = fmt.Fprintf(w, "Credential targets: multiple entries found for %s\n", host)
		for _, target := range report.CredentialTargets {
			_, _ = fmt.Fprintf(w, "  - %s (%s)\n", target.Target, target.User)
		}
	}

	if report.StoredAuthErr == "" && report.GitCredentialErr == "" && !report.AuthUserMatchesGit {
		_, _ = fmt.Fprintf(w, "Credential mismatch: stored auth user is %s, git credential user is %s\n", report.StoredAuth.User, report.GitCredential.User)
		_, _ = fmt.Fprintf(w, "Recommendation: gt auth setup --overwrite\n")
	}

	if report.CurrentDirectoryRepoErr != "" {
		_, _ = fmt.Fprintf(w, "Current directory git status: failed (%s)\n", report.CurrentDirectoryRepoErr)
	} else if !report.CurrentDirectoryIsRepo {
		_, _ = fmt.Fprintf(w, "Current directory git status: not a git worktree\n")
	} else {
		_, _ = fmt.Fprintf(w, "Current directory git status: git worktree\n")
	}

	if report.OriginURL != "" {
		_, _ = fmt.Fprintf(w, "Origin URL: %s\n", report.OriginURL)
		if report.OriginAccessErr != "" {
			_, _ = fmt.Fprintf(w, "Origin access: failed (%s)\n", report.OriginAccessErr)
		} else if report.OriginAccessOK {
			_, _ = fmt.Fprintf(w, "Origin access: ok\n")
		}
	} else if report.OriginURLErr != "" {
		_, _ = fmt.Fprintf(w, "Origin URL: unavailable (%s)\n", report.OriginURLErr)
	}
}

func clearGitCredentialsForHost(ctx context.Context, host, username string) error {
	if err := cmdruntime.GitCredentialReject(ctx, host, ""); err != nil {
		return err
	}
	if username != "" {
		if err := cmdruntime.GitCredentialReject(ctx, host, username); err != nil {
			return err
		}
	}

	targets, err := cmdruntime.GitCredentialTargetsList(ctx, host)
	if err != nil {
		return err
	}
	for _, target := range targets {
		if err := cmdruntime.GitCredentialTargetDelete(ctx, target.Target); err != nil {
			return err
		}
	}

	return nil
}

func readTokenFromStreams(input io.Reader, stderr io.Writer, host string) (string, error) {
	_, _ = fmt.Fprintf(stderr, "Enter token for %s: ", host)

	if file, ok := input.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		tokenBytes, err := term.ReadPassword(int(file.Fd()))
		_, _ = fmt.Fprintln(stderr)
		if err != nil {
			return "", fmt.Errorf("failed to read token: %w", err)
		}

		token := strings.TrimSpace(string(tokenBytes))
		if token == "" {
			return "", fmt.Errorf("token cannot be empty")
		}
		return token, nil
	}

	reader := bufio.NewReader(input)
	token, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("failed to read token: %w", err)
	}
	_, _ = fmt.Fprintln(stderr)

	token = strings.TrimSpace(token)
	if token == "" {
		return "", fmt.Errorf("token cannot be empty")
	}
	return token, nil
}
