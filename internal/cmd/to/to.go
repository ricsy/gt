// Package to 提供在浏览器中打开仓库或命名空间页面的命令声明与执行逻辑。
package to

import (
	"context"
	"fmt"
	"strings"

	"github.com/pkg/browser"
	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/auth"
	"github.com/ricsy/gt/pkg/config"
)

func newToAPIClient(ctx context.Context) (*api.Client, error) {
	host, err := cmdruntime.ResolveCommandHostStrict()
	if err != nil {
		return nil, err
	}
	token, err := auth.GetToken(host)
	if err != nil {
		token = ""
	}
	return cmdruntime.NewCommandAPIClient(ctx, host, token), nil
}

var resolveCurrentUser = auth.CurrentUser
var openBrowserURL = browser.OpenURL
var verifyToRepoExists = func(ctx context.Context, owner, repo string) error {
	client, err := newToAPIClient(ctx)
	if err != nil {
		return err
	}
	if _, err := client.GetRepo(owner, repo); err != nil {
		if isToNotFoundError(err) {
			return fmt.Errorf("repository not found: %s/%s", owner, repo)
		}
		return fmt.Errorf("failed to verify repository %s/%s: %w", owner, repo, err)
	}
	return nil
}
var verifyToNamespaceExists = func(ctx context.Context, namespace string) error {
	client, err := newToAPIClient(ctx)
	if err != nil {
		return err
	}
	if _, err := client.GetUser(namespace); err == nil {
		return nil
	} else if !isToNotFoundError(err) {
		return fmt.Errorf("failed to verify user %s: %w", namespace, err)
	}

	if _, err := client.GetOrg(namespace); err == nil {
		return nil
	} else if !isToNotFoundError(err) {
		return fmt.Errorf("failed to verify organization %s: %w", namespace, err)
	}

	return fmt.Errorf("namespace not found: %s", namespace)
}

type toTargetKind string

const (
	toTargetKindRepo      toTargetKind = "repo"
	toTargetKindNamespace toTargetKind = "namespace"
)

type resolvedToTarget struct {
	Kind      toTargetKind
	URL       string
	Namespace string
	Owner     string
	Repo      string
}

type toInput struct {
	Target string `json:"target,omitempty"`
	Repo   bool   `json:"repo,omitempty"`
}

type toOutput struct {
	URL string `json:"url"`
}

// SurfaceDeclarations 返回 to 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[toInput, toOutput]{
			ID:      "gt.to",
			Summary: "Open a repository or namespace in the browser",
			Path:    []string{"to"},
			Effects: []surface.Effect{surface.EffectExecute},
			Arguments: []surface.CLIArgument{
				{Name: "target", Description: "Repository or namespace to open", Required: false},
			},
			Options: []surface.CLIOption{
				{
					Name:        "repo",
					Shorthand:   "r",
					Description: "Treat a single-segment target as a repository owned by the authenticated user",
					Kind:        surface.CLIValueBool,
				},
			},
			Decode: func(values surface.CLIValues) (toInput, error) {
				return toInput{
					Target: surfacecli.Argument(values, "target"),
					Repo:   surfacecli.BoolOption(values.Options, "repo"),
				}, nil
			},
			PlanSummary: func(input toInput) string {
				if input.Target == "" {
					return "Open current repository in the browser"
				}
				return fmt.Sprintf("Open %s in the browser", input.Target)
			},
			Execute: func(input toInput, execCtx surface.ExecutionContext) (toOutput, error) {
				ctx := execCtx.ContextOrBackground()
				resolvedTarget, err := resolveToTarget(ctx, input.Target, input.Repo)
				if err != nil {
					return toOutput{}, err
				}
				if err := validateToTarget(ctx, resolvedTarget); err != nil {
					return toOutput{}, err
				}
				if err := openBrowserURL(resolvedTarget.URL); err != nil {
					return toOutput{}, fmt.Errorf("failed to open browser: %w", err)
				}
				return toOutput{URL: resolvedTarget.URL}, nil
			},
			RenderText: func(output toOutput, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Opened: %s\n", output.URL)
				return err
			},
		}),
	}
}

func resolveToTargetURL(ctx context.Context, target string, treatAsRepo bool) (string, error) {
	resolvedTarget, err := resolveToTarget(ctx, target, treatAsRepo)
	if err != nil {
		return "", err
	}
	return resolvedTarget.URL, nil
}

func resolveToTarget(ctx context.Context, target string, treatAsRepo bool) (*resolvedToTarget, error) {
	host, err := cmdruntime.ResolveCommandHostStrict()
	if err != nil {
		return nil, err
	}
	baseURL := config.WebURL(host)
	target = strings.TrimSpace(target)

	if target == "" {
		owner, repoName, err := cmdruntime.ResolveRepoFlag(ctx, "")
		if err != nil {
			return nil, err
		}
		return &resolvedToTarget{
			Kind:  toTargetKindRepo,
			URL:   fmt.Sprintf("%s/%s/%s", baseURL, owner, repoName),
			Owner: owner,
			Repo:  repoName,
		}, nil
	}

	if strings.Contains(target, "/") {
		owner, repoName, err := cmdruntime.ResolveRepo(target)
		if err != nil {
			return nil, err
		}
		return &resolvedToTarget{
			Kind:  toTargetKindRepo,
			URL:   fmt.Sprintf("%s/%s/%s", baseURL, owner, repoName),
			Owner: owner,
			Repo:  repoName,
		}, nil
	}

	if treatAsRepo {
		currentUser, err := resolveCurrentUser(host)
		if err != nil {
			return nil, fmt.Errorf("authenticated user is required to resolve repo target %q: %w", target, err)
		}
		if err := cmdruntime.EnforceRepoScopeOwner(currentUser); err != nil {
			return nil, err
		}
		return &resolvedToTarget{
			Kind:  toTargetKindRepo,
			URL:   fmt.Sprintf("%s/%s/%s", baseURL, currentUser, target),
			Owner: currentUser,
			Repo:  target,
		}, nil
	}

	return &resolvedToTarget{
		Kind:      toTargetKindNamespace,
		URL:       fmt.Sprintf("%s/%s", baseURL, target),
		Namespace: target,
	}, nil
}

func validateToTarget(ctx context.Context, target *resolvedToTarget) error {
	if target == nil {
		return fmt.Errorf("target is required")
	}

	switch target.Kind {
	case toTargetKindRepo:
		return verifyToRepoExists(ctx, target.Owner, target.Repo)
	case toTargetKindNamespace:
		return verifyToNamespaceExists(ctx, target.Namespace)
	default:
		return fmt.Errorf("unsupported target kind: %s", target.Kind)
	}
}

func isToNotFoundError(err error) bool {
	return api.IsNotFound(err) || (err != nil && strings.Contains(err.Error(), "unexpected status code: 404"))
}
