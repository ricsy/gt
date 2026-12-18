package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestExtractMetadataBindingsAliasesInlineAndIgnoredStructs(t *testing.T) {
	root := t.TempDir()

	writeTestFile(t, root, "pkg/api/endpoint.go", `package api

type Endpoint struct {
	Method string
	Path   string
}

type EndpointGroup struct {
	Direct   Endpoint
	Indirect Endpoint
	RespAlias Endpoint
	Inline   Endpoint
	Local    Endpoint
	RespArg  Endpoint
	MultiA   Endpoint
	MultiB   Endpoint
}

var Demo = EndpointGroup{
	Direct:    Endpoint{"POST", "/demo/direct"},
	Indirect:  Endpoint{"POST", "/demo/indirect"},
	RespAlias: Endpoint{"POST", "/demo/resp-alias"},
	Inline:    Endpoint{"POST", "/demo/inline"},
	Local:     Endpoint{"POST", "/demo/local"},
	RespArg:   Endpoint{"POST", "/demo/resp-arg"},
	MultiA:    Endpoint{"POST", "/demo/multi-a"},
	MultiB:    Endpoint{"POST", "/demo/multi-b"},
}
`)

	writeTestFile(t, root, "pkg/api/response/demo.go", `package response

type PullRequest struct {
	ID      int    `+"`json:\"id\"`"+`
	DiffURL string `+"`json:\"diff_url\"`"+`
}

type DirectRequest struct {
	Title string `+"`json:\"title\"`"+`
}

type InlineRequest struct {
	Text string `+"`json:\"text\"`"+`
}

type LocalRequest struct {
	Body string `+"`json:\"body\"`"+`
}

type SecondRequest struct {
	Flag bool `+"`json:\"flag\"`"+`
}

type RespAliasRequest = DirectRequest
type CycleA = CycleB
type CycleB = CycleA
`)

	writeTestFile(t, root, "pkg/api/demo.go", `package api

import "example.com/pkg/api/response"

type Alias1 = response.DirectRequest
type Alias2 = Alias1
type LocalReqAlias = response.LocalRequest
type PullRequest = response.PullRequest
type CycleAlias = response.CycleA

type Client struct{}

func (c *Client) DoFromEndpoint(ep Endpoint, params []any, body any, out any) error { return nil }

func (c *Client) CallDirect(req Alias1) error {
	return c.DoFromEndpoint(Demo.Direct, nil, req, nil)
}

func (c *Client) CallIndirect(req Alias2) error {
	return c.DoFromEndpoint(Demo.Indirect, nil, req, nil)
}

func (c *Client) CallRespAlias(req response.RespAliasRequest) error {
	return c.DoFromEndpoint(Demo.RespAlias, nil, req, nil)
}

func (c *Client) CallInline(text string) error {
	return c.DoFromEndpoint(Demo.Inline, nil, response.InlineRequest{Text: text}, nil)
}

func (c *Client) CallLocal(body string) error {
	req := LocalReqAlias{Body: body}
	return c.DoFromEndpoint(Demo.Local, nil, &req, nil)
}

func (c *Client) CallWithResponseParam(pr PullRequest, cyc CycleAlias) error {
	return c.DoFromEndpoint(Demo.RespArg, nil, pr, nil)
}

func (c *Client) CallMulti(second response.SecondRequest) error {
	_ = c.DoFromEndpoint(Demo.MultiA, nil, response.InlineRequest{Text: "a"}, nil)
	return c.DoFromEndpoint(Demo.MultiB, nil, second, nil)
}
`)

	cfg := config{
		Go: goConfig{
			EndpointGlobs:         []string{"pkg/api/endpoint.go"},
			EndpointGroupType:     "EndpointGroup",
			ResponseGlobs:         []string{"pkg/api/response/*.go"},
			APIGlobs:              []string{"pkg/api/*.go"},
			RequestStructSuffixes: []string{"Options", "Request"},
			IgnoreRequestStructs:  []string{"PullRequest"},
			ParameterTags:         []string{"json"},
			ParameterNameCase:     "snake_case",
			DirectCallMethod:      "Do",
		},
	}

	meta, err := extractMetadata(root, cfg)
	if err != nil {
		t.Fatalf("extractMetadata() error = %v", err)
	}

	if _, exists := meta.RequestStructs["PullRequest"]; exists {
		t.Fatalf("expected PullRequest to be excluded from requestStructs")
	}
	if _, exists := meta.RequestStructs["DirectRequest"]; !exists {
		t.Fatalf("expected DirectRequest in requestStructs")
	}

	got := map[string][]string{}
	for _, binding := range meta.EndpointBindings {
		got[binding.Method+" "+binding.Path] = binding.RequestStructs
	}

	expected := map[string][]string{
		"POST /demo/direct":     {"DirectRequest"},
		"POST /demo/indirect":   {"DirectRequest"},
		"POST /demo/resp-alias": {"DirectRequest"},
		"POST /demo/inline":     {"InlineRequest"},
		"POST /demo/local":      {"LocalRequest"},
		"POST /demo/multi-a":    {"InlineRequest"},
		"POST /demo/multi-b":    {"SecondRequest"},
	}

	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("endpoint bindings mismatch:\ngot:  %#v\nwant: %#v", got, expected)
	}
}

func writeTestFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatalf("MkdirAll(%s) error = %v", full, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", full, err)
	}
}
