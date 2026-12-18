// Package surfacecli 提供 gt 命令声明共享的 CLI 边界辅助函数。
package surfacecli

import (
	"fmt"
	"io"
	"os"
	"time"

	surface "github.com/ricsy/command-surface-go"
)

// BoolOption 返回已解析的布尔选项；类型不匹配时返回 false。
func BoolOption(options map[string]any, name string) bool {
	value, ok := options[name].(bool)
	return ok && value
}

// StringOption 返回已解析的字符串选项；类型不匹配时返回空字符串。
func StringOption(options map[string]any, name string) string {
	value, _ := options[name].(string)
	return value
}

// IntOption 返回已解析的整型选项；类型不匹配时返回 0。
func IntOption(options map[string]any, name string) int {
	value, _ := options[name].(int)
	return value
}

// DurationOption 返回已解析的时长选项；类型不匹配时返回 0。
func DurationOption(options map[string]any, name string) time.Duration {
	value, _ := options[name].(time.Duration)
	return value
}

// StringSliceOption 返回已解析的字符串切片副本。
func StringSliceOption(options map[string]any, name string) []string {
	value, _ := options[name].([]string)
	return append([]string(nil), value...)
}

// Argument 返回首个已解析的位置参数；参数缺失时返回空字符串。
func Argument(values surface.CLIValues, name string) string {
	arguments := values.Arguments[name]
	if len(arguments) == 0 {
		return ""
	}
	return arguments[0]
}

// Provided 返回调用方是否显式传入了指定选项。
func Provided(values surface.CLIValues, name string) bool {
	return values.Provided[name]
}

// YesOption 返回覆盖全局 --yes 开关的领域选项声明。
func YesOption(shorthand, description string) surface.CLIOption {
	return surface.CLIOption{
		Name:          surface.CLIOptionYes,
		Shorthand:     shorthand,
		Description:   description,
		Kind:          surface.CLIValueBool,
		ShadowsGlobal: true,
	}
}

// Metadata 构造命令能力的稳定描述字段。
func Metadata(id, summary, description string) surface.CapabilityMetadata {
	if description == "" {
		description = summary
	}
	return surface.CapabilityMetadata{
		ID:          id,
		Summary:     summary,
		Description: description,
	}
}

// ExecutionStreams 返回命令执行的标准输入输出流，缺省时回退到当前进程标准流。
func ExecutionStreams(executionContext surface.ExecutionContext) (io.Reader, io.Writer, io.Writer) {
	stdin := executionContext.Stdin
	if stdin == nil {
		stdin = os.Stdin
	}
	stdout := executionContext.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := executionContext.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}
	return stdin, stdout, stderr
}

// RenderPlanText 按声明顺序输出计划动作。
func RenderPlanText(preview surface.PlanPreview, context surface.CLITextContext) error {
	for _, action := range preview.Actions {
		if _, err := fmt.Fprintln(context.Writer, action.Summary); err != nil {
			return err
		}
	}
	return nil
}

// EmptyPlan 表示无额外规划状态的轻量执行计划载体。
type EmptyPlan struct{}

