package gist

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/api/response"
)

type commentListInput struct {
	GistID string `json:"gist_id"`
}

type commentTargetInput struct {
	GistID    string `json:"gist_id"`
	CommentID string `json:"comment_id"`
}

type commentCreateInput struct {
	GistID string `json:"gist_id"`
	Body   string `json:"body"`
}

type commentUpdateInput struct {
	GistID    string `json:"gist_id"`
	CommentID string `json:"comment_id"`
	Body      string `json:"body"`
}

func commentArgs(withCommentID bool) []surface.CLIArgument {
	args := []surface.CLIArgument{
		{Name: "gist_id", Description: "Gist ID", Required: true},
	}
	if withCommentID {
		args = append(args, surface.CLIArgument{Name: "comment_id", Description: "Comment ID", Required: true})
	}
	return args
}

func decodeCommentTarget(values surface.CLIValues) (commentTargetInput, error) {
	return commentTargetInput{
		GistID:    surfacecli.Argument(values, "gist_id"),
		CommentID: surfacecli.Argument(values, "comment_id"),
	}, nil
}

func extraDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[idInput, *response.Gist]{
			ID:        "gist.fork",
			Summary:   "Fork a gist",
			Path:      []string{"gist", "fork"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: gistIDArgList,
			Decode:    decodeGistID,
			PlanSummary: func(input idInput) string {
				return fmt.Sprintf("Fork gist %s", input.ID)
			},
			Execute: func(input idInput, execCtx surface.ExecutionContext) (*response.Gist, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				g, err := client.ForkGist(input.ID)
				if err != nil {
					return nil, fmt.Errorf("failed to fork gist: %w", err)
				}
				return g, nil
			},
			RenderText: func(g *response.Gist, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Gist forked: %s\n", g.ID)
				return err
			},
		}),
		defineIDReadCommand(
			"gist.forks",
			"List forks of a gist",
			"forks",
			"list gist forks",
			func(client *api.Client, id string) ([]response.Gist, error) {
				return client.ListGistForks(id)
			},
			func(gists []response.Gist, context surface.CLITextContext) error {
				return renderGistList(context.Writer, gists, "No forks found")
			},
		),
		defineIDReadCommand(
			"gist.commits",
			"List commits of a gist",
			"commits",
			"list gist commits",
			func(client *api.Client, id string) (*response.Gist, error) {
				return client.ListGistCommits(id)
			},
			func(g *response.Gist, context surface.CLITextContext) error {
				if g == nil || g.History == nil {
					_, err := fmt.Fprintln(context.Writer, "No commits found")
					return err
				}
				_, err := fmt.Fprintf(context.Writer, "%v\n", g.History)
				return err
			},
		),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[commentListInput, []response.GistComment]{
			ID:        "gist.comment.list",
			Summary:   "List comments on a gist",
			Path:      []string{"gist", "comment", "list"},
			Arguments: commentArgs(false),
			Decode: func(values surface.CLIValues) (commentListInput, error) {
				return commentListInput{GistID: surfacecli.Argument(values, "gist_id")}, nil
			},
			Handler: func(input commentListInput, execCtx surface.ExecutionContext) ([]response.GistComment, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				comments, err := client.ListGistComments(input.GistID)
				if err != nil {
					return nil, fmt.Errorf("failed to list gist comments: %w", err)
				}
				return comments, nil
			},
			RenderText: func(comments []response.GistComment, context surface.CLITextContext) error {
				if len(comments) == 0 {
					_, err := fmt.Fprintln(context.Writer, "No comments found")
					return err
				}
				for _, c := range comments {
					if _, err := fmt.Fprintf(context.Writer, "%d: %s\n", c.ID, c.Body); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[commentTargetInput, *response.GistComment]{
			ID:        "gist.comment.view",
			Summary:   "View a comment",
			Path:      []string{"gist", "comment", "view"},
			Arguments: commentArgs(true),
			Decode:    decodeCommentTarget,
			Handler: func(input commentTargetInput, execCtx surface.ExecutionContext) (*response.GistComment, error) {
				commentID, err := surfacecli.ParseInt64Arg(input.CommentID, "comment ID")
				if err != nil {
					return nil, err
				}
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				comment, err := client.GetGistComment(input.GistID, commentID)
				if err != nil {
					return nil, fmt.Errorf("failed to get gist comment: %w", err)
				}
				return comment, nil
			},
			RenderText: func(comment *response.GistComment, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "ID: %d\nBody: %s\nCreated: %s\nUpdated: %s\n",
					comment.ID, comment.Body, comment.CreatedAt, comment.UpdatedAt)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[commentCreateInput, *response.GistComment]{
			ID:        "gist.comment.create",
			Summary:   "Create a comment on a gist",
			Path:      []string{"gist", "comment", "create"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: commentArgs(false),
			Options: []surface.CLIOption{
				{Name: "body", Shorthand: "b", Description: "Comment body (required)", Kind: surface.CLIValueString, Required: true},
			},
			Decode: func(values surface.CLIValues) (commentCreateInput, error) {
				return commentCreateInput{
					GistID: surfacecli.Argument(values, "gist_id"),
					Body:   surfacecli.StringOption(values.Options, "body"),
				}, nil
			},
			PlanSummary: func(input commentCreateInput) string {
				return fmt.Sprintf("Create comment on gist %s", input.GistID)
			},
			Execute: func(input commentCreateInput, execCtx surface.ExecutionContext) (*response.GistComment, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				comment, err := client.CreateGistComment(input.GistID, api.CreateGistCommentOptions{
					Body: input.Body,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to create gist comment: %w", err)
				}
				return comment, nil
			},
			RenderText: func(comment *response.GistComment, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Comment created: %d\n", comment.ID)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[commentUpdateInput, *response.GistComment]{
			ID:        "gist.comment.update",
			Summary:   "Update a comment",
			Path:      []string{"gist", "comment", "update"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: commentArgs(true),
			Options: []surface.CLIOption{
				{Name: "body", Shorthand: "b", Description: "New comment body (required)", Kind: surface.CLIValueString, Required: true},
			},
			Decode: func(values surface.CLIValues) (commentUpdateInput, error) {
				return commentUpdateInput{
					GistID:    surfacecli.Argument(values, "gist_id"),
					CommentID: surfacecli.Argument(values, "comment_id"),
					Body:      surfacecli.StringOption(values.Options, "body"),
				}, nil
			},
			PlanSummary: func(input commentUpdateInput) string {
				return fmt.Sprintf("Update comment %s on gist %s", input.CommentID, input.GistID)
			},
			Execute: func(input commentUpdateInput, execCtx surface.ExecutionContext) (*response.GistComment, error) {
				commentID, err := surfacecli.ParseInt64Arg(input.CommentID, "comment ID")
				if err != nil {
					return nil, err
				}
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				comment, err := client.UpdateGistComment(input.GistID, commentID, api.UpdateGistCommentOptions{
					Body: input.Body,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to update gist comment: %w", err)
				}
				return comment, nil
			},
			RenderText: func(comment *response.GistComment, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Comment updated: %d\n", comment.ID)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[commentTargetInput, surfacecli.ActionResult]{
			ID:        "gist.comment.delete",
			Summary:   "Delete a comment",
			Path:      []string{"gist", "comment", "delete"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: commentArgs(true),
			Decode:    decodeCommentTarget,
			PlanSummary: func(input commentTargetInput) string {
				return fmt.Sprintf("Delete comment %s on gist %s", input.CommentID, input.GistID)
			},
			Execute: func(input commentTargetInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
				commentID, err := surfacecli.ParseInt64Arg(input.CommentID, "comment ID")
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				if err := client.DeleteGistComment(input.GistID, commentID); err != nil {
					return surfacecli.ActionResult{}, fmt.Errorf("failed to delete gist comment: %w", err)
				}
				return surfacecli.ActionResult{
					Message: fmt.Sprintf("Comment %d deleted\n", commentID),
					Data:    map[string]any{"gist_id": input.GistID, "comment_id": commentID},
				}, nil
			},
			RenderText: surfacecli.RenderMessageText,
		}),
	}
}
