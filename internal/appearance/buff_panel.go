package appearance

const BuffCount = 5

type BuffPanelSettings struct {
	Enabled       bool `json:"enabled"`
	ShowStacks    bool `json:"showStacks"`
	HideMaxStacks bool `json:"hideMaxStacks"`
	RedBoost      bool `json:"redBoost"`
	Focus         bool `json:"focus"`
	Precision     bool `json:"precision"`
	Stinger       bool `json:"stinger"`
	BearMorph     bool `json:"bearMorph"`
}

func (p BuffPanelSettings) Selection() [BuffCount]bool {
	return [BuffCount]bool{p.RedBoost, p.Focus, p.Precision, p.Stinger, p.BearMorph}
}

func (p BuffPanelSettings) DisplayStack(count int) int {
	if !p.ShowStacks || (p.HideMaxStacks && count == 10) {
		return 0
	}
	return count
}
