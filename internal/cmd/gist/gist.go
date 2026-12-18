package gist

import (
	"encoding/json"
	"fmt"
	"io"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/api/response"
)

type listInput struct {
	Since string `json:"since,omitempty"`
}

type idInput struct {
	ID string `json:"id"`
}

type createInput struct {
	Description string `json:"description"`
	Public      bool   `json:"public,omitempty"`
	Files       string `json:"files"`
}

type updateInput struct {
	ID          string  `json:"id"`
	Description *string `json:"description,omitempty"`
	Files       *string `json:"files,omitempty"`
}

var gistIDArgList = surfacecli.RequiredArguments("id", "Gist ID")

func decodeGistID(values surface.CLIValues) (idInput, error) {
	return idInput{ID: surfacecli.Argument(values, "id")}, nil
}

func defineListCommand(
	id, summary, subcommand, errLabel, emptyMessage string,
	fetch func(*api.Client, *api.ListGistsOptions) ([]response.Gist, error),
) surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[listInput, []response.Gist]{
		ID:      id,
		Summary: summary,
		Path:    []string{"gist", subcommand},
		Options: []surface.CLIOption{
			{Name: "since", Description: "Start time for updates (ISO 8601)", Kind: surface.CLIValueString},
		},
		Decode: func(values surface.CLIValues) (listInput, error) {
			return listInput{Since: surfacecli.StringOption(values.Options, "since")}, nil
		},
		Handler: func(input listInput, execCtx surface.ExecutionContext) ([]response.Gist, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return nil, err
			}
			opts := &api.ListGistsOptions{}
			if input.Since != "" {
				opts.Since = input.Since
			}
			gists, err := fetch(client, opts)
			if err != nil {
				return nil, fmt.Errorf("failed to %s: %w", errLabel, err)
			}
			return gists, nil
		},
		RenderText: func(gists []response.Gist, context surface.CLITextContext) error {
			return renderGistList(context.Writer, gists, emptyMessage)
		},
	})
}

func defineIDReadCommand[Output any](
	id, summary, subcommand, errLabel string,
	fetch func(*api.Client, string) (Output, error),
	render surface.CLITextRenderer[Output],
) surface.Declaration {
	return surfacecli.DefineReadCommand(surfacecli.ReadSpec[idInput, Output]{
		ID:        id,
		Summary:   summary,
		Path:      []string{"gist", subcommand},
		Arguments: gistIDArgList,
		Decode:    decodeGistID,
		Handler: func(input idInput, execCtx surface.ExecutionContext) (Output, error) {
			var zero Output
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return zero, err
			}
			result, err := fetch(client, input.ID)
			if err != nil {
				return zero, fmt.Errorf("failed to %s: %w", errLabel, err)
			}
			return result, nil
		},
		RenderText: render,
	})
}

