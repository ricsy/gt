package surfacecli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"

	surface "github.com/ricsy/command-surface-go"
)

// MaxPerPage 表示 Gitee API v5 支持的单页最大条数上限。
const MaxPerPage = 100

// OutputControl 描述结构化输出的字段裁剪与摘要层级选项。
type OutputControl struct {
	Fields  string `json:"fields,omitempty"`
	Full    bool   `json:"full,omitempty"`
	Compact bool   `json:"compact,omitempty"`
}

// DecodeOutputControl 从解析后的 CLIValues 读取 --fields、--full 与 --compact。
func DecodeOutputControl(values surface.CLIValues) OutputControl {
	return OutputControl{
		Fields:  strings.TrimSpace(StringOption(values.Options, "fields")),
		Full:    BoolOption(values.Options, "full"),
		Compact: BoolOption(values.Options, "compact"),
	}
}

// ValidateOutputControl 校验输出裁剪选项合法性，拒绝 --full 与 --compact 互斥组合及空白字段列表。
func ValidateOutputControl(ctrl OutputControl) error {
	if ctrl.Full && ctrl.Compact {
		return fmt.Errorf("--full conflicts with --compact")
	}
	if ctrl.Fields != "" {
		if _, err := ParseFields(ctrl.Fields); err != nil {
			return err
		}
	}
	return nil
}

// ValidateFields 校验 --fields 列表格式，空字符串视为通过。
func ValidateFields(raw string) error {
	if raw == "" {
		return nil
	}
	_, err := ParseFields(raw)
	return err
}

// ValidatePagination 校验 --page 与 --per-page 非负且 --per-page 不超过 MaxPerPage（100）。
func ValidatePagination(page, perPage int) error {
	if page < 0 {
		return fmt.Errorf("--page must be non-negative")
	}
	if perPage < 0 {
		return fmt.Errorf("--per-page must be non-negative")
	}
	if perPage > MaxPerPage {
		return fmt.Errorf("--per-page must not exceed %d", MaxPerPage)
	}
	return nil
}

// ValidateListPagination 校验列表命令的输出控制与分页参数。
func ValidateListPagination(ctrl OutputControl, page, perPage int) error {
	if err := ValidateOutputControl(ctrl); err != nil {
		return err
	}
	return ValidatePagination(page, perPage)
}

// ValidateListPaginationWithLimit 校验包含兼容 --limit 选项的列表命令输出控制与分页参数。
func ValidateListPaginationWithLimit(ctrl OutputControl, page, perPage, limit, defaultPerPage int) error {
	if err := ValidateListPagination(ctrl, page, perPage); err != nil {
		return err
	}
	_, err := ResolvePerPage(perPage, limit, defaultPerPage)
	return err
}

// ResolvePageAndPerPage 将非正页码收敛为 1，并将非正单页条数收敛为 defaultPerPage。
func ResolvePageAndPerPage(page, perPage, defaultPerPage int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = defaultPerPage
	}
	return page, perPage
}

// ResolvePageAndPerPageWithLimit 合并 --per-page 与兼容 --limit，并将非正页码收敛为 1。
func ResolvePageAndPerPageWithLimit(page, perPage, limit, defaultPerPage int) (int, int, error) {
	resolvedPerPage, err := ResolvePerPage(perPage, limit, defaultPerPage)
	if err != nil {
		return 0, 0, err
	}
	if page <= 0 {
		page = 1
	}
	return page, resolvedPerPage, nil
}

