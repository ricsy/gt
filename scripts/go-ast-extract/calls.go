package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type endpointRef struct {
	Method string
	Path   string
}

type callBindingSpec struct {
	Refs       []endpointRef
	BodyStruct string
	UsesQuery  bool
}

func extractAPICallsAndBindings(
	fset *token.FileSet,
	root string,
	cfg config,
	endpoints []endpoint,
	requestStructs map[string]requestStruct,
) ([]endpoint, []directCall, []endpointBinding, error) {
	typeAliases, err := collectResponseTypeAliases(fset, root, cfg)
	if err != nil {
		return nil, nil, nil, err
	}

	files, err := expandGlobs(root, cfg.Go.APIGlobs)
	if err != nil {
		return nil, nil, nil, err
	}

	endpointByName := endpointIndex(endpoints)
	ignored := ignoredFiles(cfg.Go.IgnoreDirectCallFiles)
	parsedFiles := make([]*ast.File, 0, len(files))
	filePaths := make([]string, 0, len(files))

	for _, path := range files {
		relative := rel(root, path)
		if strings.HasSuffix(path, "_test.go") || ignored[relative] {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, nil, nil, err
		}
		collectTypeAliases(file, typeAliases)
		parsedFiles = append(parsedFiles, file)
		filePaths = append(filePaths, relative)
	}

	var directEndpoints []endpoint
	var calls []directCall
	var bindings []endpointBinding

	for idx, file := range parsedFiles {
		relative := filePaths[idx]
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}

			paramStructNames, localTypes := collectFunctionRequestStructParams(fn, typeAliases, requestStructs)
			env := map[string][]endpointRef{}
			boundOrder := []endpointRef{}
			boundStructs := map[string]map[string]bool{}

			addBinding := func(refs []endpointRef, structs []string) {
				if len(refs) == 0 || len(structs) == 0 {
					return
				}
				for _, ref := range refs {
					if ref.Path == "" {
						continue
					}
					key := ref.Method + " " + ref.Path
					if _, exists := boundStructs[key]; !exists {
						boundStructs[key] = map[string]bool{}
						boundOrder = append(boundOrder, ref)
					}
					for _, name := range structs {
						boundStructs[key][name] = true
					}
				}
			}

			ast.Inspect(fn.Body, func(node ast.Node) bool {
				switch value := node.(type) {
				case *ast.AssignStmt:
					recordAssignments(env, value.Lhs, value.Rhs, endpointByName)
					recordLocalStructTypes(localTypes, value.Lhs, value.Rhs, nil, typeAliases, requestStructs)
				case *ast.ValueSpec:
					lhs := identsToExprs(value.Names)
					recordAssignments(env, lhs, value.Values, endpointByName)
					recordLocalStructTypes(localTypes, lhs, value.Values, value.Type, typeAliases, requestStructs)
				case *ast.CallExpr:
					beforeLen := len(directEndpoints)
					directBody := extractDirectCall(fset, root, cfg, value, env, endpointByName, localTypes, typeAliases, requestStructs, &directEndpoints, &calls)
					if len(directEndpoints) > beforeLen {
						refs := make([]endpointRef, 0, len(directEndpoints)-beforeLen)
						for _, added := range directEndpoints[beforeLen:] {
							refs = append(refs, endpointRef{Method: added.Method, Path: added.Path})
						}
						addBinding(refs, mergeCallStructs(directBody, true, paramStructNames))
					}
					if spec, ok := extractEndpointHelperCall(value, env, endpointByName, localTypes, typeAliases, requestStructs); ok {
						addBinding(spec.Refs, mergeCallStructs(spec.BodyStruct, spec.UsesQuery, paramStructNames))
					}
				}
				return true
			})

			pos := fset.Position(fn.Pos())
			for _, ref := range boundOrder {
				key := ref.Method + " " + ref.Path
				structs := sortedKeys(boundStructs[key])
				if len(structs) == 0 {
					continue
				}
				bindings = append(bindings, endpointBinding{
					Method:         ref.Method,
					Path:           ref.Path,
					Function:       fn.Name.Name,
					File:           relative,
					Line:           pos.Line,
					RequestStructs: structs,
				})
			}
		}
	}

	return directEndpoints, calls, bindings, nil
}

func collectResponseTypeAliases(fset *token.FileSet, root string, cfg config) (map[string]string, error) {
	aliases := map[string]string{}
	files, err := expandGlobs(root, cfg.Go.ResponseGlobs)
	if err != nil {
		return nil, err
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, err
		}
		collectTypeAliases(file, aliases)
	}
	return aliases, nil
}

func collectTypeAliases(file *ast.File, aliases map[string]string) {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			target := resolveTypeName(typeSpec.Type)
			if target == "" || target == typeSpec.Name.Name {
				continue
			}
			aliases[typeSpec.Name.Name] = target
		}
	}
}

