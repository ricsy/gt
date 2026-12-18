package surfacecli

import (
	"fmt"
	"strconv"

	surface "github.com/ricsy/command-surface-go"
)

// StringOptionDef 返回带默认描述的字符串选项声明。
func StringOptionDef(name, description, fallback string) surface.CLIOption {
	if description == "" {
		description = fallback
	}
	return surface.CLIOption{
		Name:        name,
		Description: description,
		Kind:        surface.CLIValueString,
	}
}

// OwnerRepoOptions 返回可选的 --repo (-r) 与 --owner (-o) 选项组合。
// 同时支持 --repo owner/repo、-o <owner> -r <repo> 及缺省自动解析（GT_REPO -> git origin -> default_repo）。
func OwnerRepoOptions() []surface.CLIOption {
	return []surface.CLIOption{
		{Name: "repo", Shorthand: "r", Description: "Repository (owner/repo, or repo name with --owner)", Kind: surface.CLIValueString},
		{Name: "owner", Shorthand: "o", Description: "Owner name (optional when --repo uses owner/repo)", Kind: surface.CLIValueString},
	}
}

// FieldsOption 返回单 --fields 裁剪选项声明（供无需摘要切换的列表命令复用）。
func FieldsOption() surface.CLIOption {
	return surface.CLIOption{
		Name:        "fields",
		Description: "Comma-separated JSON fields to keep in structured output",
		Kind:        surface.CLIValueString,
	}
}

// OutputProjectionOptions 返回面向结构化输出 Token 控制的 --fields、--full 与 --compact 选项组合。
func OutputProjectionOptions() []surface.CLIOption {
	return []surface.CLIOption{
		FieldsOption(),
		{Name: "full", Description: "Return full upstream entity fields instead of compact summary", Kind: surface.CLIValueBool},
		{Name: "compact", Description: "Omit optional descriptions and URLs for minimal token output", Kind: surface.CLIValueBool},
	}
}

// RepoOption 返回可选的 --repo (owner/repo) 选项声明。
func RepoOption(description string) surface.CLIOption {
	return StringOptionDef("repo", description, "Repository (owner/repo)")
}

// PerPageOption 返回标准的 --per-page 选项声明。
func PerPageOption() surface.CLIOption {
	return surface.CLIOption{Name: "per-page", Description: "Items per page (max 100)", Kind: surface.CLIValueInt}
}

// PaginationOptions 返回标准的 --page 与 --per-page 分页选项组合。
func PaginationOptions() []surface.CLIOption {
	return []surface.CLIOption{
		{Name: "page", Description: "Page number", Kind: surface.CLIValueInt},
		PerPageOption(),
	}
}

// CursorPaginationOptions 返回面向游标分页端点的 --prev-id 与 --per-page 选项组合。
func CursorPaginationOptions(prevIDDescription string) []surface.CLIOption {
	desc := prevIDDescription
	if desc == "" {
		desc = "Cursor ID of the last item from the previous page"
	}
	return []surface.CLIOption{
		{Name: "prev-id", Description: desc, Kind: surface.CLIValueInt},
		PerPageOption(),
	}
}

// HostOption 返回用于认证命令的 --host 选项声明。
func HostOption(description string) surface.CLIOption {
	desc := description
	if desc == "" {
		desc = "Host (default: gitee.com)"
	}
	return surface.CLIOption{Name: "host", Description: desc, Kind: surface.CLIValueString}
}

// RequiredArgument 返回单个必填位置参数声明。
func RequiredArgument(name, description string) surface.CLIArgument {
	return surface.CLIArgument{
		Name:        name,
		Description: description,
		Required:    true,
	}
}

// RequiredArguments 返回仅含单个必填位置参数的切片。
func RequiredArguments(name, description string) []surface.CLIArgument {
	return []surface.CLIArgument{RequiredArgument(name, description)}
}

// ParseInt64Arg 将字符串位置参数解析为 64 位整数。
func ParseInt64Arg(raw, label string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", label, err)
	}
	return id, nil
}
