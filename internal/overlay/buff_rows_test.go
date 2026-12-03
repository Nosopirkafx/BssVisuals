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
