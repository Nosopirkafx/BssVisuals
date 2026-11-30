package appearance

const WatermarkText = "Bss Visuals"

const (
	FontInter = "inter"
	FontSegoe = "segoe"
	FontArial = "arial"

	AccentHoney = "honey"
	AccentMint  = "mint"
	AccentLilac = "lilac"
)

// Watermark — настройки плашки на текущий запуск.
type Watermark struct {
	Visible   bool     `json:"visible"`
	Text      string   `json:"text"`
	Top       int32    `json:"top"`
	Font      string   `json:"font"`
	Accent    string   `json:"accent"`
	Glow      bool     `json:"glow"`
	Precision bool     `json:"precision"`
	Blocks    []string `json:"blocks"`
	Sticker   string   `json:"sticker"`
	Started   int64    `json:"started"`
}

func DefaultBlocks() []string { return []string{"image", "text"} }
