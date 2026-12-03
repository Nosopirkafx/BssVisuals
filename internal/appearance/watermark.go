package appearance

const WatermarkText = "Bss Visuals"
const DefaultWatermarkTop = 100

const (
	FontInter = "inter"
	FontSegoe = "segoe"
	FontArial = "arial"

	AccentHoney = "honey"
	AccentMint  = "mint"
	AccentLilac = "lilac"
	AccentSky   = "sky"
	AccentRose  = "rose"
	AccentPeach = "peach"
)

// Watermark — настройки плашки на текущий запуск.
type Watermark struct {
	BuffPanel         BuffPanelSettings `json:"buffPanel"`
	WatermarkPosition HUDPosition       `json:"watermarkPosition"`
	BuffPosition      HUDPosition       `json:"buffPosition"`
	Visible           bool              `json:"visible"`
	Text              string            `json:"text"`
	Top               int32             `json:"top"`
	Bottom            bool              `json:"bottom"`
	Scale             int               `json:"scale"`
	Font              string            `json:"font"`
	BSSStyle          bool              `json:"bssStyle"`
	Accent            string            `json:"accent"`
	Glow              bool              `json:"glow"`
	BoostMode         bool              `json:"boostMode"`
	Precision         bool              `json:"precision"`
	Blocks            []string          `json:"blocks"`
	Sticker           string            `json:"sticker"`
	Started           int64             `json:"started"`
}

func ValidWatermarkScale(scale int) bool {
	return scale >= 75 && scale <= 150
}

func DefaultBlocks() []string { return []string{"image", "text"} }