// ActionResult 表示携带文本消息或结构化数据的通用命令返回结果。
type ActionResult struct {
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// RenderMessageText 在文本模式下输出 ActionResult.Message。
func RenderMessageText(result ActionResult, context surface.CLITextContext) error {
	if result.Message == "" {
		return nil
	}
	_, err := fmt.Fprint(context.Writer, result.Message)
	return err
}

// MutatingSpec 描述一个支持 dry-run 计划预览的变更命令。
type MutatingSpec[Input, Output any] struct {
	ID             string
	Summary        string
	Description    string
	Path           []string
	Aliases        []string
	Effects        []surface.Effect
	ResolveEffects surface.EffectResolver[Input]
	Arguments      []surface.CLIArgument
	Options        []surface.CLIOption
	Decode         surface.CLIDecoder[Input]
	ResolveInput   surface.CLIInputResolver[Input]
	Validate       surface.ValidationFunc[Input]
	PlanSummary    func(Input) string
	Execute        func(Input, surface.ExecutionContext) (Output, error)
	RenderText     surface.CLITextRenderer[Output]
}

// DefineMutatingCommand 构造带无副作用 dry-run 计划预览的变更命令，默认无需交互确认以保持既有 CLI 非交互行为。
func DefineMutatingCommand[Input, Output any](spec MutatingSpec[Input, Output]) surface.PlannedCommand[Input, EmptyPlan, Output] {
	effects := spec.Effects
	if len(effects) == 0 {
		effects = []surface.Effect{surface.EffectExecute}
	}
	return surface.DefinePlannedCommand(
		surface.Command[Input, Output]{
			CapabilityMetadata: Metadata(spec.ID, spec.Summary, spec.Description),
			Effects:            append([]surface.Effect(nil), effects...),
			ResolveEffects:     spec.ResolveEffects,
			Confirmation:       surface.ConfirmationNone,
			CLIPath:            append([]string(nil), spec.Path...),
			Aliases:            append([]string(nil), spec.Aliases...),
			Exposure:           surface.Exposure{Library: true, CLI: true},
			ValidateInput:      spec.Validate,
			CLI: &surface.CLIContract[Input, Output]{
				Arguments:      spec.Arguments,
				Options:        spec.Options,
				Decode:         spec.Decode,
				ResolveInput:   spec.ResolveInput,
				RenderText:     spec.RenderText,
				RenderPlanText: RenderPlanText,
			},
		},
		func(input Input, _ surface.ExecutionContext) (surface.PlanDocument[EmptyPlan], error) {
			summary := spec.Summary
			if spec.PlanSummary != nil {
				if custom := spec.PlanSummary(input); custom != "" {
					summary = custom
				}
			}
			return surface.PlanDocument[EmptyPlan]{
				SchemaVersion: surface.CurrentPlanSchemaVersion,
				Actions:       []surface.PlanAction{{Summary: summary}},
				Plan:          EmptyPlan{},
			}, nil
		},
		func(_ surface.PlanDocument[EmptyPlan], input Input, executionContext surface.ExecutionContext) (Output, error) {
			return spec.Execute(input, executionContext)
		},
	)
}

// ReadSpec 描述一个只读命令（本地只读或远端只读）。
type ReadSpec[Input, Output any] struct {
	ID          string
	Summary     string
	Description string
	Path        []string
	Aliases     []string
	Effects     []surface.Effect
	Arguments   []surface.CLIArgument
	Options     []surface.CLIOption
	Decode      surface.CLIDecoder[Input]
	Validate    surface.ValidationFunc[Input]
	Handler     surface.CommandHandler[Input, Output]
	RenderText  surface.CLITextRenderer[Output]
}

// DefineReadCommand 构造同时暴露给 Library 与 CLI 的只读命令。
func DefineReadCommand[Input, Output any](spec ReadSpec[Input, Output]) surface.Command[Input, Output] {
	effects := spec.Effects
	if len(effects) == 0 {
		effects = []surface.Effect{surface.EffectExternalRead}
	}
	return surface.DefineCommand(surface.Command[Input, Output]{
		CapabilityMetadata: Metadata(spec.ID, spec.Summary, spec.Description),
		Effects:            append([]surface.Effect(nil), effects...),
		CLIPath:            append([]string(nil), spec.Path...),
		Aliases:            append([]string(nil), spec.Aliases...),
		Exposure:           surface.Exposure{Library: true, CLI: true},
		ValidateInput:      spec.Validate,
		CLI: &surface.CLIContract[Input, Output]{
			Arguments:  spec.Arguments,
			Options:    spec.Options,
			Decode:     spec.Decode,
			RenderText: spec.RenderText,
		},
		Handler: spec.Handler,
	})
}
