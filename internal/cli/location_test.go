package cli

import (
	"testing"

	"github.com/fikrilal/agy-auth/internal/usage"
)

func TestLocationSelection(t *testing.T) {
	full := &usage.Snapshot{FiveHour: &usage.Window{RemainingPercent: 100}}
	rows := []accountRow{{Active: true, ID: "pro", UsageError: usage.LocationCode},
		{ID: "blocked", Usage: full, UsageError: usage.LocationCode},
		{ID: "main", Usage: full}}
	if got := autoSwitchCandidate(rows); got == nil || got.ID != "main" {
		t.Fatal("expected eligible main")
	}
	if autoSwitchCandidate(rows[:2]) != nil {
		t.Fatal("selected blocked account")
	}
	rows[0].UsageError = "forbidden"
	if autoSwitchCandidate(rows) != nil {
		t.Fatal("generic 403 treated as location")
	}
}

func TestPlanColumnWidth(t *testing.T) {
	for _, row := range []accountRow{{Plan: "Google AI Ultra"}, {UsageError: usage.LocationCode}} {
		cols, ok := accountTableLayout([]accountRow{row})
		if !ok {
			t.Fatal("missing plan column")
		}
		label := new(App).planCell(row)
		if label == "" || label == "-" {
			t.Fatal("empty plan label")
		}
		for _, width := range []int{40, 80, 100, 140} {
			widths, selected := fitTableColumns(width, cols, []tableRow{{Cells: []string{"01", "*", "example", label}}})
			total := -2
			for _, i := range selected {
				total += widths[i] + 2
			}
			if total > width || widths[3] < len(label) {
				t.Fatalf("width %d: %v", width, widths)
			}
		}
	}
}
