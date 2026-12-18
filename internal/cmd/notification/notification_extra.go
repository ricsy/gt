package notification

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

type messageListInput struct {
	Unread  bool   `json:"unread,omitempty"`
	Since   string `json:"since,omitempty"`
	Before  string `json:"before,omitempty"`
	IDs     string `json:"ids,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
	Fields  string `json:"fields,omitempty"`
}

type messageListOutput struct {
	Result    *response.UserMessageList
	projected any
}

func (o messageListOutput) MarshalJSON() ([]byte, error) {
	if o.projected != nil {
		return json.Marshal(o.projected)
	}
	var totalCount int64
	items := []response.UserMessage{}
	if o.Result != nil {
		totalCount = o.Result.TotalCount
		if o.Result.List != nil {
			items = o.Result.List
		}
	}
	return json.Marshal(struct {
		TotalCount int64                  `json:"total_count"`
		List       []response.UserMessage `json:"list"`
	}{
		TotalCount: totalCount,
		List:       items,
	})
}

type messageCreateInput struct {
	Username string `json:"username"`
	Content  string `json:"content"`
}

func messageSurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[messageListInput, messageListOutput]{
			ID:      "notification.message.list",
			Summary: "List messages",
			Path:    []string{"notification", "message", "list"},
			Options: append(append([]surface.CLIOption{
				{Name: "unread", Description: "Only show unread messages", Kind: surface.CLIValueBool},
				{Name: "since", Description: "Messages after this time (ISO 8601)", Kind: surface.CLIValueString},
				{Name: "before", Description: "Messages before this time (ISO 8601)", Kind: surface.CLIValueString},
				{Name: "ids", Description: "Filter by message IDs (comma-separated)", Kind: surface.CLIValueString},
			}, surfacecli.PaginationOptions()...), surfacecli.FieldsOption()),
			Decode: func(values surface.CLIValues) (messageListInput, error) {
				return messageListInput{
					Unread:  surfacecli.BoolOption(values.Options, "unread"),
					Since:   surfacecli.StringOption(values.Options, "since"),
					Before:  surfacecli.StringOption(values.Options, "before"),
					IDs:     surfacecli.StringOption(values.Options, "ids"),
					Page:    surfacecli.IntOption(values.Options, "page"),
					PerPage: surfacecli.IntOption(values.Options, "per-page"),
					Fields:  strings.TrimSpace(surfacecli.StringOption(values.Options, "fields")),
				}, nil
			},
			Validate: func(input messageListInput) error {
				if err := surfacecli.ValidatePagination(input.Page, input.PerPage); err != nil {
					return err
				}
				return validateNotificationFields(input.Fields)
			},
			Handler: func(input messageListInput, execCtx surface.ExecutionContext) (messageListOutput, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return messageListOutput{}, err
				}
				result, err := client.ListMessages(api.ListMessagesOptions{
					Unread:  optionalTrue(input.Unread),
					Since:   input.Since,
					Before:  input.Before,
					IDs:     input.IDs,
					Page:    input.Page,
					PerPage: input.PerPage,
				})
				if err != nil {
					return messageListOutput{}, fmt.Errorf("failed to list messages: %w", err)
				}
				out := messageListOutput{Result: result}
				if input.Fields != "" {
					var totalCount int64
					items := []response.UserMessage{}
					if result != nil {
						totalCount = result.TotalCount
						if result.List != nil {
							items = result.List
						}
					}
					projected, err := surfacecli.ProjectFields(items, input.Fields)
					if err != nil {
						return messageListOutput{}, err
					}
					out.projected = struct {
						TotalCount int64 `json:"total_count"`
						List       any   `json:"list"`
					}{
						TotalCount: totalCount,
						List:       projected,
					}
				}
				return out, nil
			},
			RenderText: func(output messageListOutput, context surface.CLITextContext) error {
				result := output.Result
				return renderCountedList(context.Writer, "messages", result.TotalCount, result.List, func(m response.UserMessage) string {
					return fmt.Sprintf("#%d %s%s - %s", m.ID, m.Sender.Name, unreadBadge(m.Unread), m.Content)
				})
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[messageCreateInput, *response.UserMessage]{
			ID:      "notification.message.create",
			Summary: "Send a message",
			Path:    []string{"notification", "message", "create"},
			Effects: []surface.Effect{surface.EffectExecute},
			Options: []surface.CLIOption{
				{Name: "username", Description: "Recipient username (required)", Kind: surface.CLIValueString, Required: true},
				{Name: "content", Shorthand: "c", Description: "Message content (required)", Kind: surface.CLIValueString, Required: true},
			},
			Decode: func(values surface.CLIValues) (messageCreateInput, error) {
				return messageCreateInput{
					Username: surfacecli.StringOption(values.Options, "username"),
					Content:  surfacecli.StringOption(values.Options, "content"),
				}, nil
			},
			PlanSummary: func(input messageCreateInput) string {
				return fmt.Sprintf("Send message to %s", input.Username)
			},
			Execute: func(input messageCreateInput, execCtx surface.ExecutionContext) (*response.UserMessage, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				msg, err := client.CreateMessage(api.CreateMessageOptions{
					Username: input.Username,
					Content:  input.Content,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to create message: %w", err)
				}
				return msg, nil
			},
			RenderText: func(msg *response.UserMessage, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Message sent: #%d\n", msg.ID)
				return err
			},
		}),
		defineMarkAllReadCommand(
			"notification.message.mark-all-read",
			"Mark all messages as read",
			[]string{"notification", "message", "mark-all-read"},
			"message",
			"messages",
			func(client *api.Client, ids string) error {
				return client.MarkAllMessagesRead(api.MarkMessagesReadOptions{IDs: ids})
			},
		),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[idInput, *response.UserMessage]{
			ID:      "notification.message.view",
			Summary: "View a message",
			Path:    []string{"notification", "message", "view"},
			Arguments: []surface.CLIArgument{
				{Name: "id", Description: "Message ID", Required: true},
			},
			Options: []surface.CLIOption{
				{Name: "id", Description: "Message ID", Kind: surface.CLIValueString},
			},
			Decode: decodeID,
			Handler: func(input idInput, execCtx surface.ExecutionContext) (*response.UserMessage, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				msg, err := client.GetMessage(input.ID)
				if err != nil {
					return nil, fmt.Errorf("failed to get message: %w", err)
				}
				return msg, nil
			},
			RenderText: func(msg *response.UserMessage, context surface.CLITextContext) error {
				_, _ = fmt.Fprintf(context.Writer, "ID: %d\n", msg.ID)
				_, _ = fmt.Fprintf(context.Writer, "Unread: %v\n", msg.Unread)
				_, _ = fmt.Fprintf(context.Writer, "Content: %s\n", msg.Content)
				_, _ = fmt.Fprintf(context.Writer, "Sender: %s\n", msg.Sender.Name)
				if msg.URL != "" {
					_, _ = fmt.Fprintf(context.Writer, "URL: %s\n", msg.URL)
				}
				if msg.HTMLURL != "" {
					_, _ = fmt.Fprintf(context.Writer, "HTML URL: %s\n", msg.HTMLURL)
				}
				_, _ = fmt.Fprintf(context.Writer, "Updated: %s\n", msg.UpdatedAt)
				return nil
			},
		}),
		defineMarkSingleReadCommand(
			"notification.message.mark-read",
			"Mark a message as read",
			[]string{"notification", "message", "mark-read"},
			"message",
			"Message",
			func(client *api.Client, id string) error {
				return client.MarkMessageRead(id)
			},
		),
	}
}
