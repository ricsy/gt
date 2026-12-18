package notification

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
	"github.com/ricsy/gt/pkg/api/response"
)

type repoListInput struct {
	Owner         string `json:"owner"`
	Repo          string `json:"repo"`
	Unread        bool   `json:"unread,omitempty"`
	Participating bool   `json:"participating,omitempty"`
	Type          string `json:"type,omitempty"`
	Since         string `json:"since,omitempty"`
	Before        string `json:"before,omitempty"`
	IDs           string `json:"ids,omitempty"`
	Page          int    `json:"page,omitempty"`
	PerPage       int    `json:"per_page,omitempty"`
	Fields        string `json:"fields,omitempty"`
}

type repoMarkReadInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	IDs   string `json:"ids,omitempty"`
}

type threadListInput struct {
	Unread        bool   `json:"unread,omitempty"`
	Participating bool   `json:"participating,omitempty"`
	Type          string `json:"type,omitempty"`
	Since         string `json:"since,omitempty"`
	Before        string `json:"before,omitempty"`
	IDs           string `json:"ids,omitempty"`
	Page          int    `json:"page,omitempty"`
	PerPage       int    `json:"per_page,omitempty"`
	Fields        string `json:"fields,omitempty"`
}

type notificationListOutput struct {
	Result    *response.UserNotificationList
	projected any
}

func (o notificationListOutput) MarshalJSON() ([]byte, error) {
	if o.projected != nil {
		return json.Marshal(o.projected)
	}
	var totalCount int64
	items := []response.UserNotification{}
	if o.Result != nil {
		totalCount = o.Result.TotalCount
		if o.Result.List != nil {
			items = o.Result.List
		}
	}
	return json.Marshal(struct {
		TotalCount int64                       `json:"total_count"`
		List       []response.UserNotification `json:"list"`
	}{
		TotalCount: totalCount,
		List:       items,
	})
}

func validateNotificationFields(fields string) error {
	if fields == "" {
		return nil
	}
	_, err := surfacecli.ParseFields(fields)
	return err
}

