package util

import "testing"

func TestBuildQueryEncodesValues(t *testing.T) {
	got := BuildQuery(
		"q", "hello world",
		"labels", "bug&urgent",
		"empty", "",
	)

	want := "labels=bug%26urgent&q=hello+world"
	if got != want {
		t.Fatalf("BuildQuery() = %s, want %s", got, want)
	}
}

func TestUtilRepoAndQueryContract(t *testing.T) {
	t.Run("SplitOwnerRepo splits on first slash and handles missing slash [tc-005-5]", func(t *testing.T) {
		cases := []struct {
			input     string
			wantOwner string
			wantRepo  string
		}{
			{input: "gitee/demo", wantOwner: "gitee", wantRepo: "demo"},
			{input: "gitee/nested/repo", wantOwner: "gitee", wantRepo: "nested/repo"},
			{input: "demo", wantOwner: "", wantRepo: "demo"},
			{input: "", wantOwner: "", wantRepo: ""},
		}
		for _, tc := range cases {
			owner, repo := SplitOwnerRepo(tc.input)
			if owner != tc.wantOwner || repo != tc.wantRepo {
				t.Fatalf("SplitOwnerRepo(%q) = (%q, %q), want (%q, %q)", tc.input, owner, repo, tc.wantOwner, tc.wantRepo)
			}
		}
	})

	t.Run("ExtractDigits retains ASCII digits only [tc-005-6]", func(t *testing.T) {
		cases := []struct {
			input string
			want  string
		}{
			{input: "PR #123-45!", want: "12345"},
			{input: "abc", want: ""},
			{input: "", want: ""},
		}
		for _, tc := range cases {
			if got := ExtractDigits(tc.input); got != tc.want {
				t.Fatalf("ExtractDigits(%q) = %q, want %q", tc.input, got, tc.want)
			}
		}
	})

	t.Run("BuildQuery rejects odd parameter counts omits empty values and encodes special chars [tc-005-7]", func(t *testing.T) {
		if got := BuildQuery("orphan-key"); got != "" {
			t.Fatalf("BuildQuery(odd) = %q, want empty string", got)
		}
		if got := BuildQuery(); got != "" {
			t.Fatalf("BuildQuery(empty) = %q, want empty string", got)
		}
		got := BuildQuery("q", "a/b?c=1", "empty", "", "state", "open")
		if got != "q=a%2Fb%3Fc%3D1&state=open" {
			t.Fatalf("BuildQuery(special) = %q, want q=a%%2Fb%%3Fc%%3D1&state=open", got)
		}
	})
}
