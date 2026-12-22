package overlay

import "bssvisuals/internal/appearance"

const (
	firstMorphIndex = 4
	morphCount      = bearMorphCount
	maxBuffRows     = firstMorphIndex + morphCount
)

func selectedBuffRows(panel appearance.BuffPanelSettings) [maxBuffRows]bool {
	var rows [maxBuffRows]bool
	selected := panel.Selection()
	copy(rows[:firstMorphIndex], selected[:firstMorphIndex])
	for i := firstMorphIndex; i < maxBuffRows; i++ {
		rows[i] = panel.BearMorph
	}
	return rows
}

func visibleBuffRows(panel appearance.BuffPanelSettings, timers [maxBuffRows]int) [maxBuffRows]bool {
	if !panel.Enabled {
		return [maxBuffRows]bool{}
	}
	rows := selectedBuffRows(panel)
	for i := range rows {
		rows[i] = rows[i] && timers[i] > 0
	}
	return rows
}
