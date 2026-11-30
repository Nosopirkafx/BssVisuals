package appearance

import _ "embed"

//go:embed blocks.js
var BlockRenderer string

//go:embed watermark.css
var WatermarkCSS string
