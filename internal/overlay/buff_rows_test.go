package overlay

import (
	"bssvisuals/internal/appearance"
	"testing"
)

func TestVisibleBuffRows(t *testing.T) {
	panel := appearance.BuffPanelSettings{Mode: appearance.BuffDynamic, Enabled: true, RedBoost: true, Focus: true, Precision: true}
	for _, c := range []struct {
		mode   string
		timers [maxBuffRows]int
		want   [maxBuffRows]bool
	}{
		{appearance.BuffDynamic, [maxBuffRows]int{0, 0, 42}, [maxBuffRows]bool{false, false, true}},
		{appearance.BuffDynamic, [maxBuffRows]int{12, 18, 0}, [maxBuffRows]bool{true, true, false}},
		{appearance.BuffDynamic, [maxBuffRows]int{}, [maxBuffRows]bool{}},
		{appearance.BuffChecklist, [maxBuffRows]int{}, [maxBuffRows]bool{true, true, true}},
	} {
		panel.Mode = c.mode
		if got := visibleBuffRows(panel, c.timers, 0); got != c.want {
			t.Errorf("%s %v: got %v, want %v", c.mode, c.timers, got, c.want)
		}
	}
	panel.RedBoost = false
	if got := visibleBuffRows(panel, [maxBuffRows]int{15, 0, 0}, 0); got != ([maxBuffRows]bool{false, true, true}) {
		t.Fatalf("white checklist: %v", got)
	}
	panel.Enabled = false
	if got := visibleBuffRows(panel, [maxBuffRows]int{15, 20, 60}, 0); got != ([maxBuffRows]bool{}) {
		t.Fatalf("disabled: %v", got)
	}
	panel = appearance.BuffPanelSettings{Mode: appearance.BuffDynamic, Enabled: true, Stinger: true}
	if got := visibleBuffRows(panel, [maxBuffRows]int{15, 20, 60, 14}, 0); got != ([maxBuffRows]bool{false, false, false, true}) {
		t.Fatalf("only Stinger selected: %v", got)
	}
	if got := visibleBuffRows(panel, [maxBuffRows]int{}, 0); got != ([maxBuffRows]bool{}) {
		t.Fatalf("inactive Stinger: %v", got)
	}
	panel.Mode = appearance.BuffChecklist
	if got := visibleBuffRows(panel, [maxBuffRows]int{}, 0); got != ([maxBuffRows]bool{false, false, false, true}) {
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

func TestBearMorphRows(t *testing.T) {
	panel := appearance.BuffPanelSettings{Mode: appearance.BuffDynamic, Enabled: true, BearMorph: true}
	var timers [maxBuffRows]int
	timers[firstMorphIndex], timers[firstMorphIndex+3], timers[firstMorphIndex+5] = 24, 10, 4
	var want [maxBuffRows]bool
	want[firstMorphIndex], want[firstMorphIndex+3], want[firstMorphIndex+5] = true, true, true
	if got := visibleBuffRows(panel, timers, 2); got != want {
		t.Fatalf("dynamic active morphs: %v", got)
	}
	panel.Mode = appearance.BuffChecklist
	if got := visibleBuffRows(panel, timers, 2); got != want {
		t.Fatalf("checklist active morphs: %v", got)
	}
	want = [maxBuffRows]bool{}
	want[firstMorphIndex+2] = true
	if got := visibleBuffRows(panel, [maxBuffRows]int{}, 2); got != want {
		t.Fatalf("checklist placeholder: %v", got)
	}
}
