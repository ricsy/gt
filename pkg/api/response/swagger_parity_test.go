package response

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestProjectMatchesReviewedSwaggerFields(t *testing.T) {
	assertHasJSONField[Project](t, "path")
	assertHasJSONField[Project](t, "public")
	assertHasJSONField[Project](t, "internal")
	assertHasJSONField[Project](t, "permission")
	assertHasJSONField[Project](t, "project_labels")
	assertMissingJSONField[Project](t, "clone_url")
}

func TestPullRequestMatchesReviewedSwaggerFields(t *testing.T) {
	assertHasJSONField[PullRequest](t, "draft")
	assertHasJSONField[PullRequest](t, "_links")
	assertHasJSONField[PullRequest](t, "ref_pull_requests")
	assertMissingJSONField[PullRequest](t, "comments")
	assertMissingJSONField[PullRequest](t, "files_changed")
	assertMissingJSONField[PullRequest](t, "merged")
}

func TestReleaseMatchesReviewedSwaggerFields(t *testing.T) {
	assertHasJSONField[Release](t, "prerelease")
	assertMissingJSONField[Release](t, "published_at")
	assertMissingJSONField[Release](t, "html_url")
}

func TestSSHKeyBasicMatchesReviewedSwaggerFields(t *testing.T) {
	assertHasJSONField[SSHKeyBasic](t, "key")
	assertMissingJSONField[SSHKeyBasic](t, "title")
	assertMissingJSONField[SSHKeyBasic](t, "url")
}

func TestCreateCheckRunOptionsMatchReviewedSwaggerFields(t *testing.T) {
	assertHasJSONField[CreateCheckRunOptions](t, "pull_request_id")
	assertHasJSONField[CreateCheckRunOptions](t, "started_at")
	assertHasJSONField[CreateCheckRunOptions](t, "output[text]")
	assertHasJSONField[CreateCheckRunOptions](t, "output[annotations][path]")
	assertHasJSONField[CreateCheckRunOptions](t, "output[images][image_url]")
	assertHasJSONField[CreateCheckRunOptions](t, "actions[identifier]")
}

func TestUpdateCheckRunOptionsMatchReviewedSwaggerFields(t *testing.T) {
	assertHasJSONField[UpdateCheckRunOptions](t, "pull_request_id")
	assertHasJSONField[UpdateCheckRunOptions](t, "name")
	assertHasJSONField[UpdateCheckRunOptions](t, "output[text]")
	assertHasJSONField[UpdateCheckRunOptions](t, "output[annotations][annotation_level]")
	assertHasJSONField[UpdateCheckRunOptions](t, "actions[label]")
}

func TestCreateRepoOptionsMatchesSwaggerContract(t *testing.T) {
	if RepoVisibilityPrivate != 0 || RepoVisibilityPublic != 1 || RepoVisibilityInternal != 2 {
		t.Fatalf("unexpected visibility constants: private=%d public=%d internal=%d",
			RepoVisibilityPrivate, RepoVisibilityPublic, RepoVisibilityInternal)
	}

	fields := jsonFieldMap[CreateRepoOptions]()
	if got := fields["public"].Type; got != reflect.TypeOf((*int)(nil)) {
		t.Fatalf("CreateRepoOptions.Public type = %v, want *int", got)
	}
	if got := fields["template_apply_scope"].Type; got != reflect.TypeOf("") {
		t.Fatalf("CreateRepoOptions.TemplateApplyScope type = %v, want string", got)
	}

	visibility := RepoVisibilityInternal
	raw, err := json.Marshal(CreateRepoOptions{
		Name:               "demo",
		Public:             &visibility,
		TemplateApplyScope: "code,settings",
	})
	if err != nil {
		t.Fatalf("json.Marshal(CreateRepoOptions) error = %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal error = %v", err)
	}
	if got, ok := decoded["public"].(float64); !ok || int(got) != RepoVisibilityInternal {
		t.Fatalf("decoded public = %#v, want %d", decoded["public"], RepoVisibilityInternal)
	}
	if got, ok := decoded["template_apply_scope"].(string); !ok || got != "code,settings" {
		t.Fatalf("decoded template_apply_scope = %#v, want %q", decoded["template_apply_scope"], "code,settings")
	}

	// 验证显式传入 0（私有）不会被 omitempty 丢弃。
	zeroVisibility := RepoVisibilityPrivate
	rawZero, err := json.Marshal(CreateRepoOptions{
		Name:   "demo-private",
		Public: &zeroVisibility,
	})
	if err != nil {
		t.Fatalf("json.Marshal(CreateRepoOptions zero public) error = %v", err)
	}
	var decodedZero map[string]any
	if err := json.Unmarshal(rawZero, &decodedZero); err != nil {
		t.Fatalf("json.Unmarshal error = %v", err)
	}
	if got, ok := decodedZero["public"].(float64); !ok || int(got) != RepoVisibilityPrivate {
		t.Fatalf("decoded zero public = %#v, want 0", decodedZero["public"])
	}
	if _, exists := decodedZero["template_apply_scope"]; exists {
		t.Fatalf("expected empty template_apply_scope to be omitted, got %#v", decodedZero["template_apply_scope"])
	}
}

func assertHasJSONField[T any](t *testing.T, jsonName string) {
	t.Helper()

	if _, ok := jsonFieldMap[T]()[jsonName]; !ok {
		t.Fatalf("expected json field %q to exist", jsonName)
	}
}

func assertMissingJSONField[T any](t *testing.T, jsonName string) {
	t.Helper()

	if _, ok := jsonFieldMap[T]()[jsonName]; ok {
		t.Fatalf("expected json field %q to be absent", jsonName)
	}
}

func jsonFieldMap[T any]() map[string]reflect.StructField {
	typ := reflect.TypeOf((*T)(nil)).Elem()
	fields := make(map[string]reflect.StructField, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name := tag
		for j := 0; j < len(name); j++ {
			if name[j] == ',' {
				name = name[:j]
				break
			}
		}
		fields[name] = field
	}
	return fields
}
