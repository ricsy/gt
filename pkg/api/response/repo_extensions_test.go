package response

import (
	"encoding/json"
	"errors"
	"strings"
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

	t.Run("non_empty_array_returns_error", func(t *testing.T) {
		cases := []struct {
			name    string
			payload []byte
		}{
			{name: "string_element", payload: []byte(`{"languages":["Go"]}`)},
			{name: "number_elements", payload: []byte(`{"languages":[1,2]}`)},
			{name: "null_element", payload: []byte(`{"languages":[null]}`)},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var languages Languages
				err := json.Unmarshal(tc.payload, &languages)
				if err == nil {
					t.Fatalf("expected error for non-empty array payload %s, got nil (%+v)", string(tc.payload), languages)
				}
				if !strings.Contains(err.Error(), "non-empty languages array") {
					t.Fatalf("unexpected error for %s: %v", string(tc.payload), err)
				}
			})
		}
	})

	t.Run("invalid_json_returns_original_object_error [tc-004-2]", func(t *testing.T) {
		cases := []struct {
			name         string
			payload      []byte
			wantTypeHint string
		}{
			{name: "string_value", payload: []byte(`{"languages":"Go"}`), wantTypeHint: "map[string]int"},
			{name: "number_value", payload: []byte(`{"languages":42}`), wantTypeHint: "map[string]int"},
			{name: "wrong_map_value_type", payload: []byte(`{"languages":{"Go":"1200"}}`), wantTypeHint: "int"},
			{name: "malformed_json", payload: []byte(`{"languages":`), wantTypeHint: ""},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var languages Languages
				err := json.Unmarshal(tc.payload, &languages)
				if err == nil {
					t.Fatalf("expected error for payload %s, got nil (%+v)", string(tc.payload), languages)
				}
				if tc.wantTypeHint != "" {
					var typeErr *json.UnmarshalTypeError
					if !errors.As(err, &typeErr) {
						t.Fatalf("payload %s: expected *json.UnmarshalTypeError, got %T (%v)", string(tc.payload), err, err)
					}
					if typeErr.Type == nil || typeErr.Type.String() != tc.wantTypeHint {
						t.Fatalf("payload %s: UnmarshalTypeError.Type = %v, want %q (err=%v)", string(tc.payload), typeErr.Type, tc.wantTypeHint, err)
					}
				}
			})
		}
	})
}
