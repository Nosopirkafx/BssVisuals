package overlay

import "bssvisuals/internal/appearance"

func visibleBuffRows(panel appearance.BuffPanelSettings, timers [appearance.BuffCount]int) [appearance.BuffCount]bool {
	if !panel.Enabled {
		return [appearance.BuffCount]bool{}
	}
	rows := panel.Selection()
	if panel.Mode == appearance.BuffDynamic {
		for i := range rows {
			rows[i] = rows[i] && timers[i] > 0
		}
	}
	return rows
}
