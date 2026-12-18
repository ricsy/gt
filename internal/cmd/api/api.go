// Package api 提供原始 API 请求命令的声明与执行逻辑。
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	surface "github.com/ricsy/command-surface-go"
	"github.com/ricsy/gt/internal/cmdruntime"
	"github.com/ricsy/gt/internal/surfacecli"
	"github.com/ricsy/gt/pkg/config"
)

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
			PlanSummary: func(input apiRequestInput) string {
				return fmt.Sprintf("Send %s request to %s", input.Method, input.Path)
			},
			Execute: func(input apiRequestInput, execCtx surface.ExecutionContext) (apiRequestOutput, error) {
				client, err := cmdruntime.GetClient(execCtx.ContextOrBackground())
				if err != nil {
					return apiRequestOutput{}, err
				}
				token := client.Token()
				targetURL := config.APIURL(cmdruntime.ResolveCommandHost()) + input.Path

				var bodyReader io.Reader
				if input.Body != "" {
					bodyReader = bytes.NewBufferString(input.Body)
				}

				req, err := http.NewRequestWithContext(execCtx.ContextOrBackground(), input.Method, targetURL, bodyReader)
				if err != nil {
					return apiRequestOutput{}, err
				}
				req.Header.Set("Authorization", "token "+token)
				req.Header.Set("Content-Type", "application/json")

				resp, err := cmdruntime.NewCommandHTTPClient().Do(req)
				if err != nil {
					return apiRequestOutput{}, err
				}
				defer func() { _ = resp.Body.Close() }()

				respBody, err := io.ReadAll(resp.Body)
				if err != nil {
					return apiRequestOutput{}, err
				}
				if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
					return apiRequestOutput{}, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(respBody))
				}

				return apiRequestOutput{
					StatusCode: resp.StatusCode,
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
