package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

func extractEndpoints(fset *token.FileSet, root string, cfg config) ([]endpoint, error) {
	patterns := cfg.Go.EndpointGlobs
	if len(patterns) == 0 && cfg.Go.EndpointFile != "" {
		patterns = []string{cfg.Go.EndpointFile}
	}
	files, err := expandGlobs(root, patterns)
	if err != nil {
		return nil, err
	}

	var endpoints []endpoint
	for _, path := range files {
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, value := range valueSpec.Values {
					if i >= len(valueSpec.Names) {
						continue
					}
					lit, ok := value.(*ast.CompositeLit)
					if !ok {
						continue
					}
					group := valueSpec.Names[i].Name
					if isEndpointGroup(lit.Type, cfg.Go.EndpointGroupType) {
						endpoints = append(endpoints, endpointGroupLiterals(fset, root, group, lit)...)
						continue
					}
					if isEndpointArray(lit.Type) {
						endpoints = append(endpoints, endpointArrayLiterals(fset, root, group, lit)...)
					}
				}
			}
		}
	}
	return endpoints, nil
}

func endpointGroupLiterals(fset *token.FileSet, root, group string, lit *ast.CompositeLit) []endpoint {
	var endpoints []endpoint
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		actionIdent, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		method, path, ok := endpointLiteral(kv.Value)
		if !ok {
			continue
		}
		pos := fset.Position(kv.Pos())
		endpoints = append(endpoints, endpoint{
			Group:  group,
			Action: actionIdent.Name,
			Method: method,
			Path:   path,
			File:   rel(root, pos.Filename),
			Line:   pos.Line,
		})
	}
	return endpoints
}

func endpointArrayLiterals(fset *token.FileSet, root, group string, lit *ast.CompositeLit) []endpoint {
	var endpoints []endpoint
	for i, elt := range lit.Elts {
		method, path, ok := endpointLiteral(elt)
		if !ok {
			continue
		}
		pos := fset.Position(elt.Pos())
		endpoints = append(endpoints, endpoint{
			Group:  group,
			Action: strconv.Itoa(i),
			Method: method,
			Path:   path,
			File:   rel(root, pos.Filename),
			Line:   pos.Line,
		})
	}
	return endpoints
}

func extractRequestStructs(fset *token.FileSet, root string, cfg config) (map[string]requestStruct, error) {
	files, err := expandGlobs(root, cfg.Go.ResponseGlobs)
	if err != nil {
		return nil, err
	}

	ignoredStructs := stringSet(cfg.Go.IgnoreRequestStructs)
	result := map[string]requestStruct{}
	for _, path := range files {
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || ignoredStructs[typeSpec.Name.Name] || !isRequestType(typeSpec.Name.Name, cfg.Go.RequestStructSuffixes) {
					continue
				}
				structType, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
					continue
				}
				rs := requestStruct{
					File: rel(root, path),
					Line: fset.Position(typeSpec.Pos()).Line,
				}
				for _, astField := range structType.Fields.List {
					for _, name := range astField.Names {
						paramName, tags := parameterName(name.Name, astField.Tag, cfg.Go.ParameterTags, cfg.Go.ParameterNameCase)
						rs.Fields = append(rs.Fields, field{
							Name:      name.Name,
							ParamName: paramName,
							Tags:      tags,
						})
					}
				}
				result[typeSpec.Name.Name] = rs
			}
		}
	}

	return result, nil
}

func expandGlobs(root string, patterns []string) ([]string, error) {
	seen := map[string]bool{}
	var files []string
	for _, pattern := range patterns {
		matches, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
		if err != nil {
			return nil, err
		}
		for _, match := range matches {
			if seen[match] {
				continue
			}
			seen[match] = true
			files = append(files, match)
		}
	}
	return files, nil
}

func isEndpointGroup(expr ast.Expr, typeName string) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == typeName
}

func isEndpointArray(expr ast.Expr) bool {
	array, ok := expr.(*ast.ArrayType)
	if !ok {
		return false
	}
	ident, ok := array.Elt.(*ast.Ident)
	return ok && ident.Name == "Endpoint"
}

func endpointLiteral(expr ast.Expr) (string, string, bool) {
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return "", "", false
	}
	var method, path string
	if len(lit.Elts) >= 2 {
		method = exprLabel(lit.Elts[0])
		path = exprLabel(lit.Elts[1])
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		switch key.Name {
		case "Method":
			method = exprLabel(kv.Value)
		case "Path":
			path = exprLabel(kv.Value)
		}
	}
	return method, path, method != "" && path != ""
}

func stringSet(values []string) map[string]bool {
	result := make(map[string]bool, len(values))
	for _, value := range values {
		if value != "" {
			result[value] = true
		}
	}
	return result
}

func isRequestType(name string, suffixes []string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

func parameterName(fieldName string, tag *ast.BasicLit, tagKeys []string, nameCase string) (string, []string) {
	if tag == nil {
		return convertName(fieldName, nameCase), nil
	}
	raw, err := strconv.Unquote(tag.Value)
	if err != nil {
		return convertName(fieldName, nameCase), nil
	}
	var tags []string
	for _, key := range tagKeys {
		value := lookupStructTag(raw, key)
		if value == "" || value == "-" {
			continue
		}
		name := strings.Split(value, ",")[0]
		if name == "" || name == "-" {
			continue
		}
		tags = append(tags, key+":"+name)
		return name, tags
	}
	return convertName(fieldName, nameCase), tags
}

func lookupStructTag(tag, key string) string {
	prefix := key + ":"
	for tag != "" {
		tag = strings.TrimLeft(tag, " ")
		if tag == "" {
			break
		}
		i := strings.Index(tag, ":")
		if i <= 0 {
			break
		}
		name := tag[:i]
		tag = tag[i+1:]
		if !strings.HasPrefix(tag, "\"") {
			break
		}
		value, rest, ok := readQuoted(tag)
		if !ok {
			break
		}
		if name == key || name+":" == prefix {
			return value
		}
		tag = rest
	}
	return ""
}

func readQuoted(input string) (string, string, bool) {
	for i := 1; i < len(input); i++ {
		if input[i] == '"' && input[i-1] != '\\' {
			value, err := strconv.Unquote(input[:i+1])
			if err != nil {
				return "", "", false
			}
			return value, input[i+1:], true
		}
	}
	return "", "", false
}

func lowerCamel(value string) string {
	if value == "" {
		return ""
	}
	runes := []rune(value)
	for i := 0; i < len(runes); i++ {
		if i+1 < len(runes) && unicode.IsUpper(runes[i+1]) && i > 0 {
			break
		}
		runes[i] = unicode.ToLower(runes[i])
		if i+1 == len(runes) || (i+1 < len(runes) && unicode.IsLower(runes[i+1])) {
			break
		}
	}
	return string(runes)
}

func convertName(value, nameCase string) string {
	switch nameCase {
	case "snake_case":
		return snakeCase(value)
	case "lowerCamel", "lower_camel":
		return lowerCamel(value)
	default:
		return lowerCamel(value)
	}
}

func snakeCase(value string) string {
	if value == "" {
		return ""
	}
	var result []rune
	runes := []rune(value)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 {
				prev := runes[i-1]
				nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
				if prev != '_' && (unicode.IsLower(prev) || unicode.IsDigit(prev) || nextLower) {
					result = append(result, '_')
				}
			}
			result = append(result, unicode.ToLower(r))
			continue
		}
		result = append(result, r)
	}
	return string(result)
}
