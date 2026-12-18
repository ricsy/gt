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

// OwnerRepoOptions 返回必填的 --repo (-r) 与 --owner (-o) 选项组合。
func OwnerRepoOptions() []surface.CLIOption {
	return []surface.CLIOption{
		{Name: "repo", Shorthand: "r", Description: "Repository name (required)", Kind: surface.CLIValueString, Required: true},
		{Name: "owner", Shorthand: "o", Description: "Owner name (required)", Kind: surface.CLIValueString, Required: true},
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
