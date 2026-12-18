package email

import (
	"net/http"
	"strings"
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func emailGroup() cobraadapter.Group {
	return cobraadapter.Group{
		Path:    []string{"email"},
		Short:   "Manage user emails",
		RunHelp: true,
	}
}

func TestEmailSurfaceCommands(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), emailGroup())

	emailNode := cmdtest.FindSubcommand(t, root, "email")
	if emailNode.Name() != "email" {
		t.Errorf("expected name 'email', got %s", emailNode.Name())
	}
	if len(emailNode.Commands()) != 1 {
		t.Errorf("expected 1 subcommand, got %d", len(emailNode.Commands()))
	}

	listCmd := cmdtest.FindSubcommand(t, root, "email", "list")
	if listCmd.Name() != "list" {
		t.Errorf("expected subcommand 'list', got %q", listCmd.Name())
	}
}

func TestEmailExecutionContracts(t *testing.T) {
	cases := []struct {
		name        string
		handler     cmdtest.RoundTripFunc
		wantOut     []string
		wantErrText string
	}{
		{
			name: "list emails with verified and unknown state [tc-009-1]",
			handler: func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/api/v5/emails" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				return cmdtest.JSONResponse(http.StatusOK, `[{"email":"alice@example.com","verified":true,"state":"confirmed"},{"email":"pending@example.com","verified":false,"state":""}]`), nil
			},
			wantOut: []string{"alice@example.com (confirmed) [verified]", "pending@example.com (unknown)"},
		},
		{
			name: "list emails empty [tc-009-3]",
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusOK, `[]`), nil
			},
			wantOut: []string{"No emails found"},
		},
		{
			name: "list emails API error [tc-009-4]",
			handler: func(req *http.Request) (*http.Response, error) {
				return cmdtest.JSONResponse(http.StatusUnauthorized, `{"message":"unauthorized"}`), nil
			},
			wantErrText: "failed to list emails",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmdtest.StubCommandHTTPClient(t, tc.handler)
			_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(), emailGroup())
			stdout, _, err := cmdtest.ExecuteCommand(root, "email", "list")

			if tc.wantErrText != "" {
				if err == nil {
					t.Fatalf("Execute() error = nil, want %q", tc.wantErrText)
				}
				if rendered := cmdtest.RenderCLIError(err); !strings.Contains(rendered, tc.wantErrText) {
					t.Fatalf("Execute() error = %q, want substring %q", rendered, tc.wantErrText)
				}
				return
			}
			if err != nil {
				t.Fatalf("Execute() unexpected error: %v (%s)", err, cmdtest.RenderCLIError(err))
			}
			for _, sub := range tc.wantOut {
				if !strings.Contains(stdout, sub) {
					t.Fatalf("stdout = %q, want substring %q", stdout, sub)
				}
			}
		})
	}
}