// ParseFields 解析逗号分隔的字段名并去重，拒绝空段。
func ParseFields(fieldsCSV string) ([]string, error) {
	trimmed := strings.TrimSpace(fieldsCSV)
	if trimmed == "" {
		return nil, nil
	}
	parts := strings.Split(trimmed, ",")
	seen := make(map[string]struct{}, len(parts))
	fields := make([]string, 0, len(parts))
	for _, raw := range parts {
		name := strings.TrimSpace(raw)
		if name == "" {
			return nil, fmt.Errorf("invalid --fields %q: empty field name", fieldsCSV)
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		fields = append(fields, name)
	}
	return fields, nil
}

// ResolvePerPage 统一收敛 --per-page 与兼容旧 --limit 选项，拒绝负数与超过 MaxPerPage 的上界。
func ResolvePerPage(perPage, limit, defaultPerPage int) (int, error) {
	if perPage < 0 {
		return 0, fmt.Errorf("--per-page must be non-negative")
	}
	if limit < 0 {
		return 0, fmt.Errorf("--limit must be non-negative")
	}
	if perPage > MaxPerPage {
		return 0, fmt.Errorf("--per-page must not exceed %d", MaxPerPage)
	}
	if limit > MaxPerPage {
		return 0, fmt.Errorf("--limit must not exceed %d", MaxPerPage)
	}
	if perPage > 0 && limit > 0 && perPage != limit {
		return 0, fmt.Errorf("--per-page (%d) conflicts with --limit (%d)", perPage, limit)
	}
	if perPage > 0 {
		return perPage, nil
	}
	if limit > 0 {
		return limit, nil
	}
	return defaultPerPage, nil
}

// PageResult 是面向页码分页列表命令的统一结构化输出信封。
type PageResult[T any] struct {
	Items    []T  `json:"items"`
	Count    int  `json:"count"`
	Page     int  `json:"page,omitempty"`
	PerPage  int  `json:"per_page,omitempty"`
	HasMore  bool `json:"has_more"`
	NextPage int  `json:"next_page,omitempty"`
}

// NewPageResult 构造带分页元信息的页码列表信封。
func NewPageResult[T any](items []T, page, perPage int) PageResult[T] {
	if items == nil {
		items = []T{}
	}
	if page <= 0 {
		page = 1
	}
	hasMore := perPage > 0 && len(items) >= perPage
	nextPage := 0
	if hasMore {
		nextPage = page + 1
	}
	return PageResult[T]{
		Items:    items,
		Count:    len(items),
		Page:     page,
		PerPage:  perPage,
		HasMore:  hasMore,
		NextPage: nextPage,
	}
}

// CursorResult 是面向游标分页列表命令的统一结构化输出信封。
type CursorResult[T any] struct {
	Items      []T    `json:"items"`
	Count      int    `json:"count"`
	Limit      int    `json:"limit,omitempty"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

// NewCursorResult 构造带游标元信息的列表信封。
// 仅在调用方提供明确正数 limit 且返回条数达到 limit 时才标记 has_more=true，避免缺省 limit=0 触发无限翻页。
func NewCursorResult[T any](items []T, limit int, nextCursor string) CursorResult[T] {
	if items == nil {
		items = []T{}
	}
	hasMore := limit > 0 && len(items) >= limit && nextCursor != ""
	if !hasMore {
		nextCursor = ""
	}
	return CursorResult[T]{
		Items:      items,
		Count:      len(items),
		Limit:      limit,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}
}

// ProjectedOutput 包装命令的强类型原始结果与可选的结构化裁剪结果：
// RenderText 始终读取原始强类型 Value，--json 与 --format toon 通过 MarshalJSON 输出投影结果。
type ProjectedOutput[T any] struct {
	Value     T
	Projected any
}

// MarshalJSON 在启用字段投影时输出 Projected，否则输出完整 Value。
func (p ProjectedOutput[T]) MarshalJSON() ([]byte, error) {
	if p.Projected != nil {
		return json.Marshal(p.Projected)
	}
	return json.Marshal(p.Value)
}

// WrapProjectedOutput 构造 ProjectedOutput；当 fieldsCSV 非空时自动执行 ProjectFields。
func WrapProjectedOutput[T any](value T, fieldsCSV string) (ProjectedOutput[T], error) {
	if strings.TrimSpace(fieldsCSV) == "" {
		return ProjectedOutput[T]{Value: value}, nil
	}
	projected, err := ProjectFields(value, fieldsCSV)
	if err != nil {
		return ProjectedOutput[T]{}, err
	}
	return ProjectedOutput[T]{
		Value:     value,
		Projected: projected,
	}, nil
}

// orderedField 表示有序 JSON 对象中的单个键值对。
type orderedField struct {
	Key   string
	Value any
}

// orderedObject 保持字段序列化顺序并保留 json.Number 大整数精度，兼容 JSON 与 TOON 表格渲染。
type orderedObject struct {
	fields []orderedField
}

func (o orderedObject) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, field := range o.fields {
		if i > 0 {
			buf.WriteByte(',')
		}
		keyBytes, err := json.Marshal(field.Key)
		if err != nil {
			return nil, err
		}
		valBytes, err := json.Marshal(field.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(keyBytes)
		buf.WriteByte(':')
		buf.Write(valBytes)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// ProjectFields 按 --fields 投影结构化结果：
// - 使用 json.Decoder.UseNumber 保留 >2^53 的整数精度；
// - 通过反射识别结构体 JSON 字段白名单，不因 omitempty 省略而误报字段不存在，并保持行间键集合一致以兼容 TOON 表格模式；
// - 保留分页或列表信封（含 "items" 或带 projection:"items" tag 的切片字段）的顶层键顺序与元信息，仅裁剪列表元素。
func ProjectFields(value any, fieldsCSV string) (any, error) {
	fields, err := ParseFields(fieldsCSV)
	if err != nil || len(fields) == 0 {
		return value, err
	}

	listKey, knownFields := inspectProjectionTarget(value)
	if len(knownFields) > 0 {
		if err := validateRequestedFields(fields, knownFields); err != nil {
			return nil, err
		}
	}

	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize output for field projection: %w", err)
	}
	decoded, err := decodePreservingNumbers(raw)
	if err != nil {
		return nil, fmt.Errorf("failed to decode output for field projection: %w", err)
	}

	switch typed := decoded.(type) {
	case map[string]any:
		envelopeKey := listKey
		if envelopeKey == "" {
			envelopeKey = "items"
		}
		if itemsRaw, hasItems := typed[envelopeKey]; hasItems {
			if itemsSlice, ok := itemsRaw.([]any); ok {
				projectedItems, projErr := projectSlice(itemsSlice, fields, knownFields)
				if projErr != nil {
					return nil, projErr
				}
				return rebuildEnvelope(raw, typed, envelopeKey, projectedItems), nil
			}
		}
		return projectObject(typed, fields, knownFields)
	case []any:
		return projectSlice(typed, fields, knownFields)
	default:
		return nil, fmt.Errorf("--fields is only supported for object or list outputs")
	}
}

func decodePreservingNumbers(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var decoded any
	if err := dec.Decode(&decoded); err != nil {
		return nil, err
	}
	return decoded, nil
}

func rebuildEnvelope(raw []byte, envelope map[string]any, listKey string, projectedItems []any) orderedObject {
	keys := topLevelJSONKeyOrder(raw)
	if len(keys) == 0 {
		for k := range envelope {
			keys = append(keys, k)
		}
		sort.Strings(keys)
	}
	fields := make([]orderedField, 0, len(keys))
	for _, k := range keys {
		if k == listKey {
			fields = append(fields, orderedField{Key: k, Value: projectedItems})
			continue
		}
		fields = append(fields, orderedField{Key: k, Value: envelope[k]})
	}
	return orderedObject{fields: fields}
}

func topLevelJSONKeyOrder(raw []byte) []string {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil
	}
	var keys []string
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil
		}
		keys = append(keys, key)
		var discard json.RawMessage
		if err := dec.Decode(&discard); err != nil {
			return nil
		}
	}
	return keys
}

func projectSlice(items []any, fields []string, knownFields map[string]struct{}) ([]any, error) {
	projected := make([]any, 0, len(items))
	for _, item := range items {
		obj, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("--fields requires object list elements")
		}
		filtered, err := projectObject(obj, fields, knownFields)
		if err != nil {
			return nil, err
		}
		projected = append(projected, filtered)
	}
	return projected, nil
}

func projectObject(obj map[string]any, fields []string, knownFields map[string]struct{}) (orderedObject, error) {
	out := make([]orderedField, 0, len(fields))
	matched := 0
	for _, field := range fields {
		if val, exists := obj[field]; exists {
			out = append(out, orderedField{Key: field, Value: val})
			matched++
			continue
		}
		// 若该字段属于结构体已声明的合法 JSON 字段（仅因 omitempty 在当前行未输出），补 nil 保持 TOON 表格列对齐。
		if _, isKnown := knownFields[field]; isKnown {
			out = append(out, orderedField{Key: field, Value: nil})
			matched++
		}
	}
	if matched == 0 && len(obj) > 0 {
		available := make([]string, 0, len(obj))
		for k := range obj {
			available = append(available, k)
		}
		sort.Strings(available)
		return orderedObject{}, fmt.Errorf("none of the requested --fields (%s) exist on output object; available fields: %s", strings.Join(fields, ","), strings.Join(available, ", "))
	}
	return orderedObject{fields: out}, nil
}

func validateRequestedFields(requested []string, known map[string]struct{}) error {
	var unknown []string
	for _, field := range requested {
		if _, ok := known[field]; !ok {
			unknown = append(unknown, field)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	available := make([]string, 0, len(known))
	for k := range known {
		available = append(available, k)
	}
	sort.Strings(available)
	return fmt.Errorf("unknown --fields (%s); available fields: %s", strings.Join(unknown, ","), strings.Join(available, ", "))
}

// inspectProjectionTarget 反射解析单个对象、切片或列表信封的列表字段名与元素结构体公开 JSON 字段集合。
func inspectProjectionTarget(value any) (string, map[string]struct{}) {
	if value == nil {
		return "", nil
	}
	t := derefType(reflect.TypeOf(value))
	if t == nil {
		return "", nil
	}
	if t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
		elem := derefType(t.Elem())
		if elem != nil && elem.Kind() == reflect.Struct {
			return "", structJSONFields(elem)
		}
		return "", nil
	}
	if t.Kind() == reflect.Struct {
		// 优先识别显式标记 projection:"items" 的列表字段，其次兼容名为 "items" 的分页信封字段。
		var fallbackKey string
		var fallbackElem reflect.Type
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			jsonName := parseJSONFieldName(f)
			if jsonName == "" {
				continue
			}
			ft := derefType(f.Type)
			if ft == nil || (ft.Kind() != reflect.Slice && ft.Kind() != reflect.Array) {
				continue
			}
			elem := derefType(ft.Elem())
			if elem == nil || elem.Kind() != reflect.Struct {
				continue
			}
			if f.Tag.Get("projection") == "items" {
				return jsonName, structJSONFields(elem)
			}
			if jsonName == "items" && fallbackKey == "" {
				fallbackKey = jsonName
				fallbackElem = elem
			}
		}
		if fallbackKey != "" {
			return fallbackKey, structJSONFields(fallbackElem)
		}
		return "", structJSONFields(t)
	}
	return "", nil
}

func derefType(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

func structJSONFields(t reflect.Type) map[string]struct{} {
	fields := make(map[string]struct{})
	collectStructJSONFields(t, fields)
	return fields
}

func collectStructJSONFields(t reflect.Type, out map[string]struct{}) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name := parseJSONFieldName(f)
		if f.Anonymous && tag == "" {
			ft := derefType(f.Type)
			if ft != nil && ft.Kind() == reflect.Struct {
				collectStructJSONFields(ft, out)
				continue
			}
		}
		if name != "" {
			out[name] = struct{}{}
		}
	}
}

func parseJSONFieldName(f reflect.StructField) string {
	tag := f.Tag.Get("json")
	if tag == "-" {
		return ""
	}
	if tag == "" {
		return f.Name
	}
	name, _, _ := strings.Cut(tag, ",")
	if name == "" {
		return f.Name
	}
	return name
}
