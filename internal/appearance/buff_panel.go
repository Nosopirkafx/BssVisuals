package appearance

const (
	BuffDynamic   = "dynamic"
	BuffChecklist = "checklist"
)

type BuffPanelSettings struct {
	Mode          string `json:"mode"`
	Enabled       bool   `json:"enabled"`
	ShowStacks    bool   `json:"showStacks"`
	HideMaxStacks bool   `json:"hideMaxStacks"`
	RedBoost      bool   `json:"redBoost"`
	Focus         bool   `json:"focus"`
	Precision     bool   `json:"precision"`
}

func (p BuffPanelSettings) Valid() bool {
	return p.Mode == BuffDynamic || p.Mode == BuffChecklist
}

func (p BuffPanelSettings) Selection() [3]bool {
	return [3]bool{p.RedBoost, p.Focus, p.Precision}
}

func (p BuffPanelSettings) DisplayStack(count int) int {
	if !p.ShowStacks || (p.HideMaxStacks && count == 10) {
		return 0
	}
	return count
}

func (w Watermark) EffectiveBuffPanel() BuffPanelSettings {
	if w.BuffPanel.Valid() {
		return w.BuffPanel
	}
	if w.BoostMode {
		return BuffPanelSettings{Mode: BuffChecklist, Enabled: true, RedBoost: true, Focus: true, Precision: true}
	}
	return BuffPanelSettings{Mode: BuffDynamic, Enabled: w.Precision, Precision: true}
}
