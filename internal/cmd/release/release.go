package release

import (
	"fmt"
	"io"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type releaseListInput struct {
	Repo    string `json:"repo,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
	surfacecli.OutputControl
}

type releaseTagInput struct {
	Repo string `json:"repo,omitempty"`
	Tag  string `json:"tag"`
}

type releaseCreateInput struct {
	Repo   string `json:"repo,omitempty"`
	Tag    string `json:"tag"`
	Name   string `json:"name,omitempty"`
	Body   string `json:"body,omitempty"`
	Target string `json:"target,omitempty"`
}

var releaseTagArg = surfacecli.RequiredArgument("tag", "Release tag name")

// SurfaceDeclarations 返回 release 域全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		releaseListDeclaration(),
		releaseViewDeclaration(),
		releaseCreateDeclaration(),
		releaseDeleteDeclaration(),
	}
}

func releaseListDeclaration() surface.Declaration {
	options := []surface.CLIOption{surfacecli.RepoOption("")}
	options = append(options, surfacecli.PaginationOptions()...)
	options = append(options, surfacecli.OutputProjectionOptions()...)
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[releaseListInput, surfacecli.ProjectedOutput[any]]{
		ID:      "release.list",
		Summary: "List releases for a repository",
		Path:    []string{"release", "list"},
		Options: options,
		Decode: func(values surface.CLIValues) (releaseListInput, error) {
			return releaseListInput{
				Repo:          surfacecli.StringOption(values.Options, "repo"),
				Page:          surfacecli.IntOption(values.Options, "page"),
				PerPage:       surfacecli.IntOption(values.Options, "per-page"),
				OutputControl: surfacecli.DecodeOutputControl(values),
			}, nil
		},
		Validate: func(input releaseListInput) error {
			if err := surfacecli.ValidateOutputControl(input.OutputControl); err != nil {
				return err
			}
			return surfacecli.ValidatePagination(input.Page, input.PerPage)
		},
		Handler: func(input releaseListInput, execCtx surface.ExecutionContext) (surfacecli.ProjectedOutput[any], error) {
			page := input.Page
			if page <= 0 {
				page = 1
			}
			perPage := input.PerPage
			if perPage <= 0 {
				perPage = 20
			}
			owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return surfacecli.ProjectedOutput[any]{}, err
			}
			releases, err := client.ListReleasesWithPagination(owner, repoName, page, perPage)
			if err != nil {
				return surfacecli.ProjectedOutput[any]{}, err
			}
			var result any
			if input.Full {
				result = surfacecli.NewPageResult(releases, page, perPage)
			} else {
				result = surfacecli.NewPageResult(cmdruntime.SummarizeReleases(releases, input.Compact), page, perPage)
			}
			return surfacecli.WrapProjectedOutput(result, input.Fields)
		},
		RenderText: func(output surfacecli.ProjectedOutput[any], context surface.CLITextContext) error {
			return renderReleaseListText(output.Value, context.Writer)
		},
	})
}

func renderReleaseListText(output any, w io.Writer) error {
	switch typed := output.(type) {
	case surfacecli.PageResult[cmdruntime.ReleaseSummary]:
		for _, r := range typed.Items {
			if _, err := fmt.Fprintf(w, "%s - %s (%s)\n", r.TagName, r.Name, r.CreatedAt); err != nil {
				return err
			}
		}
	case surfacecli.PageResult[api.Release]:
		for _, r := range typed.Items {
			if _, err := fmt.Fprintf(w, "%s - %s (%s)\n", r.TagName, r.Name, r.CreatedAt); err != nil {
				return err
			}
		}
	}
	return nil
}

func releaseViewDeclaration() surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[releaseTagInput, *api.Release]{
		ID:        "release.view",
		Summary:   "View a release by tag",
		Path:      []string{"release", "view"},
		Arguments: []surface.CLIArgument{releaseTagArg},
		Options:   []surface.CLIOption{surfacecli.RepoOption("")},
		Decode: func(values surface.CLIValues) (releaseTagInput, error) {
			return releaseTagInput{
				Repo: surfacecli.StringOption(values.Options, "repo"),
				Tag:  surfacecli.Argument(values, "tag"),
			}, nil
		},
		Handler: func(input releaseTagInput, execCtx surface.ExecutionContext) (*api.Release, error) {
			owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return nil, err
			}
			return client.GetRelease(owner, repoName, input.Tag)
		},
		RenderText: func(release *api.Release, context surface.CLITextContext) error {
			if release == nil {
				return nil
			}
			_, err := fmt.Fprintf(
				context.Writer,
				"Tag: %s\nName: %s\nTarget: %s\nPrerelease: %t\nBody:\n%s\n",
				release.TagName,
				release.Name,
				release.TargetCommitish,
				release.Prerelease,
				release.Body,
			)
			return err
		},
	})
}

func releaseCreateDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[releaseCreateInput, *api.Release]{
		ID:        "release.create",
		Summary:   "Create a release",
		Path:      []string{"release", "create"},
		Arguments: []surface.CLIArgument{releaseTagArg},
		Options: []surface.CLIOption{
			surfacecli.RepoOption(""),
			{Name: "name", Description: "Release name", Kind: surface.CLIValueString},
			{Name: "body", Description: "Release body", Kind: surface.CLIValueString},
			{Name: "target", Description: "Target branch or commit", Kind: surface.CLIValueString, Default: "main"},
		},
		Decode: func(values surface.CLIValues) (releaseCreateInput, error) {
			return releaseCreateInput{
				Repo:   surfacecli.StringOption(values.Options, "repo"),
				Tag:    surfacecli.Argument(values, "tag"),
				Name:   surfacecli.StringOption(values.Options, "name"),
				Body:   surfacecli.StringOption(values.Options, "body"),
				Target: surfacecli.StringOption(values.Options, "target"),
			}, nil
		},
		PlanSummary: func(input releaseCreateInput) string {
			return fmt.Sprintf("Create release %s", input.Tag)
		},
		Execute: func(input releaseCreateInput, execCtx surface.ExecutionContext) (*api.Release, error) {
			owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return nil, err
			}
			name := input.Name
			if name == "" {
				name = input.Tag
			}
			target := input.Target
			if target == "" {
				target = "main"
			}
			return client.CreateRelease(owner, repoName, api.CreateReleaseOptions{
				TagName:         input.Tag,
				Name:            name,
				Body:            input.Body,
				TargetCommitish: target,
			})
		},
		RenderText: func(release *api.Release, context surface.CLITextContext) error {
			if release == nil {
				return nil
			}
			_, err := fmt.Fprintf(context.Writer, "Created release: %s\n", release.TagName)
			return err
		},
	})
}

func releaseDeleteDeclaration() surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[releaseTagInput, surfacecli.ActionResult]{
		ID:        "release.delete",
		Summary:   "Delete a release",
		Path:      []string{"release", "delete"},
		Arguments: []surface.CLIArgument{releaseTagArg},
		Options:   []surface.CLIOption{surfacecli.RepoOption("")},
		Decode: func(values surface.CLIValues) (releaseTagInput, error) {
			return releaseTagInput{
				Repo: surfacecli.StringOption(values.Options, "repo"),
				Tag:  surfacecli.Argument(values, "tag"),
			}, nil
		},
		PlanSummary: func(input releaseTagInput) string {
			return fmt.Sprintf("Delete release %s", input.Tag)
		},
		Execute: func(input releaseTagInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := client.DeleteRelease(owner, repoName, input.Tag); err != nil {
				return surfacecli.ActionResult{}, err
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Deleted release: %s\n", input.Tag),
				Data:    map[string]any{"tag": input.Tag, "deleted": true},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}
