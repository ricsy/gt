package gitdata

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type blobInput struct {
	Repo string `json:"repo,omitempty"`
	SHA  string `json:"sha"`
}

type treeInput struct {
	Repo      string `json:"repo,omitempty"`
	SHA       string `json:"sha"`
	Recursive bool   `json:"recursive,omitempty"`
}

type metricsInput struct {
	Repo string `json:"repo,omitempty"`
}

// SurfaceDeclarations 返回 gitdata 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[blobInput, *api.Blob]{
			ID:      "gitdata.blob",
			Summary: "Get a Git blob",
			Path:    []string{"gitdata", "blob"},
			Arguments: []surface.CLIArgument{
				{Name: "sha", Description: "Blob SHA", Required: true},
			},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (blobInput, error) {
				return blobInput{
					Repo: surfacecli.StringOption(values.Options, "repo"),
					SHA:  surfacecli.Argument(values, "sha"),
				}, nil
			},
			Handler: func(input blobInput, execCtx surface.ExecutionContext) (*api.Blob, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				return client.GetBlob(owner, repoName, input.SHA)
			},
			RenderText: func(blob *api.Blob, context surface.CLITextContext) error {
				if _, err := fmt.Fprintf(context.Writer, "SHA: %s\nSize: %d\nEncoding: %s\n", blob.SHA, blob.Size, blob.Encoding); err != nil {
					return err
				}
				if blob.Content != "" {
					if _, err := fmt.Fprintln(context.Writer, blob.Content); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[treeInput, *api.Tree]{
			ID:      "gitdata.tree",
			Summary: "Get a Git tree",
			Path:    []string{"gitdata", "tree"},
			Arguments: []surface.CLIArgument{
				{Name: "sha", Description: "Tree SHA", Required: true},
			},
			Options: []surface.CLIOption{
				surfacecli.RepoOption(""),
				{Name: "recursive", Description: "Fetch tree recursively", Kind: surface.CLIValueBool},
			},
			Decode: func(values surface.CLIValues) (treeInput, error) {
				return treeInput{
					Repo:      surfacecli.StringOption(values.Options, "repo"),
					SHA:       surfacecli.Argument(values, "sha"),
					Recursive: surfacecli.BoolOption(values.Options, "recursive"),
				}, nil
			},
			Handler: func(input treeInput, execCtx surface.ExecutionContext) (*api.Tree, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				recursive := 0
				if input.Recursive {
					recursive = 1
				}
				return client.GetTree(owner, repoName, input.SHA, api.GetTreeOptions{Recursive: recursive})
			},
			RenderText: func(tree *api.Tree, context surface.CLITextContext) error {
				for _, entry := range tree.Tree {
					if _, err := fmt.Fprintf(context.Writer, "%s\t%s\t%s\n", entry.Type, entry.SHA, entry.Path); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[metricsInput, *api.GiteeMetrics]{
			ID:      "gitdata.metrics",
			Summary: "Get Gitee metrics",
			Path:    []string{"gitdata", "metrics"},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (metricsInput, error) {
				return metricsInput{
					Repo: surfacecli.StringOption(values.Options, "repo"),
				}, nil
			},
			Handler: func(input metricsInput, execCtx surface.ExecutionContext) (*api.GiteeMetrics, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				return client.GetGiteeMetrics(owner, repoName)
			},
			RenderText: func(metrics *api.GiteeMetrics, context surface.CLITextContext) error {
				if _, err := fmt.Fprintf(context.Writer, "Score: %d\nCreated: %s\n", metrics.TotalScore, metrics.CreatedAt); err != nil {
					return err
				}
				if metrics.Data != "" {
					if _, err := fmt.Fprintln(context.Writer, metrics.Data); err != nil {
						return err
					}
				}
				return nil
			},
		}),
	}
}