func collectFunctionRequestStructParams(
	fn *ast.FuncDecl,
	aliases map[string]string,
	requestStructs map[string]requestStruct,
) ([]string, map[string]string) {
	localTypes := map[string]string{}
	if fn.Type.Params == nil {
		return nil, localTypes
	}
	seen := map[string]bool{}
	var result []string
	for _, param := range fn.Type.Params.List {
		resolved := resolveRequestStructName(resolveTypeName(param.Type), aliases, requestStructs)
		if resolved == "" {
			continue
		}
		for _, ident := range param.Names {
			localTypes[ident.Name] = resolved
		}
		if !seen[resolved] {
			seen[resolved] = true
			result = append(result, resolved)
		}
	}
	sort.Strings(result)
	return result, localTypes
}

func recordLocalStructTypes(
	localTypes map[string]string,
	lhs, rhs []ast.Expr,
	declaredType ast.Expr,
	aliases map[string]string,
	requestStructs map[string]requestStruct,
) {
	declaredResolved := resolveRequestStructName(resolveTypeName(declaredType), aliases, requestStructs)
	for i, left := range lhs {
		ident, ok := left.(*ast.Ident)
		if !ok || ident.Name == "_" {
			continue
		}
		resolved := declaredResolved
		if resolved == "" && i < len(rhs) {
			resolved = resolveExprRequestStruct(rhs[i], localTypes, aliases, requestStructs)
		}
		if resolved != "" {
			localTypes[ident.Name] = resolved
		}
	}
}

func resolveExprRequestStruct(
	expr ast.Expr,
	localTypes map[string]string,
	aliases map[string]string,
	requestStructs map[string]requestStruct,
) string {
	switch value := expr.(type) {
	case *ast.UnaryExpr:
		return resolveExprRequestStruct(value.X, localTypes, aliases, requestStructs)
	case *ast.ParenExpr:
		return resolveExprRequestStruct(value.X, localTypes, aliases, requestStructs)
	case *ast.CompositeLit:
		return resolveRequestStructName(resolveTypeName(value.Type), aliases, requestStructs)
	case *ast.Ident:
		return localTypes[value.Name]
	case *ast.CallExpr:
		if ident, ok := value.Fun.(*ast.Ident); ok && ident.Name == "new" && len(value.Args) == 1 {
			return resolveRequestStructName(resolveTypeName(value.Args[0]), aliases, requestStructs)
		}
		return ""
	default:
		return ""
	}
}

func resolveRequestStructName(
	name string,
	aliases map[string]string,
	requestStructs map[string]requestStruct,
) string {
	visited := map[string]bool{}
	for name != "" && !visited[name] {
		if _, exists := requestStructs[name]; exists {
			return name
		}
		visited[name] = true
		next, ok := aliases[name]
		if !ok || next == name {
			break
		}
		name = next
	}
	return ""
}

func mergeCallStructs(bodyStruct string, usesQuery bool, paramStructNames []string) []string {
	if bodyStruct != "" && !usesQuery {
		return []string{bodyStruct}
	}
	seen := map[string]bool{}
	if bodyStruct != "" {
		seen[bodyStruct] = true
	}
	for _, name := range paramStructNames {
		seen[name] = true
	}
	return sortedKeys(seen)
}

func sortedKeys(values map[string]bool) []string {
	if len(values) == 0 {
		return nil
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func resolveTypeName(expr ast.Expr) string {
	switch value := expr.(type) {
	case *ast.StarExpr:
		return resolveTypeName(value.X)
	case *ast.Ident:
		return value.Name
	case *ast.SelectorExpr:
		return value.Sel.Name
	default:
		return ""
	}
}

func extractEndpointHelperCall(
	call *ast.CallExpr,
	env map[string][]endpointRef,
	endpointByName map[string]endpointRef,
	localTypes map[string]string,
	aliases map[string]string,
	requestStructs map[string]requestStruct,
) (callBindingSpec, bool) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return callBindingSpec{}, false
	}
	var epIdx, bodyIdx int
	var usesQuery bool
	switch selector.Sel.Name {
	case "DoFromEndpoint", "listUsersByEndpoint":
		epIdx, bodyIdx, usesQuery = 0, 2, false
	case "DoFromEndpointContext":
		epIdx, bodyIdx, usesQuery = 1, 3, false
	case "doFromEndpointWithQuery":
		epIdx, bodyIdx, usesQuery = 0, 3, true
	case "doFromEndpointContextWithQuery":
		epIdx, bodyIdx, usesQuery = 1, 4, true
	default:
		return callBindingSpec{}, false
	}
	if len(call.Args) <= epIdx {
		return callBindingSpec{}, false
	}
	refs := resolveEndpointRefs(call.Args[epIdx], env, endpointByName)
	if len(refs) == 0 {
		return callBindingSpec{}, false
	}
	bodyStruct := ""
	if len(call.Args) > bodyIdx {
		bodyStruct = resolveExprRequestStruct(call.Args[bodyIdx], localTypes, aliases, requestStructs)
	}
	return callBindingSpec{
		Refs:       refs,
		BodyStruct: bodyStruct,
		UsesQuery:  usesQuery,
	}, true
}

