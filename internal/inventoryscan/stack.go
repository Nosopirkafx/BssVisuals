package inventoryscan

import (
	_ "embed"
	"encoding/json"
	"image"
	"slices"
	"sync"
)

//go:embed stack_digits.json
var stackDigitsData []byte

var stackDigits = sync.OnceValue(func() map[string][]glyph {
	var digits map[string][]glyph
	if json.Unmarshal(stackDigitsData, &digits) != nil {
		return nil
	}
	// Шестёрка на мелком счётчике дополнена образцами цифр инвентаря.
	if t, err := loadTemplates(); err == nil {
		digits["6"] = append(digits["6"], t.Digits["6"]...)
		digits["6"] = append(digits["6"], t.FineDigits["6"]...)
	}
	return digits
})

// ReadBuffStack читает только счётчик x1–x10 в уже найденном значке.
// Ноль означает, что число не удалось надёжно распознать.
func ReadBuffStack(pixels []uint32, width int, tile image.Rectangle) int {
	if width <= 0 || tile.Empty() || !tile.In(image.Rect(0, 0, width, len(pixels)/width)) {
		return 0
	}
	var count int
	for _, threshold := range [...]int{207, 224} {
		white := func(x, y int) bool {
			p := pixels[y*width+x]
			return min(int(p>>16&255), int(p>>8&255), int(p&255)) >= threshold
		}
		n := stackAtThreshold(tile, white)
		if n == 0 {
			continue
		}
		if count != 0 && n != count {
			return 0
		}
		count = n
	}
	return count
}

func stackAtThreshold(tile image.Rectangle, white func(int, int) bool) int {
	size := tile.Dx()
	area := image.Rect(tile.Min.X, tile.Min.Y+size/2, tile.Max.X, tile.Max.Y)
	baseline := tile.Max.Y - size*8/100
	tolerance := max(2, size/14)
	var line []image.Rectangle
	for _, r := range whiteComponents(area, white) {
		if r.Dy() >= max(4, size*16/100) && r.Dy() <= size*40/100 &&
			r.Dx() <= max(3, size*29/100) && abs(r.Max.Y-baseline) <= tolerance {
			line = append(line, r)
		}
	}
	slices.SortFunc(line, func(a, b image.Rectangle) int { return a.Min.X - b.Min.X })
	if len(line) < 2 {
		return 0
	}
	last := line[len(line)-1]
	if abs(last.Max.X-(tile.Max.X-size*8/100)) > max(2, size/10) {
		return 0
	}
	near := func(a, b image.Rectangle) bool {
		gap := b.Min.X - a.Max.X
		return gap >= -1 && gap <= max(2, size/7)
	}
	if !near(line[len(line)-2], last) {
		return 0
	}
	letter := func(r image.Rectangle) string {
		s := shape(r, 12, 18, white)
		best, second, char := 1.0, 1.0, ""
		for c, variants := range stackDigits() {
			d := 1.0
			for _, v := range variants {
				d = min(d, distance(s, v))
			}
			if d < best {
				best, second, char = d, best, c
			} else {
				second = min(second, d)
			}
		}
		if best > .47 || second-best < .055 {
			return ""
		}
		return char
	}
	lastChar := letter(last)
	previous := line[len(line)-2]
	if letter(previous) == "x" && len(lastChar) == 1 && lastChar[0] >= '1' && lastChar[0] <= '9' {
		return int(lastChar[0] - '0')
	}
	if len(line) >= 3 && lastChar == "0" && letter(previous) == "1" {
		prefix := line[len(line)-3]
		if near(prefix, previous) && letter(prefix) == "x" {
			return 10
		}
	}
	return 0
}
