package overlay

import (
	"bssvisuals/internal/appearance"
	"testing"
)

func TestVisibleBuffRows(t *testing.T) {
	panel := appearance.BuffPanelSettings{Mode: appearance.BuffDynamic, Enabled: true, RedBoost: true, Focus: true, Precision: true}
	for _, c := range []struct {
		mode   string
		timers [appearance.BuffCount]int
		want   [appearance.BuffCount]bool
	}{
		{appearance.BuffDynamic, [appearance.BuffCount]int{0, 0, 42}, [appearance.BuffCount]bool{false, false, true}},
		{appearance.BuffDynamic, [appearance.BuffCount]int{12, 18, 0}, [appearance.BuffCount]bool{true, true, false}},
		{appearance.BuffDynamic, [appearance.BuffCount]int{}, [appearance.BuffCount]bool{}},
		{appearance.BuffChecklist, [appearance.BuffCount]int{}, [appearance.BuffCount]bool{true, true, true}},
	} {
		panel.Mode = c.mode
		if got := visibleBuffRows(panel, c.timers); got != c.want {
			t.Errorf("%s %v: got %v, want %v", c.mode, c.timers, got, c.want)
		}
	}
	panel.RedBoost = false
	if got := visibleBuffRows(panel, [appearance.BuffCount]int{15, 0, 0}); got != ([appearance.BuffCount]bool{false, true, true}) {
		t.Fatalf("white checklist: %v", got)
	}
	panel.Enabled = false
	if got := visibleBuffRows(panel, [appearance.BuffCount]int{15, 20, 60}); got != ([appearance.BuffCount]bool{}) {
		t.Fatalf("disabled: %v", got)
	}
	panel = appearance.BuffPanelSettings{Mode: appearance.BuffDynamic, Enabled: true, Stinger: true}
	if got := visibleBuffRows(panel, [appearance.BuffCount]int{15, 20, 60, 14}); got != ([appearance.BuffCount]bool{false, false, false, true}) {
		t.Fatalf("only Stinger selected: %v", got)
	}
	if got := visibleBuffRows(panel, [appearance.BuffCount]int{}); got != ([appearance.BuffCount]bool{}) {
		t.Fatalf("inactive Stinger: %v", got)
	}
	panel.Mode = appearance.BuffChecklist
	if got := visibleBuffRows(panel, [appearance.BuffCount]int{}); got != ([appearance.BuffCount]bool{false, false, false, true}) {
		t.Fatalf("Stinger checklist: %v", got)
	}
}

func TestDisplayStack(t *testing.T) {
	for _, c := range []struct {
		show, hideMax bool
		count, want   int
	}{
		{false, false, 5, 0},
		{false, true, 10, 0},
		{true, false, 10, 10},
		{true, true, 10, 0},
		{true, true, 9, 9},
		{true, true, 1, 1},
		{true, false, 0, 0},
	} {
		panel := appearance.BuffPanelSettings{ShowStacks: c.show, HideMaxStacks: c.hideMax}
		if got := panel.DisplayStack(c.count); got != c.want {
			t.Errorf("show=%t hideMax=%t count=%d: got %d, want %d", c.show, c.hideMax, c.count, got, c.want)
		}
	}
}
