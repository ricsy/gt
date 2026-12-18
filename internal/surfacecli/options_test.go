package surfacecli

import (
	"testing"

	surface "github.com/ricsy/command-surface-go"
)

func TestCursorPaginationOptions(t *testing.T) {
	opts := CursorPaginationOptions("")
	if len(opts) != 2 {
		t.Fatalf("len(CursorPaginationOptions) = %d, want 2", len(opts))
	}
	if opts[0].Name != "prev-id" || opts[0].Kind != surface.CLIValueInt || opts[0].Description == "" {
		t.Fatalf("unexpected prev-id option: %+v", opts[0])
	}
	if opts[1].Name != "per-page" || opts[1].Kind != surface.CLIValueInt {
		t.Fatalf("unexpected per-page option: %+v", opts[1])
	}

	custom := CursorPaginationOptions("Custom cursor description")
	if custom[0].Description != "Custom cursor description" {
		t.Fatalf("custom description = %q, want %q", custom[0].Description, "Custom cursor description")
	}
}