func buildNotificationListOutput(result *response.UserNotificationList, fields string) (notificationListOutput, error) {
	out := notificationListOutput{Result: result}
	if fields != "" {
		var totalCount int64
		items := []response.UserNotification{}
		if result != nil {
			totalCount = result.TotalCount
			if result.List != nil {
				items = result.List
			}
		}
		projected, err := surfacecli.ProjectFields(items, fields)
		if err != nil {
			return notificationListOutput{}, err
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
}

type idsInput struct {
	IDs string `json:"ids,omitempty"`
}

type idInput struct {
	ID string `json:"id"`
}

type countInput struct {
	Unread bool `json:"unread,omitempty"`
}

func threadFilterOptions() []surface.CLIOption {
	opts := append([]surface.CLIOption{
		{Name: "unread", Description: "Only show unread notifications", Kind: surface.CLIValueBool},
		{Name: "participating", Description: "Only show participating notifications", Kind: surface.CLIValueBool},
		{Name: "type", Description: "Filter by type: all, event, referer", Kind: surface.CLIValueString},
		{Name: "since", Description: "Notifications after this time (ISO 8601)", Kind: surface.CLIValueString},
		{Name: "before", Description: "Notifications before this time (ISO 8601)", Kind: surface.CLIValueString},
		{Name: "ids", Description: "Filter by notification IDs (comma-separated)", Kind: surface.CLIValueString},
	}, surfacecli.PaginationOptions()...)
	return append(opts, surfacecli.FieldsOption())
}

func decodeID(values surface.CLIValues) (idInput, error) {
	id := surfacecli.Argument(values, "id")
	if id == "" {
		id = surfacecli.StringOption(values.Options, "id")
	}
	return idInput{ID: id}, nil
}

func decodeIDs(values surface.CLIValues) (idsInput, error) {
	return idsInput{
		IDs: surfacecli.StringOption(values.Options, "ids"),
	}, nil
}

func optionalTrue(flag bool) *bool {
	if !flag {
		return nil
	}
	v := true
	return &v
}

func unreadBadge(unread bool) string {
	if unread {
		return " [UNREAD]"
	}
	return ""
}

func renderCountedList[T any](w io.Writer, noun string, total int64, items []T, formatItem func(T) string) error {
	if total == 0 {
		_, err := fmt.Fprintf(w, "No %s found\n", noun)
		return err
	}
	_, _ = fmt.Fprintf(w, "Total: %d %s\n", total, noun)
	for _, item := range items {
		_, _ = fmt.Fprintln(w, formatItem(item))
	}
	return nil
}

func defineMarkAllReadCommand(
	id, summary string,
	path []string,
	itemSingular, itemPlural string,
	mark func(*api.Client, string) error,
) surface.Declaration {
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[idsInput, surfacecli.ActionResult]{
		ID:      id,
		Summary: summary,
		Path:    path,
		Effects: []surface.Effect{surface.EffectExecute},
		Options: []surface.CLIOption{
			{Name: "ids", Description: fmt.Sprintf("Specific %s IDs to mark (comma-separated)", itemSingular), Kind: surface.CLIValueString},
		},
		Decode: decodeIDs,
		PlanSummary: func(_ idsInput) string {
			return fmt.Sprintf("Mark all %s as read", itemPlural)
		},
		Execute: func(input idsInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := mark(client, input.IDs); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to mark all %s as read: %w", itemPlural, err)
			}
			return surfacecli.ActionResult{Message: fmt.Sprintf("All %s marked as read\n", itemPlural)}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

func defineMarkSingleReadCommand(
	id, summary string,
	path []string,
	itemLower, itemTitle string,
	mark func(*api.Client, string) error,
) surface.Declaration {
	idDesc := itemTitle + " ID"
	return surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[idInput, surfacecli.ActionResult]{
		ID:      id,
		Summary: summary,
		Path:    path,
		Effects: []surface.Effect{surface.EffectExecute},
		Arguments: []surface.CLIArgument{
			{Name: "id", Description: idDesc, Required: true},
		},
		Options: []surface.CLIOption{
			{Name: "id", Description: idDesc, Kind: surface.CLIValueString},
		},
		Decode: decodeID,
		PlanSummary: func(input idInput) string {
			return fmt.Sprintf("Mark %s %s as read", itemLower, input.ID)
		},
		Execute: func(input idInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
			client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
			if err != nil {
				return surfacecli.ActionResult{}, err
			}
			if err := mark(client, input.ID); err != nil {
				return surfacecli.ActionResult{}, fmt.Errorf("failed to mark %s as read: %w", itemLower, err)
			}
			return surfacecli.ActionResult{
				Message: fmt.Sprintf("%s %s marked as read\n", itemTitle, input.ID),
			}, nil
		},
		RenderText: surfacecli.RenderMessageText,
	})
}

// SurfaceDeclarations 返回 notification 领域的全部命令声明。
func SurfaceDeclarations() []surface.Declaration {
	declarations := []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[repoListInput, notificationListOutput]{
			ID:      "notification.repo.list",
			Summary: "List notifications for a repo",
			Path:    []string{"notification", "repo", "list"},
			Options: append(surfacecli.OwnerRepoOptions(), threadFilterOptions()...),
			Decode: func(values surface.CLIValues) (repoListInput, error) {
				return repoListInput{
					Owner:         surfacecli.StringOption(values.Options, "owner"),
					Repo:          surfacecli.StringOption(values.Options, "repo"),
					Unread:        surfacecli.BoolOption(values.Options, "unread"),
					Participating: surfacecli.BoolOption(values.Options, "participating"),
					Type:          surfacecli.StringOption(values.Options, "type"),
					Since:         surfacecli.StringOption(values.Options, "since"),
					Before:        surfacecli.StringOption(values.Options, "before"),
					IDs:           surfacecli.StringOption(values.Options, "ids"),
					Page:          surfacecli.IntOption(values.Options, "page"),
					PerPage:       surfacecli.IntOption(values.Options, "per-page"),
					Fields:        strings.TrimSpace(surfacecli.StringOption(values.Options, "fields")),
				}, nil
			},
			Validate: func(input repoListInput) error {
				if err := surfacecli.ValidatePagination(input.Page, input.PerPage); err != nil {
					return err
				}
				return validateNotificationFields(input.Fields)
			},
			Handler: func(input repoListInput, execCtx surface.ExecutionContext) (notificationListOutput, error) {
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return notificationListOutput{}, err
				}
				result, err := client.ListRepoNotifications(owner, repo, api.ListRepoNotificationsOptions{
					Unread:        optionalTrue(input.Unread),
					Participating: optionalTrue(input.Participating),
					Type:          input.Type,
					Since:         input.Since,
					Before:        input.Before,
					IDs:           input.IDs,
					Page:          input.Page,
					PerPage:       input.PerPage,
				})
				if err != nil {
					return notificationListOutput{}, fmt.Errorf("failed to list repo notifications: %w", err)
				}
				return buildNotificationListOutput(result, input.Fields)
			},
			RenderText: func(output notificationListOutput, context surface.CLITextContext) error {
				result := output.Result
				return renderCountedList(context.Writer, "notifications", result.TotalCount, result.List, func(n response.UserNotification) string {
					return fmt.Sprintf("#%d %s%s - %s", n.ID, n.Subject.Title, unreadBadge(n.Unread), n.Repository.FullName)
				})
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[repoMarkReadInput, surfacecli.ActionResult]{
			ID:      "notification.repo.mark-read",
			Summary: "Mark repo notifications as read",
			Path:    []string{"notification", "repo", "mark-read"},
			Effects: []surface.Effect{surface.EffectExecute},
			Options: append(surfacecli.OwnerRepoOptions(),
				surface.CLIOption{Name: "ids", Description: "Specific notification IDs to mark (comma-separated)", Kind: surface.CLIValueString},
			),
			Decode: func(values surface.CLIValues) (repoMarkReadInput, error) {
				return repoMarkReadInput{
					Owner: surfacecli.StringOption(values.Options, "owner"),
					Repo:  surfacecli.StringOption(values.Options, "repo"),
					IDs:   surfacecli.StringOption(values.Options, "ids"),
				}, nil
			},
			Validate: func(input repoMarkReadInput) error {
				return cmdruntime.ValidateExplicitOwnerRepo(input.Owner, input.Repo)
			},
			PlanSummary: func(input repoMarkReadInput) string {
				return fmt.Sprintf("Mark notifications as read for %s", cmdruntime.FormatRepoTarget(input.Owner, input.Repo))
			},
			Execute: func(input repoMarkReadInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
				owner, repo, client, err := cmdruntime.ResolveOwnerRepoClient(execCtx.ContextOrBackground(), input.Owner, input.Repo)
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				err = client.MarkRepoNotificationsRead(owner, repo, api.MarkNotificationsReadOptions{
					IDs: input.IDs,
				})
				if err != nil {
					return surfacecli.ActionResult{}, fmt.Errorf("failed to mark notifications as read: %w", err)
				}
				return surfacecli.ActionResult{Message: "Notifications marked as read\n"}, nil
			},
			RenderText: surfacecli.RenderMessageText,
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[threadListInput, notificationListOutput]{
			ID:      "notification.thread.list",
			Summary: "List all notifications",
			Path:    []string{"notification", "thread", "list"},
			Options: threadFilterOptions(),
			Decode: func(values surface.CLIValues) (threadListInput, error) {
				return threadListInput{
					Unread:        surfacecli.BoolOption(values.Options, "unread"),
					Participating: surfacecli.BoolOption(values.Options, "participating"),
					Type:          surfacecli.StringOption(values.Options, "type"),
					Since:         surfacecli.StringOption(values.Options, "since"),
					Before:        surfacecli.StringOption(values.Options, "before"),
					IDs:           surfacecli.StringOption(values.Options, "ids"),
					Page:          surfacecli.IntOption(values.Options, "page"),
					PerPage:       surfacecli.IntOption(values.Options, "per-page"),
					Fields:        strings.TrimSpace(surfacecli.StringOption(values.Options, "fields")),
				}, nil
			},
			Validate: func(input threadListInput) error {
				if err := surfacecli.ValidatePagination(input.Page, input.PerPage); err != nil {
					return err
				}
				return validateNotificationFields(input.Fields)
			},
			Handler: func(input threadListInput, execCtx surface.ExecutionContext) (notificationListOutput, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return notificationListOutput{}, err
				}
				result, err := client.ListNotifications(api.ListNotificationsOptions{
					Unread:        optionalTrue(input.Unread),
					Participating: optionalTrue(input.Participating),
					Type:          input.Type,
					Since:         input.Since,
					Before:        input.Before,
					IDs:           input.IDs,
					Page:          input.Page,
					PerPage:       input.PerPage,
				})
				if err != nil {
					return notificationListOutput{}, fmt.Errorf("failed to list notifications: %w", err)
				}
				return buildNotificationListOutput(result, input.Fields)
			},
			RenderText: func(output notificationListOutput, context surface.CLITextContext) error {
				result := output.Result
				return renderCountedList(context.Writer, "notifications", result.TotalCount, result.List, func(n response.UserNotification) string {
					return fmt.Sprintf("#%d %s%s", n.ID, n.Subject.Title, unreadBadge(n.Unread))
				})
			},
		}),
		defineMarkAllReadCommand(
			"notification.thread.mark-all-read",
			"Mark all notifications as read",
			[]string{"notification", "thread", "mark-all-read"},
			"notification",
			"notifications",
			func(client *api.Client, ids string) error {
				return client.MarkAllNotificationsRead(api.MarkNotificationsReadOptions{IDs: ids})
			},
		),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[idInput, *response.UserNotification]{
			ID:      "notification.thread.view",
			Summary: "View a notification",
			Path:    []string{"notification", "thread", "view"},
			Arguments: []surface.CLIArgument{
				{Name: "id", Description: "Notification ID", Required: true},
			},
			Options: []surface.CLIOption{
				{Name: "id", Description: "Notification ID", Kind: surface.CLIValueString},
			},
			Decode: decodeID,
			Handler: func(input idInput, execCtx surface.ExecutionContext) (*response.UserNotification, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				notification, err := client.GetNotification(input.ID)
				if err != nil {
					return nil, fmt.Errorf("failed to get notification: %w", err)
				}
				return notification, nil
			},
			RenderText: func(notification *response.UserNotification, context surface.CLITextContext) error {
				_, _ = fmt.Fprintf(context.Writer, "ID: %d\n", notification.ID)
				_, _ = fmt.Fprintf(context.Writer, "Type: %s\n", notification.Type)
				_, _ = fmt.Fprintf(context.Writer, "Unread: %v\n", notification.Unread)
				_, _ = fmt.Fprintf(context.Writer, "Subject: %s\n", notification.Subject.Title)
				_, _ = fmt.Fprintf(context.Writer, "Repository: %s\n", notification.Repository.FullName)
				if notification.Subject.URL != "" {
					_, _ = fmt.Fprintf(context.Writer, "URL: %s\n", notification.Subject.URL)
				}
				if notification.HTMLURL != "" {
					_, _ = fmt.Fprintf(context.Writer, "HTML URL: %s\n", notification.HTMLURL)
				}
				_, _ = fmt.Fprintf(context.Writer, "Updated: %s\n", notification.UpdatedAt)
				if notification.Actor.Name != "" {
					_, _ = fmt.Fprintf(context.Writer, "Actor: %s\n", notification.Actor.Name)
				}
				return nil
			},
		}),
		defineMarkSingleReadCommand(
			"notification.thread.mark-read",
			"Mark a notification as read",
			[]string{"notification", "thread", "mark-read"},
			"notification",
			"Notification",
			func(client *api.Client, id string) error {
				return client.MarkNotificationRead(id)
			},
		),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[countInput, *response.UserNotificationCount]{
			ID:      "notification.count",
			Summary: "Get notification count",
			Path:    []string{"notification", "count"},
			Options: []surface.CLIOption{
				{Name: "unread", Description: "Only count unread notifications and messages", Kind: surface.CLIValueBool},
			},
			Decode: func(values surface.CLIValues) (countInput, error) {
				return countInput{
					Unread: surfacecli.BoolOption(values.Options, "unread"),
				}, nil
			},
			Handler: func(input countInput, execCtx surface.ExecutionContext) (*response.UserNotificationCount, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				count, err := client.GetNotificationCount(optionalTrue(input.Unread))
				if err != nil {
					return nil, fmt.Errorf("failed to get notification count: %w", err)
				}
				return count, nil
			},
			RenderText: func(count *response.UserNotificationCount, context surface.CLITextContext) error {
				_, _ = fmt.Fprintf(context.Writer, "Total: %d\n", count.TotalCount)
				_, _ = fmt.Fprintf(context.Writer, "Notifications: %d\n", count.NotificationCount)
				_, _ = fmt.Fprintf(context.Writer, "Messages: %d\n", count.MessageCount)
				return nil
			},
		}),
	}
	return append(declarations, messageSurfaceDeclarations()...)
}
