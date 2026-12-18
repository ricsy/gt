package repo

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type repoCollaboratorListInput struct {
	Repo string `json:"repo,omitempty"`
}

type repoCollaboratorUserInput struct {
	Repo string `json:"repo,omitempty"`
	User string `json:"user"`
}

type repoCollaboratorAddInput struct {
	Repo       string `json:"repo,omitempty"`
	User       string `json:"user"`
	Permission string `json:"permission,omitempty"`
}

type repoCollaboratorViewOutput struct {
	User         string            `json:"user"`
	Collaborator *api.Collaborator `json:"collaborator,omitempty"`
}

func repoCollaboratorSurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoCollaboratorListInput, []api.Collaborator]{
			ID:      "repo.collaborator.list",
			Summary: "List repository collaborators",
			Path:    []string{"repo", "collaborator", "list"},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (repoCollaboratorListInput, error) {
				return repoCollaboratorListInput{
					Repo: surfacecli.StringOption(values.Options, "repo"),
				}, nil
			},
			Handler: func(input repoCollaboratorListInput, execCtx surface.ExecutionContext) ([]api.Collaborator, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				collabs, err := client.ListCollaborators(owner, repoName)
				if err != nil {
					return nil, fmt.Errorf("failed to list collaborators: %w", err)
				}
				return collabs, nil
			},
			RenderText: func(collabs []api.Collaborator, context surface.CLITextContext) error {
				for _, collaborator := range collabs {
					_, _ = fmt.Fprintf(context.Writer, "%s (%s)\n", collaborator.Login, collaborator.Name)
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoCollaboratorUserInput, repoCollaboratorViewOutput]{
			ID:      "repo.collaborator.view",
			Summary: "Check if user is a collaborator",
			Path:    []string{"repo", "collaborator", "view"},
			Arguments: []surface.CLIArgument{
				{Name: "user", Description: "Username", Required: true},
			},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (repoCollaboratorUserInput, error) {
				return repoCollaboratorUserInput{
					Repo: surfacecli.StringOption(values.Options, "repo"),
					User: surfacecli.Argument(values, "user"),
				}, nil
			},
			Handler: func(input repoCollaboratorUserInput, execCtx surface.ExecutionContext) (repoCollaboratorViewOutput, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return repoCollaboratorViewOutput{}, err
				}
				collab, err := client.GetCollaborator(owner, repoName, input.User)
				if err != nil {
					return repoCollaboratorViewOutput{}, fmt.Errorf("failed to get collaborator: %w", err)
				}
				return repoCollaboratorViewOutput{
					User:         input.User,
					Collaborator: collab,
				}, nil
			},
			RenderText: func(output repoCollaboratorViewOutput, context surface.CLITextContext) error {
				if output.Collaborator == nil || (output.Collaborator.Login == "" && output.Collaborator.Name == "") {
					_, err := fmt.Fprintf(context.Writer, "%s is a collaborator\n", output.User)
					return err
				}
				_, err := fmt.Fprintf(context.Writer, "%s (%s)\n", output.Collaborator.Login, output.Collaborator.Name)
				return err
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoCollaboratorUserInput, *api.CollaboratorPermission]{
			ID:      "repo.collaborator.perm",
			Summary: "Get collaborator permission",
			Path:    []string{"repo", "collaborator", "perm"},
			Arguments: []surface.CLIArgument{
				{Name: "user", Description: "Username", Required: true},
			},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (repoCollaboratorUserInput, error) {
				return repoCollaboratorUserInput{
					Repo: surfacecli.StringOption(values.Options, "repo"),
					User: surfacecli.Argument(values, "user"),
				}, nil
			},
			Handler: func(input repoCollaboratorUserInput, execCtx surface.ExecutionContext) (*api.CollaboratorPermission, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				perm, err := client.GetCollaboratorPermission(owner, repoName, input.User)
				if err != nil {
					return nil, fmt.Errorf("failed to get collaborator permission: %w", err)
				}
				return perm, nil
			},
			RenderText: func(perm *api.CollaboratorPermission, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Permission: %s\n", perm.Permission)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoCollaboratorAddInput, surfacecli.ActionResult]{
			ID:      "repo.collaborator.add",
			Summary: "Add a collaborator to repository",
			Path:    []string{"repo", "collaborator", "add"},
			Effects: []surface.Effect{surface.EffectExecute},
			Arguments: []surface.CLIArgument{
				{Name: "user", Description: "Username", Required: true},
			},
			Options: []surface.CLIOption{
				surfacecli.RepoOption(""),
				{Name: "permission", Description: "Collaborator permission (push, pull, admin)", Kind: surface.CLIValueString, Default: "push"},
			},
			Decode: func(values surface.CLIValues) (repoCollaboratorAddInput, error) {
				return repoCollaboratorAddInput{
					Repo:       surfacecli.StringOption(values.Options, "repo"),
					User:       surfacecli.Argument(values, "user"),
					Permission: surfacecli.StringOption(values.Options, "permission"),
				}, nil
			},
			PlanSummary: func(input repoCollaboratorAddInput) string {
				return fmt.Sprintf("Add collaborator %s with permission %s", input.User, input.Permission)
			},
			Execute: func(input repoCollaboratorAddInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				if err := client.AddCollaborator(owner, repoName, input.User, input.Permission); err != nil {
					return surfacecli.ActionResult{}, fmt.Errorf("failed to add collaborator: %w", err)
				}
				return surfacecli.ActionResult{
					Message: fmt.Sprintf("Added collaborator: %s\n", input.User),
					Data:    map[string]string{"user": input.User, "permission": input.Permission},
				}, nil
			},
			RenderText: surfacecli.RenderMessageText,
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoCollaboratorUserInput, surfacecli.ActionResult]{
			ID:      "repo.collaborator.remove",
			Summary: "Remove a collaborator from repository",
			Path:    []string{"repo", "collaborator", "remove"},
			Effects: []surface.Effect{surface.EffectExecute},
			Arguments: []surface.CLIArgument{
				{Name: "user", Description: "Username", Required: true},
			},
			Options: []surface.CLIOption{surfacecli.RepoOption("")},
			Decode: func(values surface.CLIValues) (repoCollaboratorUserInput, error) {
				return repoCollaboratorUserInput{
					Repo: surfacecli.StringOption(values.Options, "repo"),
					User: surfacecli.Argument(values, "user"),
				}, nil
			},
			PlanSummary: func(input repoCollaboratorUserInput) string {
				return fmt.Sprintf("Remove collaborator %s", input.User)
			},
			Execute: func(input repoCollaboratorUserInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				if err := client.RemoveCollaborator(owner, repoName, input.User); err != nil {
					return surfacecli.ActionResult{}, fmt.Errorf("failed to remove collaborator: %w", err)
				}
				return surfacecli.ActionResult{
					Message: fmt.Sprintf("Removed collaborator: %s\n", input.User),
					Data:    map[string]string{"user": input.User},
				}, nil
			},
			RenderText: surfacecli.RenderMessageText,
		}),
	}
}
