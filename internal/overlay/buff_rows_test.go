package overlay

import (
	"bssvisuals/internal/appearance"
	"testing"
)

func TestVisibleBuffRows(t *testing.T) {
	panel := appearance.BuffPanelSettings{Mode: appearance.BuffDynamic, Enabled: true, RedBoost: true, Focus: true, Precision: true}
	for _, c := range []struct {
		mode   string
		timers [3]int
		want   [3]bool
	}{
		{appearance.BuffDynamic, [3]int{0, 0, 42}, [3]bool{false, false, true}},
		{appearance.BuffDynamic, [3]int{12, 18, 0}, [3]bool{true, true, false}},
		{appearance.BuffDynamic, [3]int{}, [3]bool{}},
		{appearance.BuffChecklist, [3]int{}, [3]bool{true, true, true}},
	} {
		panel.Mode = c.mode
		if got := visibleBuffRows(panel, c.timers); got != c.want {
			t.Errorf("%s %v: got %v, want %v", c.mode, c.timers, got, c.want)
		}
	}
	panel.RedBoost = false
	if got := visibleBuffRows(panel, [3]int{15, 0, 0}); got != ([3]bool{false, true, true}) {
		t.Fatalf("white checklist: %v", got)
	}
	panel.Enabled = false
	if got := visibleBuffRows(panel, [3]int{15, 20, 60}); got != ([3]bool{}) {
		t.Fatalf("disabled: %v", got)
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
