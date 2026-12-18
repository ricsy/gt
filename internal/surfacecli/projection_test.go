package surfacecli

import (
	"encoding/json"
	"strings"
	"testing"
)

type sampleSummary struct {
	ID       int64  `json:"id"`
	Number   int    `json:"number"`
	Title    string `json:"title"`
	Assignee string `json:"assignee,omitempty"`
	HTMLURL  string `json:"html_url,omitempty"`
}

func TestOutputControlAndFieldProjection(t *testing.T) {
	if err := ValidateOutputControl(OutputControl{Full: true, Compact: true}); err == nil {
		t.Fatal("expected error when both --full and --compact are set")
	}
	if err := ValidateOutputControl(OutputControl{Fields: "id, ,title"}); err == nil {
		t.Fatal("expected error for empty segment in --fields")
	}
	if err := ValidatePagination(-1, 10); err == nil {
		t.Fatal("expected error for negative --page")
	}
	if err := ValidatePagination(1, -1); err == nil {
		t.Fatal("expected error for negative --per-page")
	}
	if err := ValidatePagination(1, MaxPerPage+1); err == nil {
		t.Fatal("expected error for --per-page > 100")
	}

	const largeID int64 = 9007199254740993 // 2^53 + 1，验证不因 float64 精度丢失
	page := NewPageResult([]sampleSummary{
		{ID: largeID, Number: 1, Title: "First", HTMLURL: "https://gitee.com/gitee/demo/pulls/1"},
		{ID: 2, Number: 2, Title: "Second", Assignee: "alice"},
	}, 2, 2)
	if !page.HasMore || page.NextPage != 3 || page.Count != 2 {
		t.Fatalf("NewPageResult = %+v, want HasMore=true NextPage=3 Count=2", page)
	}

	// omitempty 合法字段（assignee）在首行缺值时不报错，且保留 >2^53 整数精度与请求顺序。
	projected, err := ProjectFields(page, "title,id,assignee")
	if err != nil {
		t.Fatalf("ProjectFields(page with omitempty) error = %v", err)
	}
	raw, err := json.Marshal(projected)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	text := string(raw)
	if strings.Contains(text, "html_url") {
		t.Fatalf("unexpected unrequested field in JSON: %s", text)
	}
	if !strings.Contains(text, `"id":9007199254740993`) {
		t.Fatalf("large int64 precision lost in projected JSON: %s", text)
	}
	if !strings.Contains(text, `{"title":"First","id":9007199254740993,"assignee":null}`) {
		t.Fatalf("expected deterministic field order with omitempty null fill: %s", text)
	}
	if !strings.Contains(text, `"next_page":3`) {
		t.Fatalf("expected pagination metadata preserved: %s", text)
	}

	// 空列表也要基于结构体 schema 校验未知字段名。
	emptyPage := NewPageResult([]sampleSummary{}, 1, 10)
	if _, err := ProjectFields(emptyPage, "no_such_field"); err == nil || !strings.Contains(err.Error(), "available fields:") {
		t.Fatalf("expected unknown fields error even on empty typed list, got: %v", err)
	}
	if _, err := ProjectFields(emptyPage, "assignee"); err != nil {
		t.Fatalf("expected valid omitempty field on empty list to pass, got: %v", err)
	}

	// ProjectedOutput 保留原始 Value 供 RenderText，同时 JSON 序列化输出 Projected。
	wrapped, err := WrapProjectedOutput(page, "number,title")
	if err != nil {
		t.Fatalf("WrapProjectedOutput() error = %v", err)
	}
	if len(wrapped.Value.Items) != 2 || wrapped.Value.Items[0].Title != "First" {
		t.Fatalf("ProjectedOutput.Value altered: %+v", wrapped.Value)
	}
	wrappedJSON, err := json.Marshal(wrapped)
	if err != nil {
		t.Fatalf("json.Marshal(wrapped) error = %v", err)
	}
	if strings.Contains(string(wrappedJSON), "html_url") || !strings.Contains(string(wrappedJSON), `{"number":1,"title":"First"}`) {
		t.Fatalf("unexpected wrapped JSON: %s", string(wrappedJSON))
	}

	cursor := NewCursorResult([]sampleSummary{{ID: 101, Number: 1, Title: "A"}}, 1, "101")
	if !cursor.HasMore || cursor.NextCursor != "101" {
		t.Fatalf("NewCursorResult = %+v, want HasMore=true NextCursor=101", cursor)
	}
	cursorZeroLimit := NewCursorResult([]sampleSummary{{ID: 101, Number: 1, Title: "A"}}, 0, "101")
	if cursorZeroLimit.HasMore || cursorZeroLimit.NextCursor != "" {
		t.Fatalf("NewCursorResult(limit=0) = %+v, want HasMore=false NextCursor=\"\"", cursorZeroLimit)
	}
	cursorEnd := NewCursorResult([]sampleSummary{{ID: 101, Number: 1, Title: "A"}}, 10, "101")
	if cursorEnd.HasMore || cursorEnd.NextCursor != "" {
		t.Fatalf("NewCursorResult(end) = %+v, want HasMore=false NextCursor=\"\"", cursorEnd)
	}

	if got, err := ResolvePerPage(20, 0, 10); err != nil || got != 20 {
		t.Fatalf("ResolvePerPage(20,0,10) = (%d, %v)", got, err)
	}
	if _, err := ResolvePerPage(20, 10, 10); err == nil {
		t.Fatal("expected conflict error when --per-page and --limit differ")
	}
	if _, err := ResolvePerPage(MaxPerPage+1, 0, 10); err == nil {
		t.Fatal("expected error when --per-page exceeds 100")
	}

	// 验证自定义列表信封（projection:"items" tag）保留外层键顺序、裁剪元素并校验空列表未知字段。
	type customEnvelope struct {
		TotalCount int64           `json:"total_count"`
		List       []sampleSummary `json:"list" projection:"items"`
	}
	envWrapped, err := WrapProjectedOutput(customEnvelope{
		TotalCount: 2,
		List: []sampleSummary{
			{ID: largeID, Number: 1, Title: "First", HTMLURL: "https://gitee.com/gitee/demo/1"},
			{ID: 2, Number: 2, Title: "Second", Assignee: "alice"},
		},
	}, "number,assignee")
	if err != nil {
		t.Fatalf("WrapProjectedOutput(customEnvelope) error = %v", err)
	}
	envRaw, err := json.Marshal(envWrapped)
	if err != nil {
		t.Fatalf("json.Marshal(customEnvelope) error = %v", err)
	}
	wantEnv := `{"total_count":2,"list":[{"number":1,"assignee":null},{"number":2,"assignee":"alice"}]}`
	if string(envRaw) != wantEnv {
		t.Fatalf("customEnvelope JSON = %s, want %s", string(envRaw), wantEnv)
	}
	if _, err := WrapProjectedOutput(customEnvelope{List: []sampleSummary{}}, "no_such_field"); err == nil || !strings.Contains(err.Error(), "available fields:") {
		t.Fatalf("expected unknown fields error on empty customEnvelope, got: %v", err)
	}
}
