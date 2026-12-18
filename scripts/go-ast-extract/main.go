package main

import (
	"encoding/json"
	"flag"
	"go/token"
	"os"
	"path/filepath"
)

type metadata struct {
	Endpoints        []endpoint               `json:"endpoints"`
	RequestStructs   map[string]requestStruct `json:"requestStructs"`
	EndpointBindings []endpointBinding        `json:"endpointBindings,omitempty"`
	DirectCalls      []directCall             `json:"directCalls"`
}

type config struct {
	Go goConfig `json:"go"`
}

type goConfig struct {
	EndpointFile          string   `json:"endpointFile"`
	EndpointGlobs         []string `json:"endpointGlobs"`
	EndpointGroupType     string   `json:"endpointGroupType"`
	ResponseGlobs         []string `json:"responseGlobs"`
	APIGlobs              []string `json:"apiGlobs"`
	RequestStructSuffixes []string `json:"requestStructSuffixes"`
	IgnoreRequestStructs  []string `json:"ignoreRequestStructs"`
	ParameterTags         []string `json:"parameterTags"`
	ParameterNameCase     string   `json:"parameterNameCase"`
	DirectCallMethod      string   `json:"directCallMethod"`
	IgnoreDirectCallFiles []string `json:"ignoreDirectCallFiles"`
}

type endpoint struct {
	Group  string `json:"group"`
	Action string `json:"action"`
	Method string `json:"method"`
	Path   string `json:"path"`
	File   string `json:"file"`
	Line   int    `json:"line"`
}

type requestStruct struct {
	File   string  `json:"file"`
	Line   int     `json:"line"`
	Fields []field `json:"fields"`
}

type field struct {
	Name      string   `json:"name"`
	ParamName string   `json:"paramName"`
	Tags      []string `json:"tags,omitempty"`
}

type endpointBinding struct {
	Method         string   `json:"method"`
	Path           string   `json:"path"`
	Function       string   `json:"function"`
	File           string   `json:"file"`
	Line           int      `json:"line"`
	RequestStructs []string `json:"requestStructs"`
}

type directCall struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Method string `json:"method,omitempty"`
	Path   string `json:"path,omitempty"`
}

func main() {
	root := flag.String("root", ".", "repository root")
	configPath := flag.String("config", "scripts/api-doc-diff.config.json", "comparison config path")
	flag.Parse()

	cfg, err := readConfig(*configPath)
	if err != nil {
		exitErr(err)
	}

	result, err := extractMetadata(*root, cfg)
	if err != nil {
		exitErr(err)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		exitErr(err)
	}
}

func extractMetadata(root string, cfg config) (metadata, error) {
	fset := token.NewFileSet()
	result := metadata{
		RequestStructs: map[string]requestStruct{},
	}

	endpoints, err := extractEndpoints(fset, root, cfg)
	if err != nil {
		return result, err
	}

	requestStructs, err := extractRequestStructs(fset, root, cfg)
	if err != nil {
		return result, err
	}
	result.RequestStructs = requestStructs

	directEndpoints, directCalls, bindings, err := extractAPICallsAndBindings(fset, root, cfg, endpoints, requestStructs)
	if err != nil {
		return result, err
	}
	result.Endpoints = append(endpoints, directEndpoints...)
	result.EndpointBindings = bindings
	result.DirectCalls = directCalls
	return result, nil
}

func readConfig(path string) (config, error) {
	var cfg config
	// #nosec G304 -- config path is explicitly provided via CLI flag.
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return cfg, err
	}
	defer func() { _ = file.Close() }()
	err = json.NewDecoder(file).Decode(&cfg)
	return cfg, err
}

func rel(root, path string) string {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(relative)
}

func exitErr(err error) {
	_ = json.NewEncoder(os.Stderr).Encode(map[string]string{"error": err.Error()})
	os.Exit(1)
}
