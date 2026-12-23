package overlay

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"math"
)

const (
	bearMorphDuration = 30
	bearMorphCount    = 6
)

//go:embed bear_morph_templates.png
var bearMorphTemplateData []byte

//go:embed bear_morph_game_templates.png
var bearMorphGameTemplateData []byte

// Порядок: Black, Brown, Panda, Polar, Mother, Science.
var bearMorphTemplates = loadBearMorphTemplates()

type bearMorphTemplate struct {
	pixels []uint32
	size   int
	fill   uint32
}

func loadBearMorphTemplates() []bearMorphTemplate {
	base := decodeBearMorphTemplates(bearMorphTemplateData, bearMorphCount)
	game := decodeBearMorphTemplates(bearMorphGameTemplateData, 3)
	if len(base) != bearMorphCount || len(game) != 3 {
		return nil
	}
	// Mother, Science и Brown используют игровые образцы в исходном размере 38 px.
	copy(base[4:], game[:2])
	base[1] = game[2]
	return base
}

func decodeBearMorphTemplates(data []byte, count int) []bearMorphTemplate {
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	size := im.Bounds().Dy()
	if size < 4 || im.Bounds().Dx() != count*size {
		return nil
	}
	out := make([]bearMorphTemplate, count)
	for i := range out {
		out[i].size = size
		out[i].pixels = make([]uint32, size*size)
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				r, g, b, _ := im.At(i*size+x, y).RGBA()
				out[i].pixels[y*size+x] = r>>8<<16 | g>>8<<8 | b>>8
			}
		}
		out[i].fill = out[i].pixels[(size-4)*size+3]
	}
	return out
}

func bearColorDistance(a, b uint32) int {
	return abs(int(a>>16&255)-int(b>>16&255)) + abs(int(a>>8&255)-int(b>>8&255)) + abs(int(a&255)-int(b&255))
}

func bearLuma(p uint32) int {
	return (int(p>>16&255)*3 + int(p>>8&255)*6 + int(p&255)) / 10
}

func (t bearMorphTemplate) at(x, y, size int) uint32 {
	return t.pixels[min(t.size-1, y*t.size/size)*t.size+min(t.size-1, x*t.size/size)]
}

// detectBearMorphs независимо ищет каждый из шести морфов. В нижней части
// значка остаётся цвет самой плитки, а глаза и морда подтверждают её форму.
func detectBearMorphs(pixels []uint32, width, height int) [bearMorphCount]buffReading {
	var out [bearMorphCount]buffReading
	for i, template := range bearMorphTemplates {
		out[i] = detectBearMorph(pixels, width, height, template)
	}
	// При близкой палитре не считаем одну и ту же плитку двумя морфами.
	for i := range out {
		for j := 0; j < i; j++ {
			if !out[i].tile.Empty() && !out[j].tile.Empty() && out[i].tile.Overlaps(out[j].tile) {
				a := out[i].tile
				b := out[j].tile
				if bearMorphScore(pixels, width, a, bearMorphTemplates[i]) > bearMorphScore(pixels, width, b, bearMorphTemplates[j]) {
					out[j] = buffReading{}
				} else {
					out[i] = buffReading{}
				}
			}
		}
	}
	return out
}

func detectBearMorph(pixels []uint32, width, height int, template bearMorphTemplate) buffReading {
	matches := func(x, y int) bool { return bearColorDistance(pixels[y*width+x], template.fill) <= 23 }
	var best buffReading
	bestScore := 0
	for bottom := 19; bottom < height-1; bottom++ {
		lastStart, lastEnd := 0, 0
		for end := 0; end < width; {
			if !matches(end, bottom) {
				end++
				continue
			}
			start := end
			for end < width && matches(end, bottom) {
				end++
			}
			x, left, right, gap := lastStart, lastEnd-lastStart, end-start, start-lastEnd
			lastStart, lastEnd = start, end
			size := end - x
			if size < 20 || size > 75 || gap < 2 || gap > size*2/5 || left < size/5 || right < size/5 || abs(left-right) > size/4 || matches(x+size/8, bottom+1) || matches(end-1-size/8, bottom+1) {
				continue
			}
			anchorY := size - 1
			for anchorY > size*3/4 && (bearColorDistance(template.at(size/8, anchorY, size), template.fill) > 23 || bearColorDistance(template.at(size-1-size/8, anchorY, size), template.fill) > 23) {
				anchorY--
			}
			top := bottom - anchorY
			if top < 0 || top+size > height {
				continue
			}
			tile := image.Rect(x, top, end, top+size)
			score := bearMorphScore(pixels, width, tile, template)
			if score <= bestScore {
				continue
			}
			rows := bearMorphFilledRows(pixels, width, tile, template)
			if rows == 0 {
				continue
			}
			bestScore = score
			best = buffReading{max(1, int(math.Round(float64(bearMorphDuration*rows)/float64(size)))), tile}
		}
	}
	return best
}

// Сравниваем цвета по краям с образцом на каждой высоте, так как у морды
// другой цвет, чем у фона значка.
func bearMorphFilledRows(pixels []uint32, width int, tile image.Rectangle, template bearMorphTemplate) int {
	size := tile.Dx()
	filled := func(y int) bool {
		matches := 0
		for _, p := range [...]int{10, 18, 82, 90} {
			x := size * p / 100
			c := pixels[(tile.Min.Y+y)*width+tile.Min.X+x]
			if bearColorDistance(c, template.at(x, y, size)) <= 19 {
				matches++
			}
		}
		return matches >= 3
	}
	rows := 0
	for y := size - 1; y >= 0; y-- {
		if filled(y) {
			rows = size - y
			continue
		}
		break
	}
	return rows
}

// Сравнение заполненной части по цвету, остальной части — по относительному
// контрасту глаз и морды. Последнее уменьшает зависимость от игрового фона.
func bearMorphScore(pixels []uint32, width int, tile image.Rectangle, t bearMorphTemplate) int {
	size := tile.Dx()
	rows := bearMorphFilledRows(pixels, width, tile, t)
	if rows == 0 {
		return 0
	}
	at := func(x, y int) uint32 { return pixels[(tile.Min.Y+y)*width+tile.Min.X+x] }
	colorHits, colorTotal, shapeHits, shapeTotal := 0, 0, 0, 0
	for gy := 2; gy < 16; gy++ {
		y := (2*gy + 1) * size / 32
		edge := (bearLuma(at(size/10, y)) + bearLuma(at(size*9/10, y))) / 2
		refEdge := (bearLuma(t.at(size/10, y, size)) + bearLuma(t.at(size*9/10, y, size))) / 2
		for gx := 2; gx < 14; gx++ {
			x := (2*gx + 1) * size / 32
			ref := t.at(x, y, size)
			actual := at(x, y)
			if y >= size-rows+1 {
				colorTotal++
				if bearColorDistance(actual, ref) <= 75 {
					colorHits++
				}
			}
			diff := bearLuma(ref) - refEdge
			if abs(diff) < 28 {
				continue
			}
			shapeTotal++
			got := bearLuma(actual) - edge
			if (diff < 0 && got <= -max(7, abs(diff)/5)) || (diff > 0 && got >= max(7, abs(diff)/5)) {
				shapeHits++
			}
		}
	}
	if shapeTotal < 10 || shapeHits*100 < shapeTotal*67 || colorTotal > 0 && colorHits*100 < colorTotal*70 {
		return 0
	}
	score := shapeHits * 100 / shapeTotal
	if colorTotal > 0 {
		score += colorHits * 100 / colorTotal
	}
	return score
}
