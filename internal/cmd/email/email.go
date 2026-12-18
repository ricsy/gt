package email

import (
	"fmt"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/api/response"
)

type listInput struct{}

// SurfaceDeclarations 返回 email 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineReadCommand(surfacecli.ReadSpec[listInput, []response.Email]{
			ID:      "email.list",
			Summary: "List all emails",
			Path:    []string{"email", "list"},
			Decode: func(_ surface.CLIValues) (listInput, error) {
				return listInput{}, nil
			},
			Handler: func(_ listInput, execCtx surface.ExecutionContext) ([]response.Email, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return nil, err
				}
				emails, err := client.ListEmails()
				if err != nil {
					return nil, fmt.Errorf("failed to list emails: %w", err)
				}
				return emails, nil
			},
			RenderText: func(emails []response.Email, context surface.CLITextContext) error {
				if len(emails) == 0 {
					_, err := fmt.Fprintln(context.Writer, "No emails found")
					return err
				}
				for _, e := range emails {
					verified := ""
					if e.Verified {
						verified = " [verified]"
					}
					state := e.State
					if state == "" {
						state = "unknown"
					}
					if _, err := fmt.Fprintf(context.Writer, "%s (%s)%s\n", e.Email, state, verified); err != nil {
						return err
					}
				}
				return nil
			},
		}),
	}
}