func endpointIndex(endpoints []endpoint) map[string]endpointRef {
	result := map[string]endpointRef{}
	for _, ep := range endpoints {
		result[ep.Group+"."+ep.Action] = endpointRef{
			Method: ep.Method,
			Path:   ep.Path,
		}
	}
	return result
}

func extractDirectCall(
	fset *token.FileSet,
	root string,
	cfg config,
	call *ast.CallExpr,
	env map[string][]endpointRef,
	endpointByName map[string]endpointRef,
	localTypes map[string]string,
	aliases map[string]string,
	requestStructs map[string]requestStruct,
	directEndpoints *[]endpoint,
	calls *[]directCall,
) string {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != cfg.Go.DirectCallMethod {
		return ""
	}

	pos := fset.Position(call.Pos())
	method := ""
	if len(call.Args) > 0 {
		method = exprLabel(call.Args[0])
	}
	var refs []endpointRef
	if len(call.Args) > 1 {
		refs = resolveEndpointRefs(call.Args[1], env, endpointByName)
	}
	bodyStruct := ""
	if len(call.Args) > 2 {
		bodyStruct = resolveExprRequestStruct(call.Args[2], localTypes, aliases, requestStructs)
	}
	if len(refs) > 0 && method != "" {
		for _, ref := range refs {
			*directEndpoints = append(*directEndpoints, endpoint{
				Group:  "DirectCall",
				Action: rel(root, pos.Filename) + ":" + strconv.Itoa(pos.Line),
				Method: method,
				Path:   ref.Path,
				File:   rel(root, pos.Filename),
				Line:   pos.Line,
			})
		}
		return bodyStruct
	}

	dc := directCall{File: rel(root, pos.Filename), Line: pos.Line, Method: method}
	if len(call.Args) > 1 {
		dc.Path = exprLabel(call.Args[1])
	}
	*calls = append(*calls, dc)
	return ""
}

func identsToExprs(idents []*ast.Ident) []ast.Expr {
	result := make([]ast.Expr, 0, len(idents))
	for _, ident := range idents {
		result = append(result, ident)
	}
	return result
}

func recordAssignments(env map[string][]endpointRef, lhs, rhs []ast.Expr, endpointByName map[string]endpointRef) {
	for i, left := range lhs {
		if i >= len(rhs) {
			continue
		}
		ident, ok := left.(*ast.Ident)
		if !ok {
			continue
		}
		refs := resolveEndpointRefs(rhs[i], env, endpointByName)
		if len(refs) == 0 {
			continue
		}
		env[ident.Name] = appendEndpointRefs(env[ident.Name], refs...)
	}
}

func resolveEndpointRefs(expr ast.Expr, env map[string][]endpointRef, endpointByName map[string]endpointRef) []endpointRef {
	switch value := expr.(type) {
	case *ast.Ident:
		return env[value.Name]
	case *ast.SelectorExpr:
		if value.Sel.Name == "Path" {
			return resolveEndpointRefs(value.X, env, endpointByName)
		}
		key := exprLabel(value)
		if ref, ok := endpointByName[key]; ok {
			return []endpointRef{ref}
		}
	case *ast.CallExpr:
		selector, ok := value.Fun.(*ast.SelectorExpr)
		if ok && selector.Sel.Name == "Build" {
			return resolveEndpointRefs(selector.X, env, endpointByName)
		}
	case *ast.BinaryExpr:
		if value.Op != token.ADD {
			return nil
		}
		return appendEndpointRefs(
			resolveEndpointRefs(value.X, env, endpointByName),
			resolveEndpointRefs(value.Y, env, endpointByName)...,
		)
	}
	return nil
}

func appendEndpointRefs(existing []endpointRef, refs ...endpointRef) []endpointRef {
	seen := map[string]bool{}
	for _, ref := range existing {
		seen[ref.Method+" "+ref.Path] = true
	}
	result := append([]endpointRef{}, existing...)
	for _, ref := range refs {
		if ref.Path == "" {
			continue
		}
		key := ref.Method + " " + ref.Path
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, ref)
	}
	return result
}

func ignoredFiles(paths []string) map[string]bool {
	result := map[string]bool{}
	for _, path := range paths {
		result[filepath.ToSlash(path)] = true
	}
	return result
}

func exprLabel(expr ast.Expr) string {
	switch value := expr.(type) {
	case *ast.BasicLit:
		if value.Kind == token.STRING {
			unquoted, err := strconv.Unquote(value.Value)
			if err == nil {
				return unquoted
			}
		}
		return value.Value
	case *ast.Ident:
		return value.Name
	case *ast.SelectorExpr:
		return exprLabel(value.X) + "." + value.Sel.Name
	case *ast.BinaryExpr:
		return exprLabel(value.X) + value.Op.String() + exprLabel(value.Y)
	default:
		return ""
	}
}
