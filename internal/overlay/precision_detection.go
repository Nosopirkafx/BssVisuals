package overlay

import (
	"image"
	"math"
)

// detectPrecision ищет пару фиолетовых полос по бокам черенка.
// Цвет оставшейся заливки постоянен, а над границей виден игровой фон.
func detectPrecision(pixels []uint32, width, height int) buffReading {
	purple := func(x, y int) bool {
		return pixels[y*width+x]&0xffffff == 0x8f4eb4
	}
	for bottom := 25; bottom < height-1; bottom++ {
		lastStart, lastEnd := 0, 0
		for x := 0; x < width; {
			if !purple(x, bottom) {
				x++
				continue
			}
			start := x
			for x < width && purple(x, bottom) {
				x++
			}
			size, gap := x-lastStart, start-lastEnd
			left, right := lastEnd-lastStart, x-start
			if size >= 20 && size <= 75 && size <= bottom+1 && gap >= 2 && gap <= size/3 &&
				left >= size/4 && right >= size/4 && abs(left-right) <= size/6 &&
				!purple(lastStart+size/5, bottom+1) && !purple(lastStart+size*4/5, bottom+1) {
				top := bottom - size + 1
				if precisionShape(pixels, width, lastStart, top, size) {
					rows := 0
					for y := bottom; y >= top; y-- {
						leftPurple := false
						for dx := 0; dx < size/2; dx++ {
							leftPurple = leftPurple || purple(lastStart+dx, y)
						}
						if !leftPurple {
							break
						}
						rows++
					}
					return buffReading{max(1, int(math.Round(60*float64(rows)/float64(size)))), image.Rect(lastStart, top, x, bottom+1)}
				}
			}
			lastStart, lastEnd = start, x
		}
	}
	return buffReading{}
}

func precisionShape(pixels []uint32, stride, x, y, size int) bool {
	luma := func(dx, dy int) int {
		p := pixels[(y+size*dy/100)*stride+x+size*dx/100]
		return (int(p>>16&255)*3 + int(p>>8&255)*6 + int(p&255)) / 10
	}
	// На чёрном фоне незаполненная часть плитки тоже тёмная. Порог
	// контраста уменьшается вместе с яркостью, сохраняя проверку формы.
	contrast := func(dark, light, normal int) bool {
		threshold := normal
		if light < 60 {
			threshold = min(normal, max(3, light/6))
		}
		return dark+threshold < light
	}
	// Счётчик стаков перекрывает нижнюю часть черенка.
	for _, row := range [...]int{47, 57} {
		if !contrast(luma(50, row), min(luma(23, row), luma(76, row)), 20) {
			return false
		}
		// Черенок почти нейтрален по цвету, в отличие от красного пламени
		// на других плитках с такой же фиолетовой заливкой.
		p := pixels[(y+size*row/100)*stride+x+size/2]
		r, g, b := int(p>>16&255), int(p>>8&255), int(p&255)
		if max(r, g, b)-min(r, g, b) > 30 {
			return false
		}
	}
	return contrast(luma(50, 12), min(luma(10, 12), luma(88, 12)), 16) &&
		contrast(luma(12, 26), luma(24, 38), 12) &&
		contrast(luma(87, 26), luma(76, 38), 12)
}

func abs(n int) int { return max(n, -n) }
