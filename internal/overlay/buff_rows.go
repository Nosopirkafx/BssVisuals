package overlay

import "bssvisuals/internal/appearance"

func visibleBuffRows(panel appearance.BuffPanelSettings, timers [3]int) [3]bool {
	if !panel.Enabled {
		return [3]bool{}
	}
	rows := panel.Selection()
	if panel.Mode == appearance.BuffDynamic {
		for i := range rows {
			rows[i] = rows[i] && timers[i] > 0
		}
	}
	return rows
}
