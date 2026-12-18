package repostats

import (
	"encoding/json"
	"fmt"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/api/response"
)

type trafficInput struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	StartDay string `json:"start_day,omitempty"`
	EndDay   string `json:"end_day,omitempty"`
}

type ownerRepoInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

type contributorsInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Fields string `json:"fields,omitempty"`
}

type trafficResult struct {
	Owner   string                `json:"owner"`
	Repo    string                `json:"repo"`
	Traffic *response.TrafficData `json:"traffic"`
}

type languagesResult struct {
	Owner     string              `json:"owner"`
	Repo      string              `json:"repo"`
	Languages *response.Languages `json:"languages"`
}

type contributorsResult struct {
	Owner        string                 `json:"owner"`
	Repo         string                 `json:"repo"`
	Contributors []response.Contributor `json:"contributors"`
	projected    any
}

func (r contributorsResult) MarshalJSON() ([]byte, error) {
	if r.projected != nil {
		return json.Marshal(r.projected)
	}
	contributors := r.Contributors
	if contributors == nil {
		contributors = []response.Contributor{}
	}
	return json.Marshal(struct {
		Owner        string                 `json:"owner"`
		Repo         string                 `json:"repo"`
		Contributors []response.Contributor `json:"contributors"`
	}{
		Owner:        r.Owner,
		Repo:         r.Repo,
		Contributors: contributors,
	})
}

func decodeOwnerRepoInput(values surface.CLIValues) (ownerRepoInput, error) {
	return ownerRepoInput{
		Owner: surfacecli.StringOption(values.Options, "owner"),
		Repo:  surfacecli.StringOption(values.Options, "repo"),
	}, nil
}

// SurfaceDeclarations 返回 repostats 领域的全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[trafficInput, trafficResult]{
			ID:      "repostats.traffic",
			Summary: "Get repository traffic data",
			Path:    []string{"repostats", "traffic"},
			Options: append(surfacecli.OwnerRepoOptions(),
				surface.CLIOption{Name: "start-day", Description: "Start day (yyyy-MM-dd)", Kind: surface.CLIValueString},
				surface.CLIOption{Name: "end-day", Description: "End day (yyyy-MM-dd)", Kind: surface.CLIValueString},
			),
			Decode: func(values surface.CLIValues) (trafficInput, error) {
				return trafficInput{
					Owner:    surfacecli.StringOption(values.Options, "owner"),
					Repo:     surfacecli.StringOption(values.Options, "repo"),
					StartDay: surfacecli.StringOption(values.Options, "start-day"),
					EndDay:   surfacecli.StringOption(values.Options, "end-day"),
				}, nil
			},
			Handler: func(input trafficInput, execCtx surface.ExecutionContext) (trafficResult, error) {
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return trafficResult{}, err
				}
				traffic, err := client.GetTrafficData(owner, repo, api.GetTrafficDataOptions{
					StartDay: input.StartDay,
					EndDay:   input.EndDay,
				})
				if err != nil {
					return trafficResult{}, fmt.Errorf("failed to get traffic data: %w", err)
				}
				return trafficResult{
					Owner:   owner,
					Repo:    repo,
					Traffic: traffic,
				}, nil
			},
			RenderText: func(res trafficResult, context surface.CLITextContext) error {
				_, _ = fmt.Fprintf(context.Writer, "Traffic Data for %s/%s\n", res.Owner, res.Repo)
				_, _ = fmt.Fprintf(context.Writer, "Total - Views: %d, Pulls: %d, Pushes: %d, Downloads: %d\n",
					res.Traffic.Summary.IP, res.Traffic.Summary.Pull, res.Traffic.Summary.Push, res.Traffic.Summary.DownloadZip)
				if len(res.Traffic.Counts) > 0 {
					_, _ = fmt.Fprintln(context.Writer, "\nDaily breakdown:")
					for _, d := range res.Traffic.Counts {
						_, _ = fmt.Fprintf(context.Writer, "  Bucket %s: Views: %d, Pulls: %d, Pushes: %d, Downloads: %d\n",
							d.Bucket, d.IP, d.Pull, d.Push, d.DownloadZip)
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[ownerRepoInput, languagesResult]{
			ID:      "repostats.languages",
			Summary: "Get repository languages",
			Path:    []string{"repostats", "languages"},
			Options: surfacecli.OwnerRepoOptions(),
			Decode:  decodeOwnerRepoInput,
			Handler: func(input ownerRepoInput, execCtx surface.ExecutionContext) (languagesResult, error) {
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return languagesResult{}, err
				}
				languages, err := client.GetRepoLanguages(owner, repo)
				if err != nil {
					return languagesResult{}, fmt.Errorf("failed to get languages: %w", err)
				}
				return languagesResult{
					Owner:     owner,
					Repo:      repo,
					Languages: languages,
				}, nil
			},
			RenderText: func(res languagesResult, context surface.CLITextContext) error {
				_, _ = fmt.Fprintf(context.Writer, "Languages for %s/%s\n", res.Owner, res.Repo)
				if res.Languages != nil && res.Languages.Languages != nil {
					for lang, bytes := range res.Languages.Languages {
						_, _ = fmt.Fprintf(context.Writer, "  %s: %d bytes\n", lang, bytes)
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[contributorsInput, contributorsResult]{
			ID:      "repostats.contributors",
			Summary: "Get repository contributors",
			Path:    []string{"repostats", "contributors"},
			Options: append(surfacecli.OwnerRepoOptions(), surfacecli.FieldsOption()),
			Decode: func(values surface.CLIValues) (contributorsInput, error) {
				return contributorsInput{
					Owner:  surfacecli.StringOption(values.Options, "owner"),
					Repo:   surfacecli.StringOption(values.Options, "repo"),
					Fields: strings.TrimSpace(surfacecli.StringOption(values.Options, "fields")),
				}, nil
			},
			Validate: func(input contributorsInput) error {
				if input.Fields == "" {
					return nil
				}
				_, err := surfacecli.ParseFields(input.Fields)
				return err
			},
			Handler: func(input contributorsInput, execCtx surface.ExecutionContext) (contributorsResult, error) {
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return contributorsResult{}, err
				}
				contributors, err := client.GetRepoContributors(owner, repo)
				if err != nil {
					return contributorsResult{}, fmt.Errorf("failed to get contributors: %w", err)
				}
				res := contributorsResult{
					Owner:        owner,
					Repo:         repo,
					Contributors: contributors,
				}
				if input.Fields != "" {
					items := contributors
					if items == nil {
						items = []response.Contributor{}
					}
					projected, err := surfacecli.ProjectFields(items, input.Fields)
					if err != nil {
						return contributorsResult{}, err
					}
					res.projected = struct {
						Owner        string `json:"owner"`
						Repo         string `json:"repo"`
						Contributors any    `json:"contributors"`
					}{
						Owner:        owner,
						Repo:         repo,
						Contributors: projected,
					}
				}
				return res, nil
			},
			RenderText: func(res contributorsResult, context surface.CLITextContext) error {
				if len(res.Contributors) == 0 {
					_, err := fmt.Fprintln(context.Writer, "No contributors found")
					return err
				}
				_, _ = fmt.Fprintf(context.Writer, "Contributors for %s/%s\n", res.Owner, res.Repo)
				for _, c := range res.Contributors {
					_, _ = fmt.Fprintf(context.Writer, "  %s (%s): %d contributions\n", c.Name, c.Email, c.Contributions)
				}
				return nil
			},
		}),
	}
}
