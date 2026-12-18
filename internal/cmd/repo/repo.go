package repo

import (
	"context"
	"fmt"
	"io"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

const (
	repoPrimaryBranch = "main"
)

type repoListInput struct {
	Owner   string `json:"owner,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
	Limit   int    `json:"limit,omitempty"`
	surfacecli.OutputControl
}

type repoViewInput struct {
	Repo string `json:"repo,omitempty"`
}

type repoCreateInput struct {
	Name                      string `json:"name"`
	Description               string `json:"description,omitempty"`
	Homepage                  string `json:"homepage,omitempty"`
	Private                   bool   `json:"private"`
	PrivateProvided           bool   `json:"private_provided,omitempty"`
	Public                    bool   `json:"public,omitempty"`
	PublicProvided            bool   `json:"public_provided,omitempty"`
	HasIssues                 bool   `json:"has_issues"`
	HasIssuesProvided         bool   `json:"has_issues_provided,omitempty"`
	HasWiki                   bool   `json:"has_wiki"`
	HasWikiProvided           bool   `json:"has_wiki_provided,omitempty"`
	CanComment                bool   `json:"can_comment"`
	CanCommentProvided        bool   `json:"can_comment_provided,omitempty"`
	AutoInit                  bool   `json:"auto_init,omitempty"`
	GitignoreTemplate         string `json:"gitignore_template,omitempty"`
	GitignoreTemplateProvided bool   `json:"gitignore_template_provided,omitempty"`
	LicenseTemplate           string `json:"license_template,omitempty"`
	LicenseTemplateProvided   bool   `json:"license_template_provided,omitempty"`
	Path                      string `json:"path,omitempty"`
	Namespace                 string `json:"namespace,omitempty"`
	CloneURLMode              string `json:"clone_url_mode,omitempty"`
}

type repoCreateOutput struct {
	Repository      *api.Repository            `json:"repository"`
	CloneURLMode    string                     `json:"-"`
	PushDiagnostics *repoCreatePushDiagnostics `json:"-"`
}

// SurfaceDeclarations 返回 repo 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	declarations := make([]surface.Declaration, 0, 22)
	declarations = append(declarations,
		repoListDeclaration(),
		repoViewDeclaration(),
		repoCreateDeclaration(),
		repoDeleteDeclaration(),
		repoBootstrapDeclaration(),
		repoCloneDeclaration(),
	)
	declarations = append(declarations, repoBranchSurfaceDeclarations()...)
	declarations = append(declarations, repoCollaboratorSurfaceDeclarations()...)
	declarations = append(declarations, repoForkSurfaceDeclarations()...)
	declarations = append(declarations, repoModeSurfaceDeclarations()...)
	return declarations
}

func repoCreateCLIOptionList(cloneURLModeDescription string) []surface.CLIOption {
	return []surface.CLIOption{
		{Name: "name", Description: "Repository name", Kind: surface.CLIValueString, Required: true},
		{Name: "description", Description: "Repository description", Kind: surface.CLIValueString},
		{Name: "homepage", Description: "Repository homepage URL", Kind: surface.CLIValueString},
		{Name: "private", Description: "Create private repository", Kind: surface.CLIValueBool, Default: true},
		{Name: "public", Description: "Request public visibility (unsupported for personal repo creation)", Kind: surface.CLIValueBool},
		{Name: "has-issues", Description: "Enable repository issues", Kind: surface.CLIValueBool, Default: true},
		{Name: "has-wiki", Description: "Enable repository wiki", Kind: surface.CLIValueBool, Default: true},
		{Name: "can-comment", Description: "Allow repository comments", Kind: surface.CLIValueBool, Default: true},
		{Name: "auto-init", Description: "Initialize repository with README files", Kind: surface.CLIValueBool},
		{Name: "gitignore-template", Description: "Gitignore template name", Kind: surface.CLIValueString},
		{Name: "license-template", Description: "License template name", Kind: surface.CLIValueString},
		{Name: "path", Description: "Repository path", Kind: surface.CLIValueString},
		{Name: "namespace", Description: "Repository namespace", Kind: surface.CLIValueString},
		{Name: "clone-url-mode", Description: cloneURLModeDescription, Kind: surface.CLIValueString, Default: cloneURLModeHTTPS},
	}
}

func decodeRepoCreateInput(values surface.CLIValues) repoCreateInput {
	return repoCreateInput{
		Name:                      surfacecli.StringOption(values.Options, "name"),
		Description:               surfacecli.StringOption(values.Options, "description"),
		Homepage:                  surfacecli.StringOption(values.Options, "homepage"),
		Private:                   surfacecli.BoolOption(values.Options, "private"),
		PrivateProvided:           surfacecli.Provided(values, "private"),
		Public:                    surfacecli.BoolOption(values.Options, "public"),
		PublicProvided:            surfacecli.Provided(values, "public"),
		HasIssues:                 surfacecli.BoolOption(values.Options, "has-issues"),
		HasIssuesProvided:         surfacecli.Provided(values, "has-issues"),
		HasWiki:                   surfacecli.BoolOption(values.Options, "has-wiki"),
		HasWikiProvided:           surfacecli.Provided(values, "has-wiki"),
		CanComment:                surfacecli.BoolOption(values.Options, "can-comment"),
		CanCommentProvided:        surfacecli.Provided(values, "can-comment"),
		AutoInit:                  surfacecli.BoolOption(values.Options, "auto-init"),
		GitignoreTemplate:         surfacecli.StringOption(values.Options, "gitignore-template"),
		GitignoreTemplateProvided: surfacecli.Provided(values, "gitignore-template"),
		LicenseTemplate:           surfacecli.StringOption(values.Options, "license-template"),
		LicenseTemplateProvided:   surfacecli.Provided(values, "license-template"),
		Path:                      surfacecli.StringOption(values.Options, "path"),
		Namespace:                 surfacecli.StringOption(values.Options, "namespace"),
		CloneURLMode:              surfacecli.StringOption(values.Options, "clone-url-mode"),
	}
}

func repoListDeclaration() surface.Declaration {
	options := []surface.CLIOption{
		{Name: "owner", Description: "Owner username", Kind: surface.CLIValueString},
		{Name: "limit", Description: "Alias for --per-page (default 30)", Kind: surface.CLIValueInt},
	}
	options = append(options, surfacecli.PaginationOptions()...)
	options = append(options, surfacecli.OutputProjectionOptions()...)
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoListInput, surfacecli.ProjectedOutput[any]]{
		ID:      "repo.list",
		Summary: "List repositories",
		Path:    []string{"repo", "list"},
		Options: options,
		Decode: func(values surface.CLIValues) (repoListInput, error) {
			return repoListInput{
				Owner:         surfacecli.StringOption(values.Options, "owner"),
				Page:          surfacecli.IntOption(values.Options, "page"),
				PerPage:       surfacecli.IntOption(values.Options, "per-page"),
				Limit:         surfacecli.IntOption(values.Options, "limit"),
				OutputControl: surfacecli.DecodeOutputControl(values),
			}, nil
		},
		Validate: func(input repoListInput) error {
			if err := surfacecli.ValidateOutputControl(input.OutputControl); err != nil {
				return err
			}
			if err := surfacecli.ValidatePagination(input.Page, input.PerPage); err != nil {
				return err
			}
			_, err := surfacecli.ResolvePerPage(input.PerPage, input.Limit, 30)
			return err
		},
		Handler: func(input repoListInput, execCtx surface.ExecutionContext) (surfacecli.ProjectedOutput[any], error) {
			perPage, err := surfacecli.ResolvePerPage(input.PerPage, input.Limit, 30)
			if err != nil {
				return surfacecli.ProjectedOutput[any]{}, err
			}
			page := input.Page
			if page <= 0 {
				page = 1
			}
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return surfacecli.ProjectedOutput[any]{}, err
			}

			var repos []api.Repository
			var err2 error

			if input.Owner != "" {
				if err := cmdruntime.EnforceRepoScopeOwner(input.Owner); err != nil {
					return surfacecli.ProjectedOutput[any]{}, err
				}
				scope, scopeErr := cmdruntime.LoadRepoScope()
				if scopeErr != nil {
					return surfacecli.ProjectedOutput[any]{}, scopeErr
				}
				if scope.Mode == cmdruntime.RepoScopeModeOrg && input.Owner == scope.Namespace {
					repos, err2 = client.ListOrgRepos(input.Owner, api.ListOrgReposOptions{Page: page, PerPage: perPage})
				} else {
					repos, err2 = client.ListUserReposWithPagination(input.Owner, page, perPage)
				}
			} else if scopedOwner, scopeErr := cmdruntime.ResolveScopedRepoOwner(); scopeErr != nil {
				return surfacecli.ProjectedOutput[any]{}, scopeErr
			} else if scopedOwner != "" {
				scope, scopeErr := cmdruntime.LoadRepoScope()
				if scopeErr != nil {
					return surfacecli.ProjectedOutput[any]{}, scopeErr
				}
				if scope.Mode == cmdruntime.RepoScopeModeOrg {
					repos, err2 = client.ListOrgRepos(scopedOwner, api.ListOrgReposOptions{Page: page, PerPage: perPage})
				} else {
					repos, err2 = client.ListUserReposWithPagination(scopedOwner, page, perPage)
				}
			} else {
				repos, err2 = client.ListReposWithPagination(page, perPage)
			}

			if err2 != nil {
				return surfacecli.ProjectedOutput[any]{}, fmt.Errorf("failed to list repos: %w", err2)
			}

			var result any
			if input.Full {
				result = surfacecli.NewPageResult(repos, page, perPage)
			} else {
				result = surfacecli.NewPageResult(cmdruntime.SummarizeRepos(repos, input.Compact), page, perPage)
			}
			return surfacecli.WrapProjectedOutput(result, input.Fields)
		},
		RenderText: func(output surfacecli.ProjectedOutput[any], context surface.CLITextContext) error {
			return renderRepoListText(output.Value, context.Writer)
		},
	})
}

func renderRepoListText(output any, w io.Writer) error {
	writeRepo := func(fullName string, private bool, desc string) {
		vis := "public"
		if private {
			vis = "private"
		}
		_, _ = fmt.Fprintf(w, "%s [%s]\n", fullName, vis)
		if desc != "" {
			_, _ = fmt.Fprintf(w, "  %s\n", desc)
		}
	}
	switch typed := output.(type) {
	case surfacecli.PageResult[cmdruntime.RepoSummary]:
		for _, repo := range typed.Items {
			writeRepo(repo.FullName, repo.Private, repo.Description)
		}
	case surfacecli.PageResult[api.Repository]:
		for _, repo := range typed.Items {
			writeRepo(repo.FullName, repo.Private, repo.Description)
		}
	}
	return nil
}

func repoViewDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoViewInput, *api.Repository]{
		ID:      "repo.view",
		Summary: "View repository details",
		Path:    []string{"repo", "view"},
		Arguments: []surface.CLIArgument{
			{Name: "repo", Description: "Repository (owner/repo)", Required: false},
		},
		Decode: func(values surface.CLIValues) (repoViewInput, error) {
			return repoViewInput{
				Repo: surfacecli.Argument(values, "repo"),
			}, nil
		},
		Handler: func(input repoViewInput, execCtx surface.ExecutionContext) (*api.Repository, error) {
			ctx := execCtx.ContextOrBackground()
			client, err := cmdruntime.GetClient(ctx)
			if err != nil {
				return nil, err
			}

			var owner, repoName string
			if input.Repo != "" {
				owner, repoName, err = cmdruntime.ResolveRepo(input.Repo)
			} else {
				owner, repoName, err = cmdruntime.ResolveRepoFlag(ctx, "")
			}
			if err != nil {
				return nil, err
			}

			repo, err := client.GetRepo(owner, repoName)
			if err != nil {
				return nil, fmt.Errorf("failed to get repo: %w", err)
			}
			return repo, nil
		},
		RenderText: func(repo *api.Repository, context surface.CLITextContext) error {
			_, _ = fmt.Fprintf(context.Writer, "Name: %s\n", repo.FullName)
			_, _ = fmt.Fprintf(context.Writer, "Description: %s\n", repo.Description)
			_, _ = fmt.Fprintf(context.Writer, "URL: %s\n", repo.HTMLURL)
			_, _ = fmt.Fprintf(context.Writer, "Clone: %s\n", repo.CloneURL)
			_, _ = fmt.Fprintf(context.Writer, "Stars: %d | Forks: %d\n", repo.StarCount, repo.ForksCount)
			return nil
		},
	})
}

func repoCreateDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoCreateInput, repoCreateOutput]{
		ID:      "repo.create",
		Summary: "Create a new repository",
		Path:    []string{"repo", "create"},
		Effects: []surface.Effect{surface.EffectExecute},
		Options: repoCreateCLIOptionList("Preferred clone URL mode for follow-up diagnostics: https or ssh"),
		Decode: func(values surface.CLIValues) (repoCreateInput, error) {
			return decodeRepoCreateInput(values), nil
		},
		Validate: func(input repoCreateInput) error {
			return validateRepoCreateInput(input)
		},
		PlanSummary: func(input repoCreateInput) string {
			return fmt.Sprintf("Create repository %s", input.Name)
		},
		Execute: func(input repoCreateInput, execCtx surface.ExecutionContext) (repoCreateOutput, error) {
			ctx := execCtx.ContextOrBackground()
			repo, err := createRepoFromInput(ctx, input)
			if err != nil {
				return repoCreateOutput{}, err
			}
			diagnostics := collectRepoCreatePushDiagnostics(ctx, repo, input.CloneURLMode)
			return repoCreateOutput{
				Repository:      repo,
				CloneURLMode:    input.CloneURLMode,
				PushDiagnostics: &diagnostics,
			}, nil
		},
		RenderText: func(output repoCreateOutput, context surface.CLITextContext) error {
			_, _ = fmt.Fprintf(context.Writer, "Repository created: %s\n", output.Repository.HTMLURL)
			if output.PushDiagnostics != nil {
				renderRepoCreatePushDiagnostics(context.Writer, *output.PushDiagnostics)
			}
			return nil
		},
	})
}

func createRepoFromInput(ctx context.Context, input repoCreateInput) (*api.Repository, error) {
	client, err := cmdruntime.GetClient(ctx)
	if err != nil {
		return nil, err
	}

	opts, err := buildCreateRepoOptionsFromInput(input)
	if err != nil {
		return nil, err
	}

	repo, err := client.CreateRepo(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to create repo: %w", err)
	}

	return repo, nil
}

func validateRepoCreateVisibility(input repoCreateInput) error {
	if input.PublicProvided && input.Public {
		return fmt.Errorf("public repositories are not supported by the current user repo API; omit --public")
	}
	if input.PrivateProvided && !input.Private {
		return fmt.Errorf("personal repositories currently require --private=true")
	}
	return nil
}

func validateRepoCreateInput(input repoCreateInput) error {
	if err := validateCloneURLMode(input.CloneURLMode); err != nil {
		return err
	}
	return validateRepoCreateVisibility(input)
}

// buildCreateRepoOptionsFromInput 将 CLI 输入对齐到当前个人仓库创建接口契约。
func buildCreateRepoOptionsFromInput(input repoCreateInput) (api.CreateRepoOptions, error) {
	opts := api.CreateRepoOptions{
		Name:        input.Name,
		Description: input.Description,
		Homepage:    input.Homepage,
		Private:     true,
		AutoInit:    input.AutoInit,
		Path:        input.Path,
	}

	namespace, err := cmdruntime.ResolveRepoCreateNamespace(input.Namespace)
	if err != nil {
		return api.CreateRepoOptions{}, err
	}
	opts.Namespace = namespace

	if err := validateRepoCreateVisibility(input); err != nil {
		return api.CreateRepoOptions{}, err
	}
	if input.PrivateProvided {
		opts.Private = input.Private
	}
	if input.HasIssuesProvided {
		opts.HasIssues = api.BoolPtr(input.HasIssues)
	}
	if input.HasWikiProvided {
		opts.HasWiki = api.BoolPtr(input.HasWiki)
	}
	if input.CanCommentProvided {
		opts.CanComment = api.BoolPtr(input.CanComment)
	}
	if input.GitignoreTemplateProvided {
		opts.GitignoreTemplate = input.GitignoreTemplate
	}
	if input.LicenseTemplateProvided {
		opts.LicenseTemplate = input.LicenseTemplate
	}

	return opts, nil
}