func defineIDActionCommand(
	id, summary, subcommand, planVerb, errVerb, pastTense string,
	action func(*api.Client, string) error,
) surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[idInput, surfacecli.ActionResult]{
		ID:        id,
		Summary:   summary,
		Path:      []string{"gist", subcommand},
		Effects:   []surface.Effect{surface.EffectExecute},
		Arguments: gistIDArgList,
		Decode:    decodeGistID,
		PlanSummary: func(input idInput) string {
			return fmt.Sprintf("%s gist %s", planVerb, input.ID)
		},
		Execute: func(input idInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := action(client, input.ID); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to %s gist: %w", errVerb, err)
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("Gist %s %s\n", input.ID, pastTense),
				Data:    map[string]string{"id": input.ID},
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

// SurfaceDeclarations 返回 gist 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	declarations := []surface.Declaration{
		defineListCommand(
			"gist.list",
			"List your gists",
			"list",
			"list gists",
			"No gists found",
			func(client *api.Client, opts *api.ListGistsOptions) ([]response.Gist, error) {
				return client.ListGists(opts)
			},
		),
		defineListCommand(
			"gist.starred",
			"List your starred gists",
			"starred",
			"list starred gists",
			"No starred gists found",
			func(client *api.Client, opts *api.ListGistsOptions) ([]response.Gist, error) {
				return client.ListStarredGists(opts)
			},
		),
		defineIDReadCommand(
			"gist.view",
			"View a gist",
			"view",
			"get gist",
			func(client *api.Client, id string) (*response.Gist, error) {
				return client.GetGist(id)
			},
			func(g *response.Gist, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "ID: %s\nDescription: %s\nPublic: %t\nCreated: %s\nUpdated: %s\nURL: %s\n",
					g.ID, g.Description, g.Public, g.CreatedAt, g.UpdatedAt, g.URL)
				return err
			},
		),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[createInput, *response.Gist]{
			ID:      "gist.create",
			Summary: "Create a gist",
			Path:    []string{"gist", "create"},
			Effects: []surface.Effect{surface.EffectExecute},
			Options: []surface.CLIOption{
				{Name: "description", Shorthand: "d", Description: "Gist description (required)", Kind: surface.CLIValueString, Required: true},
				{Name: "public", Shorthand: "p", Description: "Make gist public", Kind: surface.CLIValueBool},
				{Name: "files", Shorthand: "f", Description: "Files content (JSON format, required)", Kind: surface.CLIValueString, Required: true},
			},
			Decode: func(values surface.CLIValues) (createInput, error) {
				return createInput{
					Description: surfacecli.StringOption(values.Options, "description"),
					Public:      surfacecli.BoolOption(values.Options, "public"),
					Files:       surfacecli.StringOption(values.Options, "files"),
				}, nil
			},
			PlanSummary: func(input createInput) string {
				return fmt.Sprintf("Create gist %q", input.Description)
			},
			Execute: func(input createInput, execCtx surface.ExecutionContext) (*response.Gist, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				files, err := parseGistFiles(input.Files)
				if err != nil {
					return nil, err
				}
				g, err := client.CreateGist(api.CreateGistOptions{
					Files:       files,
					Description: input.Description,
					Public:      input.Public,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to create gist: %w", err)
				}
				return g, nil
			},
			RenderText: func(g *response.Gist, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Gist created: %s\n", g.ID)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[updateInput, *response.Gist]{
			ID:        "gist.update",
			Summary:   "Update a gist",
			Path:      []string{"gist", "update"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: gistIDArgList,
			Options: []surface.CLIOption{
				{Name: "description", Shorthand: "d", Description: "New description", Kind: surface.CLIValueString},
				{Name: "files", Shorthand: "f", Description: "New files content (JSON format)", Kind: surface.CLIValueString},
			},
			Decode: func(values surface.CLIValues) (updateInput, error) {
				input := updateInput{ID: surfacecli.Argument(values, "id")}
				if surfacecli.Provided(values, "description") {
					input.Description = api.StringPtr(surfacecli.StringOption(values.Options, "description"))
				}
				if surfacecli.Provided(values, "files") {
					input.Files = api.StringPtr(surfacecli.StringOption(values.Options, "files"))
				}
				return input, nil
			},
			PlanSummary: func(input updateInput) string {
				return fmt.Sprintf("Update gist %s", input.ID)
			},
			Execute: func(input updateInput, execCtx surface.ExecutionContext) (*response.Gist, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				opts := api.UpdateGistOptions{}
				if input.Description != nil {
					opts.Description = *input.Description
				}
				if input.Files != nil {
					files, err := parseGistFiles(*input.Files)
					if err != nil {
						return nil, err
					}
					opts.Files = files
				}
				g, err := client.UpdateGist(input.ID, opts)
				if err != nil {
					return nil, fmt.Errorf("failed to update gist: %w", err)
				}
				return g, nil
			},
			RenderText: func(g *response.Gist, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Gist updated: %s\n", g.ID)
				return err
			},
		}),
		defineIDActionCommand(
			"gist.delete",
			"Delete a gist",
			"delete",
			"Delete",
			"delete",
			"deleted",
			func(client *api.Client, id string) error {
				return client.DeleteGist(id)
			},
		),
		defineIDActionCommand(
			"gist.star",
			"Star a gist",
			"star",
			"Star",
			"star",
			"starred",
			func(client *api.Client, id string) error {
				return client.StarGist(id)
			},
		),
		defineIDActionCommand(
			"gist.unstar",
			"Unstar a gist",
			"unstar",
			"Unstar",
			"unstar",
			"unstarred",
			func(client *api.Client, id string) error {
				return client.UnstarGist(id)
			},
		),
	}
	declarations = append(declarations, extraDeclarations()...)
	return declarations
}

func renderGistList(w io.Writer, gists []response.Gist, emptyMessage string) error {
	if len(gists) == 0 {
		_, err := fmt.Fprintln(w, emptyMessage)
		return err
	}
	for _, g := range gists {
		if _, err := fmt.Fprintf(w, "%s [%s]\n", g.ID, g.Description); err != nil {
			return err
		}
	}
	return nil
}

// parseGistFiles 将 CLI 传入的 JSON 文本解析为 API 需要的 files 对象。
func parseGistFiles(raw string) (map[string]map[string]string, error) {
	var files map[string]map[string]string
	if err := json.Unmarshal([]byte(raw), &files); err != nil {
		return nil, fmt.Errorf("invalid --files JSON: %w", err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("invalid --files JSON: at least one file is required")
	}
	return files, nil
}
