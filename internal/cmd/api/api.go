// Package api 提供原始 API 请求命令的声明与执行逻辑。
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	pkgapi "github.com/ricsy/gt/pkg/api"
)

func validateAPIRequestInput(input apiRequestInput) error {
	switch strings.ToUpper(strings.TrimSpace(input.Method)) {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions:
	default:
		return fmt.Errorf("unsupported HTTP method %q: expected GET, POST, PUT, PATCH, DELETE, HEAD, or OPTIONS", input.Method)
	}
	if err := pkgapi.ValidateRawPath(input.Path); err != nil {
		return err
	}
	if input.Body != "" && !json.Valid([]byte(input.Body)) {
		return fmt.Errorf("invalid JSON request body")
	}
	return nil
}

type apiRequestInput struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Body   string `json:"body,omitempty"`
	Raw    bool   `json:"raw,omitempty"`
}

type apiRequestOutput struct {
	StatusCode int    `json:"status_code"`
	Body       string `json:"body"`
	Raw        bool   `json:"-"`
}

func resolveAPIRequestEffects(input apiRequestInput, _ surface.ExecutionContext) ([]surface.Effect, error) {
	switch strings.ToUpper(input.Method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return []surface.Effect{surface.EffectExternalRead}, nil
	default:
		return []surface.Effect{surface.EffectExecute}, nil
	}
}

// SurfaceDeclarations 返回 api 领域的所有命令声明。
func SurfaceDeclarations() []surface.Declaration {
	return []surface.Declaration{
		surfacecli.DefineMutatingCommand(surfacecli.MutatingSpec[apiRequestInput, apiRequestOutput]{
			ID:      "gt.api",
			Summary: "Make a raw API request",
			Description: `Make a raw request to the Gitee API.

Examples:
  gt api GET /user
  gt api POST /repos/owner/repo/issues --body '{"title":"New Issue"}'
  gt api GET /user --raw`,
			Path:           []string{"api"},
			Effects:        []surface.Effect{surface.EffectExternalRead, surface.EffectExecute},
			ResolveEffects: resolveAPIRequestEffects,
			Arguments: []surface.CLIArgument{
				{Name: "method", Description: "HTTP method", Required: true},
				{Name: "path", Description: "API path", Required: true},
			},
			Options: []surface.CLIOption{
				{Name: "body", Description: "Request body (JSON)", Kind: surface.CLIValueString},
				{Name: "raw", Description: "Output raw response without formatting", Kind: surface.CLIValueBool},
			},
			Decode: func(values surface.CLIValues) (apiRequestInput, error) {
				return apiRequestInput{
					Method: strings.ToUpper(surfacecli.Argument(values, "method")),
					Path:   surfacecli.Argument(values, "path"),
					Body:   surfacecli.StringOption(values.Options, "body"),
					Raw:    surfacecli.BoolOption(values.Options, "raw"),
				}, nil
			},
			Validate: validateAPIRequestInput,
			PlanSummary: func(input apiRequestInput) string {
				return fmt.Sprintf("Send %s request to %s", input.Method, input.Path)
			},
			Execute: func(input apiRequestInput, execCtx surface.ExecutionContext) (apiRequestOutput, error) {
				ctx := execCtx.ContextOrBackground()
				client, err := cmdruntime.GetClient(ctx)
				if err != nil {
					return apiRequestOutput{}, err
				}
				var reqBody []byte
				if input.Body != "" {
					reqBody = []byte(input.Body)
				}
				statusCode, _, respBody, err := client.DoRawContext(ctx, input.Method, input.Path, reqBody)
				if err != nil {
					return apiRequestOutput{}, err
				}

				return apiRequestOutput{
					StatusCode: statusCode,
					Body:       string(respBody),
					Raw:        input.Raw,
				}, nil
			},
			RenderText: func(output apiRequestOutput, context surface.CLITextContext) error {
				if output.Raw {
					_, err := fmt.Fprintln(context.Writer, output.Body)
					return err
				}
				var prettyJSON bytes.Buffer
				if err := json.Indent(&prettyJSON, []byte(output.Body), "", "  "); err != nil {
					_, writeErr := fmt.Fprintln(context.Writer, output.Body)
					return writeErr
				}
				_, err := fmt.Fprintln(context.Writer, prettyJSON.String())
				return err
			},
		}),
	}
}
