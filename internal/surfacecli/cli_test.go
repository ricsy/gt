package surfacecli

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	surface "github.com/ricsy/command-surface-go"
	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
)

func TestSurfaceCLIBoundaryContract(t *testing.T) {
	t.Run("option getters handle typed values mismatches and slice isolation [tc-005-1]", func(t *testing.T) {
		rawSlice := []string{"bug", "urgent"}
		opts := map[string]any{
			"flag_bool":  true,
			"bad_bool":   "true",
			"flag_str":   "hello",
			"bad_str":    123,
			"flag_int":   42,
			"bad_int":    "42",
			"flag_dur":   3 * time.Second,
			"bad_dur":    3,
			"flag_slice": rawSlice,
			"bad_slice":  "not-a-slice",
		}

		if !BoolOption(opts, "flag_bool") || BoolOption(opts, "bad_bool") || BoolOption(opts, "missing") {
			t.Fatal("BoolOption failed type-safety contract")
		}
		if StringOption(opts, "flag_str") != "hello" || StringOption(opts, "bad_str") != "" || StringOption(opts, "missing") != "" {
			t.Fatal("StringOption failed type-safety contract")
		}
		if IntOption(opts, "flag_int") != 42 || IntOption(opts, "bad_int") != 0 || IntOption(opts, "missing") != 0 {
			t.Fatal("IntOption failed type-safety contract")
		}
		if DurationOption(opts, "flag_dur") != 3*time.Second || DurationOption(opts, "bad_dur") != 0 || DurationOption(opts, "missing") != 0 {
			t.Fatal("DurationOption failed type-safety contract")
		}

		gotSlice := StringSliceOption(opts, "flag_slice")
		if !reflect.DeepEqual(gotSlice, []string{"bug", "urgent"}) {
			t.Fatalf("StringSliceOption() = %v, want [bug urgent]", gotSlice)
		}
		gotSlice[0] = "mutated"
		if rawSlice[0] != "bug" {
			t.Fatal("StringSliceOption did not return an isolated copy")
		}
		if badSlice := StringSliceOption(opts, "bad_slice"); len(badSlice) != 0 {
			t.Fatalf("StringSliceOption(mismatch) = %v, want empty", badSlice)
		}
	})

	t.Run("Argument Provided YesOption Metadata and ExecutionStreams [tc-005-2]", func(t *testing.T) {
		values := surface.CLIValues{
			Arguments: map[string][]string{"repo": {"demo", "extra"}},
			Provided:  map[string]bool{"force": true},
		}
		if got := Argument(values, "repo"); got != "demo" {
			t.Fatalf("Argument(repo) = %q, want demo", got)
		}
		if got := Argument(values, "missing"); got != "" {
			t.Fatalf("Argument(missing) = %q, want empty", got)
		}
		if !Provided(values, "force") || Provided(values, "other") {
			t.Fatal("Provided() returned unexpected state")
		}

		yes := YesOption("y", "Confirm action")
		if yes.Name != surface.CLIOptionYes || yes.Shorthand != "y" || !yes.ShadowsGlobal || yes.Kind != surface.CLIValueBool {
			t.Fatalf("unexpected YesOption: %+v", yes)
		}

		metaFallback := Metadata("demo.cmd", "Short summary", "")
		if metaFallback.Description != "Short summary" {
			t.Fatalf("Metadata fallback description = %q, want Short summary", metaFallback.Description)
		}

		in, out, errW := ExecutionStreams(surface.ExecutionContext{})
		if in != os.Stdin || out != os.Stdout || errW != os.Stderr {
			t.Fatal("ExecutionStreams(empty) did not fall back to os standard streams")
		}
		customIn := strings.NewReader("in")
		customOut := new(bytes.Buffer)
		customErr := new(bytes.Buffer)
		in2, out2, errW2 := ExecutionStreams(surface.ExecutionContext{Stdin: customIn, Stdout: customOut, Stderr: customErr})
		if in2 != customIn || out2 != customOut || errW2 != customErr {
			t.Fatal("ExecutionStreams(custom) did not preserve caller streams")
		}
	})

	t.Run("DefineReadCommand DefineMutatingCommand RenderPlanText and RenderMessageText [tc-005-3]", func(t *testing.T) {
		executed := false
		readCmd := DefineReadCommand(ReadSpec[struct{}, ActionResult]{
			ID:      "test.read",
			Summary: "Read test item",
			Path:    []string{"read"},
			Decode:  func(surface.CLIValues) (struct{}, error) { return struct{}{}, nil },
			Handler: func(struct{}, surface.ExecutionContext) (ActionResult, error) {
				return ActionResult{Message: "read-ok\n"}, nil
			},
			RenderText: RenderMessageText,
		})
		mutateCmd := DefineMutatingCommand(MutatingSpec[struct{}, ActionResult]{
			ID:      "test.mutate",
			Summary: "Default mutate summary",
			Path:    []string{"mutate"},
			Decode:  func(surface.CLIValues) (struct{}, error) { return struct{}{}, nil },
			PlanSummary: func(struct{}) string {
				return "Planned custom action"
			},
			Execute: func(struct{}, surface.ExecutionContext) (ActionResult, error) {
				executed = true
				return ActionResult{Message: "mutated\n"}, nil
			},
			RenderText: RenderMessageText,
		})

		builder := surface.NewBuilder()
		if err := builder.Register(readCmd, mutateCmd); err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		frozen, err := builder.Build()
		if err != nil {
			t.Fatalf("Build() error = %v", err)
		}
		root, err := cobraadapter.New(frozen, cobraadapter.Options{
			Use:              "gt",
			ExecutionContext: surface.ExecutionContext{WorkspaceRoot: t.TempDir()},
		})
		if err != nil {
			t.Fatalf("cobraadapter.New() error = %v", err)
		}

		outBuf := new(bytes.Buffer)
		root.SetOut(outBuf)
		root.SetArgs([]string{"mutate", "--dry-run"})
		if err := root.Execute(); err != nil {
			t.Fatalf("mutate --dry-run error = %v", err)
		}
		if executed {
			t.Fatal("mutating Execute was called during --dry-run")
		}
		if !strings.Contains(outBuf.String(), "Planned custom action") {
			t.Fatalf("dry-run output = %q, want Planned custom action", outBuf.String())
		}

		outBuf.Reset()
		root.SetArgs([]string{"read"})
		if err := root.Execute(); err != nil {
			t.Fatalf("read error = %v", err)
		}
		if outBuf.String() != "read-ok\n" {
			t.Fatalf("read output = %q, want read-ok\\n", outBuf.String())
		}

		var msgBuf bytes.Buffer
		if err := RenderMessageText(ActionResult{}, surface.CLITextContext{Writer: &msgBuf}); err != nil {
			t.Fatalf("RenderMessageText(empty) error = %v", err)
		}
		if msgBuf.Len() != 0 {
			t.Fatalf("RenderMessageText(empty) wrote %q, want empty", msgBuf.String())
		}

		var planBuf bytes.Buffer
		preview := surface.PlanPreview{Actions: []surface.PlanAction{{Summary: "step-1"}, {Summary: "step-2"}}}
		if err := RenderPlanText(preview, surface.CLITextContext{Writer: &planBuf}); err != nil {
			t.Fatalf("RenderPlanText() error = %v", err)
		}
		if planBuf.String() != "step-1\nstep-2\n" {
			t.Fatalf("RenderPlanText() = %q, want step-1\\nstep-2\\n", planBuf.String())
		}
	})

	t.Run("ParseInt64Arg and shared option constructors validate numeric and metadata contracts [tc-005-4]", func(t *testing.T) {
		for _, tc := range []struct {
			raw  string
			want int64
		}{
			{raw: "42", want: 42},
			{raw: "0", want: 0},
			{raw: "-7", want: -7},
		} {
			got, err := ParseInt64Arg(tc.raw, "issue number")
			if err != nil || got != tc.want {
				t.Fatalf("ParseInt64Arg(%q) = %d, err = %v, want %d", tc.raw, got, err, tc.want)
			}
		}
		if _, err := ParseInt64Arg("abc", "issue number"); err == nil || !strings.Contains(err.Error(), "invalid issue number") {
			t.Fatalf("ParseInt64Arg(abc) = %v, want invalid issue number", err)
		}

		ownerRepo := OwnerRepoOptions()
		if len(ownerRepo) != 2 || ownerRepo[0].Required || ownerRepo[1].Required {
			t.Fatalf("OwnerRepoOptions() = %+v, want 2 optional options", ownerRepo)
		}
		if proj := OutputProjectionOptions(); len(proj) != 3 || proj[0].Name != "fields" || proj[1].Name != "full" || proj[2].Name != "compact" {
			t.Fatalf("OutputProjectionOptions() = %+v, want fields/full/compact", proj)
		}
		if got := RepoOption(""); got.Description != "Repository (owner/repo)" {
			t.Fatalf("RepoOption(\"\").Description = %q", got.Description)
		}
		if got := HostOption(""); got.Description != "Host (default: gitee.com)" {
			t.Fatalf("HostOption(\"\").Description = %q", got.Description)
		}
		if got := PaginationOptions(); len(got) != 2 || got[0].Name != "page" || got[1].Name != "per-page" {
			t.Fatalf("PaginationOptions() = %+v", got)
		}
		if got := RequiredArguments("id", "Target ID"); len(got) != 1 || !got[0].Required || got[0].Name != "id" {
			t.Fatalf("RequiredArguments() = %+v", got)
		}
	})
}
