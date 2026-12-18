package user

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api"
)

type keyIDInput struct {
	ID string `json:"id"`
}

type keyCreateInput struct {
	Title string `json:"title"`
	Key   string `json:"key"`
}

type sshKeyItem struct {
	ID        int64  `json:"id"`
	Key       string `json:"key"`
	Title     string `json:"title,omitempty"`
	URL       string `json:"url,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

type namespaceListInput struct {
	Mode    string `json:"mode,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
}

type namespaceViewInput struct {
	Path string `json:"path"`
}

var keyIDArgList = surfacecli.RequiredArguments("id", "SSH key ID")

func decodeKeyID(values surface.CLIValues) (keyIDInput, error) {
	return keyIDInput{ID: surfacecli.Argument(values, "id")}, nil
}

func keyDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[listInput, []sshKeyItem]{
			ID:        "user.key.list",
			Summary:   "List SSH keys",
			Path:      []string{"user", "key", "list"},
			Arguments: usernameArgs(false),
			Options:   surfacecli.PaginationOptions(),
			Decode:    decodeListInput,
			Handler: func(input listInput, execCtx surface.ExecutionContext) ([]sshKeyItem, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				opts := api.ListUsersOptions{Page: input.Page, PerPage: input.PerPage}
				if input.Username != "" {
					keys, err := client.ListUserSSHKeys(input.Username, opts)
					if err != nil {
						return nil, err
					}
					items := make([]sshKeyItem, 0, len(keys))
					for _, key := range keys {
						items = append(items, sshKeyItem{ID: key.ID, Key: key.Key})
					}
					return items, nil
				}
				keys, err := client.ListSSHKeys(opts)
				if err != nil {
					return nil, err
				}
				items := make([]sshKeyItem, 0, len(keys))
				for _, key := range keys {
					items = append(items, sshKeyItem{
						ID:        key.ID,
						Key:       key.Key,
						Title:     key.Title,
						URL:       key.URL,
						CreatedAt: key.CreatedAt,
					})
				}
				return items, nil
			},
			RenderText: func(keys []sshKeyItem, context surface.CLITextContext) error {
				for _, key := range keys {
					if _, err := fmt.Fprintf(context.Writer, "%d\t%s\n", key.ID, key.Key); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[keyIDInput, *api.SSHKey]{
			ID:        "user.key.view",
			Summary:   "Show an SSH key",
			Path:      []string{"user", "key", "view"},
			Arguments: keyIDArgList,
			Decode:    decodeKeyID,
			Handler: func(input keyIDInput, execCtx surface.ExecutionContext) (*api.SSHKey, error) {
				id, err := surfacecli.ParseInt64Arg(input.ID, "key id")
				if err != nil {
					return nil, err
				}
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.GetSSHKey(id)
			},
			RenderText: func(key *api.SSHKey, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "%d\t%s\n%s\n", key.ID, key.Title, key.Key)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[keyCreateInput, *api.SSHKey]{
			ID:      "user.key.create",
			Summary: "Create an SSH key",
			Path:    []string{"user", "key", "create"},
			Effects: []surface.Effect{surface.EffectExecute},
			Options: []surface.CLIOption{
				{Name: "title", Description: "SSH key title", Kind: surface.CLIValueString, Required: true},
				{Name: "key", Description: "SSH public key", Kind: surface.CLIValueString, Required: true},
			},
			Decode: func(values surface.CLIValues) (keyCreateInput, error) {
				return keyCreateInput{
					Title: surfacecli.StringOption(values.Options, "title"),
					Key:   surfacecli.StringOption(values.Options, "key"),
				}, nil
			},
			PlanSummary: func(input keyCreateInput) string {
				return fmt.Sprintf("Create SSH key %q", input.Title)
			},
			Execute: func(input keyCreateInput, execCtx surface.ExecutionContext) (*api.SSHKey, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.CreateSSHKey(api.CreateSSHKeyOptions{Title: input.Title, Key: input.Key})
			},
			RenderText: func(key *api.SSHKey, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "Created SSH key: %d %s\n", key.ID, key.Title)
				return err
			},
		}),
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[keyIDInput, surfacecli.ActionResult]{
			ID:        "user.key.delete",
			Summary:   "Delete an SSH key",
			Path:      []string{"user", "key", "delete"},
			Effects:   []surface.Effect{surface.EffectExecute},
			Arguments: keyIDArgList,
			Decode:    decodeKeyID,
			PlanSummary: func(input keyIDInput) string {
				return fmt.Sprintf("Delete SSH key %s", input.ID)
			},
			Execute: func(input keyIDInput, execCtx surface.ExecutionContext) (surfacecli.ActionResult, error) {
				id, err := surfacecli.ParseInt64Arg(input.ID, "key id")
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return surfacecli.ActionResult{}, err
				}
				if err := client.DeleteSSHKey(id); err != nil {
					return surfacecli.ActionResult{}, err
				}
				return surfacecli.ActionResult{
					Message: fmt.Sprintf("Deleted SSH key: %d\n", id),
					Data:    map[string]int64{"id": id},
				}, nil
			},
			RenderText: surfacecli.RenderMessageText,
		}),
	}
}

func namespaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[namespaceListInput, []api.Namespace]{
			ID:      "user.namespace.list",
			Summary: "List namespaces",
			Path:    []string{"user", "namespace", "list"},
			Options: append(surfacecli.PaginationOptions(),
				surface.CLIOption{Name: "mode", Description: "Namespace mode: project, intrant, all", Kind: surface.CLIValueString},
			),
			Decode: func(values surface.CLIValues) (namespaceListInput, error) {
				return namespaceListInput{
					Mode:    surfacecli.StringOption(values.Options, "mode"),
					Page:    surfacecli.IntOption(values.Options, "page"),
					PerPage: surfacecli.IntOption(values.Options, "per-page"),
				}, nil
			},
			Handler: func(input namespaceListInput, execCtx surface.ExecutionContext) ([]api.Namespace, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.ListNamespaces(api.ListNamespacesOptions{
					Mode:    input.Mode,
					Page:    input.Page,
					PerPage: input.PerPage,
				})
			},
			RenderText: func(namespaces []api.Namespace, context surface.CLITextContext) error {
				for _, ns := range namespaces {
					if _, err := fmt.Fprintf(context.Writer, "%s\t%s\n", ns.Path, ns.Name); err != nil {
						return err
					}
				}
				return nil
			},
		}),
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[namespaceViewInput, *api.Namespace]{
			ID:      "user.namespace.view",
			Summary: "Show a namespace",
			Path:    []string{"user", "namespace", "view"},
			Options: []surface.CLIOption{
				{Name: "path", Description: "Namespace path", Kind: surface.CLIValueString, Required: true},
			},
			Decode: func(values surface.CLIValues) (namespaceViewInput, error) {
				return namespaceViewInput{Path: surfacecli.StringOption(values.Options, "path")}, nil
			},
			Handler: func(input namespaceViewInput, execCtx surface.ExecutionContext) (*api.Namespace, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				return client.GetNamespace(input.Path)
			},
			RenderText: func(ns *api.Namespace, context surface.CLITextContext) error {
				_, err := fmt.Fprintf(context.Writer, "%s\t%s\nURL: %s\n", ns.Path, ns.Name, ns.HTMLURL)
				return err
			},
		}),
	}
}
