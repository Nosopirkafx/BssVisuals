package appearance

const WatermarkText = "Bss Visuals"

// Watermark — настройки плашки на текущий запуск.
type Watermark struct {
	Visible bool   `json:"visible"`
	Text    string `json:"text"`
	Top     int32  `json:"top"`
}
