// 由 repo-kit 生成；运行 rpk lint apply --yes 可更新。
// Template SHA256: 51cdb49d3cf1
// 这是生成项目的 Go lint runner 源码。
/* agentlint-disable */
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
)

const capabilitiesJSON = "{\"go\":{\"targets\":[{\"command\":\"golangci-lint\",\"args\":[\"fmt\"]},{\"command\":\"golangci-lint\",\"args\":[\"run\"]}]}}"

// builtinChecks 是随 runner 发布、无需外部工具的检查，按能力 id 在外部命令之前执行。
var builtinChecks = map[string][]func(root string) ([]string, error){
	"go": {findPackageNameStutters},
}

type target struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

type capability struct {
	Targets []target `json:"targets"`
}

func main() {
	var capabilities map[string]capability
	if err := json.Unmarshal([]byte(capabilitiesJSON), &capabilities); err != nil {
		fail(err)
	}
	id := ""
	if len(os.Args) > 1 {
		id = os.Args[1]
	}
	definition, ok := capabilities[id]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown lint capability: %s\n", id)
		os.Exit(2)
	}
	if !hasGoFiles(".") {
		fmt.Printf("[lint:%s] No matching files.\n", id)
		return
	}
	if _, err := os.Stat("go.mod"); err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("[lint:%s] No Go module found.\n", id)
			return
		}
		fail(err)
	}
	for _, check := range builtinChecks[id] {
		findings, err := check(".")
		if err != nil {
			fail(err)
		}
		for _, finding := range findings {
			fmt.Fprintln(os.Stderr, finding)
		}
		if len(findings) > 0 {
			os.Exit(1)
		}
	}
	for _, target := range definition.Targets {
		// #nosec G204 -- commands are embedded from repo-kit's validated capability catalog.
		command := exec.Command(target.Command, target.Args...)
		command.Stdin = os.Stdin
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			fail(err)
		}
	}
}

func hasGoFiles(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || found {
			return err
		}
		if entry.IsDir() && (entry.Name() == ".git" || entry.Name() == "vendor") {
			return filepath.SkipDir
		}
		found = filepath.Ext(path) == ".go"
		return nil
	})
	return found
}

// findPackageNameStutters 报告以包名开头的导出名（如 translate.TranslateCmd），调用方会把包名写两遍。
// revive 的 exported 规则只检查类型和函数，且常因注释要求被整体关闭，这里补上变量与常量。
// 跳过测试文件、生成文件、main 包，以及 vendor、testdata 和以点开头的目录。
func findPackageNameStutters(root string) ([]string, error) {
	var findings []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			name := entry.Name()
			if path != root && (strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fileSet := token.NewFileSet()
		file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		if file.Name.Name == "main" || ast.IsGenerated(file) {
			return nil
		}
		report := func(name *ast.Ident) {
			if name.IsExported() && stuttersWith(file.Name.Name, name.Name) {
				position := fileSet.Position(name.Pos())
				findings = append(findings, fmt.Sprintf("%s:%d:%d: exported name %s starts with package name %s", filepath.ToSlash(path), position.Line, position.Column, name.Name, file.Name.Name))
			}
		}
		for _, declaration := range file.Decls {
			switch typed := declaration.(type) {
			case *ast.FuncDecl:
				if typed.Recv == nil {
					report(typed.Name)
				}
			case *ast.GenDecl:
				for _, spec := range typed.Specs {
					switch typedSpec := spec.(type) {
					case *ast.TypeSpec:
						report(typedSpec.Name)
					case *ast.ValueSpec:
						for _, name := range typedSpec.Names {
							report(name)
						}
					}
				}
			}
		}
		return nil
	})
	return findings, err
}

// stuttersWith 要求包名之后紧跟大写字母：TranslatorType 与 translate 不算重复，Read 与 read 同名也不算。
func stuttersWith(packageName, name string) bool {
	runes := []rune(name)
	prefix := []rune(packageName)
	return len(runes) > len(prefix) && strings.EqualFold(string(runes[:len(prefix)]), packageName) && unicode.IsUpper(runes[len(prefix)])
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
