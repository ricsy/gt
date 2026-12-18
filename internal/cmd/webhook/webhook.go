package webhook

import (
	"context"
	"fmt"
	"strconv"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type listInput struct {
	Repo    string `json:"repo,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
}

type idInput struct {
	ID   string `json:"id"`
	Repo string `json:"repo,omitempty"`
}

type mutationInput struct {
	ID                  string `json:"id,omitempty"`
	Repo                string `json:"repo,omitempty"`
	URL                 string `json:"url"`
	Title               string `json:"title,omitempty"`
	EncryptionType      int    `json:"encryption_type,omitempty"`
	Password            string `json:"password,omitempty"`
	PushEvents          bool   `json:"push_events,omitempty"`
	TagPushEvents       bool   `json:"tag_push_events,omitempty"`
	IssuesEvents        bool   `json:"issues_events,omitempty"`
	NoteEvents          bool   `json:"note_events,omitempty"`
	MergeRequestsEvents bool   `json:"merge_requests_events,omitempty"`
}

func mutationOptions() []surface.CLIOption {
	return []surface.CLIOption{
		surfacecli.RepoOption(""),
		{Name: "url", Description: "Webhook URL", Kind: surface.CLIValueString},
		{Name: "title", Description: "Webhook title (max 191 chars)", Kind: surface.CLIValueString},
		{Name: "encryption-type", Description: "Encryption type (0=secret, 1=signature)", Kind: surface.CLIValueInt},
		{Name: "password", Description: "Password", Kind: surface.CLIValueString},
		{Name: "push-events", Description: "Trigger on push events", Kind: surface.CLIValueBool},
		{Name: "tag-push-events", Description: "Trigger on tag push events", Kind: surface.CLIValueBool},
		{Name: "issues-events", Description: "Trigger on issues events", Kind: surface.CLIValueBool},
		{Name: "note-events", Description: "Trigger on note events", Kind: surface.CLIValueBool},
		{Name: "merge-requests-events", Description: "Trigger on merge requests events", Kind: surface.CLIValueBool},
	}
}

var webhookIDArgList = surfacecli.RequiredArguments("id", "Webhook ID")

func decodeIDInput(values surface.CLIValues) (idInput, error) {
	return idInput{
		ID:   surfacecli.Argument(values, "id"),
		Repo: surfacecli.StringOption(values.Options, "repo"),
	}, nil
}

func decodeMutationInput(values surface.CLIValues) (mutationInput, error) {
	return mutationInput{
		ID:                  surfacecli.Argument(values, "id"),
		Repo:                surfacecli.StringOption(values.Options, "repo"),
		URL:                 surfacecli.StringOption(values.Options, "url"),
		Title:               surfacecli.StringOption(values.Options, "title"),
		EncryptionType:      surfacecli.IntOption(values.Options, "encryption-type"),
		Password:            surfacecli.StringOption(values.Options, "password"),
		PushEvents:          surfacecli.BoolOption(values.Options, "push-events"),
		TagPushEvents:       surfacecli.BoolOption(values.Options, "tag-push-events"),
		IssuesEvents:        surfacecli.BoolOption(values.Options, "issues-events"),
		NoteEvents:          surfacecli.BoolOption(values.Options, "note-events"),
		MergeRequestsEvents: surfacecli.BoolOption(values.Options, "merge-requests-events"),
	}, nil
}

func validateWebhookID(raw string) error {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return err
	}
	if id <= 0 {
		return fmt.Errorf("invalid webhook ID %d: must be positive", id)
	}
	return nil
}

func validateWebhookURL(input mutationInput) error {
	if input.URL == "" {
		return fmt.Errorf("url is required: use --url")
	}
	return nil
}

func validateWebhookUpdate(input mutationInput) error {
	if err := validateWebhookURL(input); err != nil {
		return err
	}
	return validateWebhookID(input.ID)
}

func resolveWebhookTarget(ctx context.Context, idStr, repoFlag string) (int64, string, string, *api.Client, error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, "", "", nil, err
	}
	owner, repoName, client, err := cmdruntime.ResolveRepoClient(ctx, repoFlag)
	if err != nil {
		return 0, "", "", nil, err
	}
	return id, owner, repoName, client, nil
}

func defineIDActionCommand(
	id, summary, subcmd, planVerb, resultPrefix string,
	action func(*api.Client, string, string, int64) error,
) surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[idInput, surfacecli.ActionResult]{
		ID:        id,
		Summary:   summary,
		Path:      []string{"webhook", subcmd},
		Effects:   []surface.Effect{surface.EffectExecute},
		Arguments: webhookIDArgList,
		Options:   []surface.CLIOption{surfacecli.RepoOption("")},
		Decode:    decodeIDInput,
		Validate: func(input idInput) error {
			return validateWebhookID(input.ID)
		},
		PlanSummary: func(input idInput) string {
			return fmt.Sprintf("%s webhook #%s", planVerb, input.ID)
		},
		Execute: func(input idInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			webhookID, owner, repoName, client, err := resolveWebhookTarget(execCtx.ContextOrBackground(), input.ID, input.Repo)
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := action(client, owner, repoName, webhookID); err != nil {
				return surfacecli.ActionResult{}, err
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("%s webhook: %d\n", resultPrefix, webhookID),
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

// SurfaceDeclarations 返回 webhook 领域的全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[listInput, []api.Webhook]{
			ID:      "webhook.list",
			Summary: "List webhooks for a repository",
			Path:    []string{"webhook", "list"},
			Options: append([]surface.CLIOption{surfacecli.RepoOption("")}, surfacecli.PaginationOptions()...),
			Decode: func(values surface.CLIValues) (listInput, error) {
				return listInput{
					Repo:    surfacecli.StringOption(values.Options, "repo"),
					Page:    surfacecli.IntOption(values.Options, "page"),
					PerPage: surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Handler: func(input listInput, execCtx surface.ExecutionContext) ([]api.Webhook, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				return client.ListWebhooks(owner, repoName, api.ListWebhooksOptions{
					Page:    input.Page,
					PerPage: input.PerPage,
				})
			},
			RenderText: func(webhooks []api.Webhook, context surface.CLITextContext) error {
				for _, w := range webhooks {
					if _, err := fmt.Fprintf(context.Writer, "%d - %s (%s)\n", w.ID, w.URL, w.Title); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[idInput, *api.Webhook]{
			ID:        "webhook.view",
			Summary:   "View a webhook by ID",
			Path:      []string{"webhook", "view"},
			Arguments: webhookIDArgList,
			Options:   []surface.CLIOption{surfacecli.RepoOption("")},
			Decode:    decodeIDInput,
			Handler: func(input idInput, execCtx surface.ExecutionContext) (*api.Webhook, error) {
				id, owner, repoName, client, err := resolveWebhookTarget(execCtx.ContextOrBackground(), input.ID, input.Repo)
				if err != nil {
					return nil, err
				}
				return client.GetWebhook(owner, repoName, id)
			},
			RenderText: func(webhook *api.Webhook, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "ID: %d\nURL: %s\nTitle: %s\n", webhook.ID, webhook.URL, webhook.Title)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[mutationInput, *api.Webhook]{
			ID:       "webhook.create",
			Summary:  "Create a webhook",
			Path:     []string{"webhook", "create"},
			Effects:  []surface.Effect{surface.EffectExecute},
			Options:  mutationOptions(),
			Decode:   decodeMutationInput,
			Validate: validateWebhookURL,
			PlanSummary: func(input mutationInput) string {
				return fmt.Sprintf("Create webhook %s", input.URL)
			},
			Execute: func(input mutationInput, execCtx surface.ExecutionContext) (*api.Webhook, error) {
				owner, repoName, client, err := cmdruntime.ResolveRepoClient(execCtx.ContextOrBackground(), input.Repo)
				if err != nil {
					return nil, err
				}
				return client.CreateWebhook(owner, repoName, buildCreateOpts(input))
			},
			RenderText: func(webhook *api.Webhook, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Created webhook: %d - %s\n", webhook.ID, webhook.URL)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[mutationInput, *api.Webhook]{
			ID:        "webhook.update",
			Summary:   "Update a webhook",
			Path:      []string{"webhook", "update"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: webhookIDArgList,
			Options:   mutationOptions(),
			Decode:    decodeMutationInput,
			Validate:  validateWebhookUpdate,
			PlanSummary: func(input mutationInput) string {
				return fmt.Sprintf("Update webhook #%s to %s", input.ID, input.URL)
			},
			Execute: func(input mutationInput, execCtx surface.ExecutionContext) (*api.Webhook, error) {
				id, owner, repoName, client, err := resolveWebhookTarget(execCtx.ContextOrBackground(), input.ID, input.Repo)
				if err != nil {
					return nil, err
				}
				return client.UpdateWebhook(owner, repoName, id, buildUpdateOpts(input))
			},
			RenderText: func(webhook *api.Webhook, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Updated webhook: %d - %s\n", webhook.ID, webhook.URL)
				return err
			},
		}),
		defineIDActionCommand(
			"webhook.delete",
			"Delete a webhook",
			"delete",
			"Delete",
			"Deleted",
			func(client *api.Client, owner, repoName string, id int64) error {
				return client.DeleteWebhook(owner, repoName, id)
			},
		),
		defineIDActionCommand(
			"webhook.test",
			"Test a webhook",
			"test",
			"Test",
			"Test",
			func(client *api.Client, owner, repoName string, id int64) error {
				return client.TestWebhook(owner, repoName, id)
			},
		),
	}
}

func buildCreateOpts(input mutationInput) api.CreateWebhookOptions {
	return api.CreateWebhookOptions{
		URL:                 input.URL,
		Title:               input.Title,
		EncryptionType:      input.EncryptionType,
		Password:            input.Password,
		PushEvents:          api.BoolPtr(input.PushEvents),
		TagPushEvents:       api.BoolPtr(input.TagPushEvents),
		IssuesEvents:        api.BoolPtr(input.IssuesEvents),
		NoteEvents:          api.BoolPtr(input.NoteEvents),
		MergeRequestsEvents: api.BoolPtr(input.MergeRequestsEvents),
	}
}

func buildUpdateOpts(input mutationInput) api.UpdateWebhookOptions {
	return api.UpdateWebhookOptions{
		URL:                 input.URL,
		Title:               input.Title,
		EncryptionType:      input.EncryptionType,
		Password:            input.Password,
		PushEvents:          api.BoolPtr(input.PushEvents),
		TagPushEvents:       api.BoolPtr(input.TagPushEvents),
		IssuesEvents:        api.BoolPtr(input.IssuesEvents),
		NoteEvents:          api.BoolPtr(input.NoteEvents),
		MergeRequestsEvents: api.BoolPtr(input.MergeRequestsEvents),
	}
}
