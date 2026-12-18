package response

import (
	"encoding/json"
	"testing"
)

func TestLanguagesUnmarshalJSON(t *testing.T) {
	t.Run("object_map [tc-004-1]", func(t *testing.T) {
		payload := []byte(`{"languages":{"Go":1200,"TypeScript":340}}`)

		var languages Languages
		if err := json.Unmarshal(payload, &languages); err != nil {
			t.Fatalf("json.Unmarshal(languages) returned error: %v", err)
		}
		if len(languages.Languages) != 2 {
			t.Fatalf("len(languages.Languages) = %d, want 2", len(languages.Languages))
		}
		if languages.Languages["Go"] != 1200 || languages.Languages["TypeScript"] != 340 {
			t.Fatalf("unexpected languages map: %+v", languages.Languages)
		}
	})

	t.Run("empty_array_fallback [tc-004-3]", func(t *testing.T) {
		payload := []byte(`{"languages":[]}`)

		var languages Languages
		if err := json.Unmarshal(payload, &languages); err != nil {
			t.Fatalf("json.Unmarshal(languages) returned error: %v", err)
		}
		if languages.Languages == nil || len(languages.Languages) != 0 {
			t.Fatalf("expected non-nil empty map, got %#v", languages.Languages)
		}
	})

	t.Run("null_value_fallback [tc-004-3]", func(t *testing.T) {
		payload := []byte(`{"languages":null}`)

		var languages Languages
		if err := json.Unmarshal(payload, &languages); err != nil {
			t.Fatalf("json.Unmarshal(languages) returned error: %v", err)
		}
		if languages.Languages == nil || len(languages.Languages) != 0 {
			t.Fatalf("expected non-nil empty map, got %#v", languages.Languages)
		}
	})

	t.Run("invalid_json_returns_error [tc-004-2]", func(t *testing.T) {
		cases := []struct {
			name    string
			payload []byte
		}{
			{name: "string_value", payload: []byte(`{"languages":"Go"}`)},
			{name: "number_value", payload: []byte(`{"languages":42}`)},
			{name: "malformed_json", payload: []byte(`{"languages":`)},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var languages Languages
				if err := json.Unmarshal(tc.payload, &languages); err == nil {
					t.Fatalf("expected error for payload %s, got nil (%+v)", string(tc.payload), languages)
				}
			})
		}
	})
}
