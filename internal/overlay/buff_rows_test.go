package overlay

import (
	"bssvisuals/internal/appearance"
	"testing"
)

func TestVisibleBuffRows(t *testing.T) {
	panel := appearance.BuffPanelSettings{Enabled: true, RedBoost: true, Focus: true, Precision: true}
	for _, c := range []struct {
		timers [maxBuffRows]int
		want   [maxBuffRows]bool
	}{
		{[maxBuffRows]int{0, 0, 42}, [maxBuffRows]bool{false, false, true}},
		{[maxBuffRows]int{12, 18, 0}, [maxBuffRows]bool{true, true, false}},
		{[maxBuffRows]int{}, [maxBuffRows]bool{}},
	} {
		if got := visibleBuffRows(panel, c.timers); got != c.want {
			t.Errorf("%v: got %v, want %v", c.timers, got, c.want)
		}
	}
	panel.RedBoost = false
	if got := visibleBuffRows(panel, [maxBuffRows]int{15, 18, 40}); got != ([maxBuffRows]bool{false, true, true}) {
		t.Fatalf("white active buffs: %v", got)
	}
	panel.Enabled = false
	if got := visibleBuffRows(panel, [maxBuffRows]int{15, 20, 60}); got != ([maxBuffRows]bool{}) {
		t.Fatalf("disabled: %v", got)
	}
	panel = appearance.BuffPanelSettings{Enabled: true, Stinger: true}
	if got := visibleBuffRows(panel, [maxBuffRows]int{15, 20, 60, 14}); got != ([maxBuffRows]bool{false, false, false, true}) {
		t.Fatalf("only Stinger selected: %v", got)
	}
	if got := visibleBuffRows(panel, [maxBuffRows]int{}); got != ([maxBuffRows]bool{}) {
		t.Fatalf("inactive Stinger: %v", got)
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
	panel := appearance.BuffPanelSettings{Enabled: true, BearMorph: true}
	var timers [maxBuffRows]int
	timers[firstMorphIndex], timers[firstMorphIndex+3], timers[firstMorphIndex+5] = 24, 10, 4
	var want [maxBuffRows]bool
	want[firstMorphIndex], want[firstMorphIndex+3], want[firstMorphIndex+5] = true, true, true
	if got := visibleBuffRows(panel, timers); got != want {
		t.Fatalf("dynamic active morphs: %v", got)
	}
	if got := visibleBuffRows(panel, [maxBuffRows]int{}); got != ([maxBuffRows]bool{}) {
		t.Fatalf("inactive morphs: %v", got)
	}
}
