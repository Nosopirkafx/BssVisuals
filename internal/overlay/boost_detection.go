package overlay

import (
	"image"
	"math"
	"time"
)

const (
	redBoostDuration   = 15
	focusDuration      = 20
	buffDetectionGrace = 2 * time.Second
)

type boostIcon struct {
	fill     uint32
	duration int
	focus    bool
}

type buffReading struct {
	seconds int
	tile    image.Rectangle
}

var (
	redBoost   = boostIcon{fill: 0x90ff8e, duration: redBoostDuration}
	focusBoost = boostIcon{fill: 0x22ff06, duration: focusDuration, focus: true}
)

// detectBoost привязывается к нижней границе заливки. Верх значка
// проверяется по форме, так как его цвет меняется вместе с игровым фоном.
func detectBoost(pixels []uint32, width, height int, icon boostIcon) buffReading {
	fill := func(x, y int) bool {
		p := pixels[y*width+x]
		return abs(int(p>>16&255)-int(icon.fill>>16&255))+
			abs(int(p>>8&255)-int(icon.fill>>8&255))+
			abs(int(p&255)-int(icon.fill&255)) <= 21
	}
	if !icon.focus {
		return detectRedBoost(pixels, width, height, fill)
	}
	bestScore, bestSize := 0, 0
	var best buffReading
	for bottom := 19; bottom < height-1; bottom++ {
		for end := 0; end < width; {
			if !fill(end, bottom) {
				end++
				continue
			}
			start := end
			for end < width && fill(end, bottom) {
				end++
			}
			if end-start < 4 || fill(end-2, bottom+1) {
				continue
			}
			for size := 20; size <= min(75, bottom+1, end); size++ {
				x, top := end-size, bottom-size+1
				score := boostShape(pixels, width, x, top, size, icon.focus)
				if abs(end-start-size) > 3 || score < 6 {
					continue
				}
				score += 4 - abs(end-start-size)
				if score < 6 || score < bestScore || (score == bestScore && size <= bestSize) {
					continue
				}
				rows := 0
				// Ищем верхнюю границу заливки по обеим сторонам значка.
				for y := top; y <= bottom; y++ {
					left := fill(x+1, y) && fill(x+3, y)
					right := fill(end-2, y) && fill(end-4, y)
					if (left || right) && (y == bottom || fill(x+1, y+1) || fill(end-2, y+1)) {
						rows = bottom - y + 1
						break
					}
				}
				if rows > 0 {
					bestScore, bestSize = score, size
					best = buffReading{max(1, int(math.Round(float64(icon.duration*rows)/float64(size)))), image.Rect(x, top, end, bottom+1)}
				}
			}
		}
	}
	return best
}

// На нижней границе Red Boost лепесток разделяет заливку на две полосы.
// Их внешние края задают размер плитки; подбирать его по одной полосе нельзя.
func detectRedBoost(pixels []uint32, width, height int, fill func(int, int) bool) buffReading {
	bestScore, bestSize := 0, 0
	var best buffReading
	for bottom := 19; bottom < height-1; bottom++ {
		lastStart, lastEnd := 0, 0
		for end := 0; end < width; {
			if !fill(end, bottom) {
				end++
				continue
			}
			start := end
			for end < width && fill(end, bottom) {
				end++
			}
			x, left, right, gap := lastStart, lastEnd-lastStart, end-start, start-lastEnd
			lastStart, lastEnd = start, end
			size := end - x
			if size < 20 || size > 75 || size > bottom+1 || gap < 2 || gap > size/3 ||
				left < size/4 || right < size/4 || abs(left-right) > size/5 ||
				fill(x+size/5, bottom+1) || fill(end-1-size/5, bottom+1) {
				continue
			}
			top := bottom - size + 1
			score := boostShape(pixels, width, x, top, size, false)
			if score < 6 || score < bestScore || (score == bestScore && size <= bestSize) {
				continue
			}
			// Пиксели красного цветка тоже меняют цвет на постоянный при заливке.
			// Так видна её граница даже под широкими лопастями цветка.
			filledRow := func(y int) bool {
				green, red := 0, 0
				for col := x; col < end; col++ {
					if fill(col, y) {
						green++
					}
					p := pixels[y*width+col]
					if abs(int(p>>16&255)-228)+abs(int(p>>8&255)-97)+abs(int(p&255)-86) <= 8 {
						red++
					}
				}
				return green >= max(2, size/8) || red >= max(3, size/6)
			}
			for y := top; y <= bottom; y++ {
				if filledRow(y) && (y == bottom || filledRow(y+1)) {
					bestScore, bestSize = score, size
					best = buffReading{max(1, int(math.Round(float64(redBoostDuration*(bottom-y+1))/float64(size)))), image.Rect(x, top, end, bottom+1)}
					break
				}
			}
		}
	}
	return best
}

func boostShape(pixels []uint32, stride, x, y, size int, focus bool) int {
	at := func(dx, dy int) uint32 { return pixels[(y+size*dy/100)*stride+x+size*dx/100] }
	score := 0
	if focus {
		green := func(dx, dy int) int { return int(at(dx, dy) >> 8 & 255) }
		for _, row := range [...]int{33, 43, 53} {
			left, right, center := green(22, row), green(74, row), green(50, row)
			if center-left >= 35 {
				score++
			}
			if center-right >= 35 {
				score++
			}
			if green(6, row)-left >= 35 && green(92, row)-right >= 35 {
				score++
			}
		}
		return score
	}
	red := func(dx, dy int) bool {
		p := at(dx, dy)
		r, g, b := int(p>>16&255), int(p>>8&255), int(p&255)
		return r >= 140 && r-g >= 55 && r-b >= 55 && abs(g-b) <= 48
	}
	for _, p := range [...][2]int{{50, 13}, {47, 22}, {56, 23}, {82, 43}, {80, 53}, {72, 60}} {
		if red(p[0], p[1]) {
			score++
		}
	}
	p := at(50, 49)
	if min(int(p>>16&255), int(p>>8&255), int(p&255)) >= 165 {
		score += 2
	}
	return score
}

// boostSample сглаживает короткие пропуски при перекрытии значка.
type boostSample struct {
	seen      time.Time
	expiry    time.Time
	stackSeen time.Time
	stack     int
	pending   bool
}

func (s *boostSample) updateStack(stacks int, enabled bool, now time.Time) int {
	if !enabled {
		s.stack, s.stackSeen = 0, time.Time{}
		return 0
	}
	if stacks > 0 {
		s.stack, s.stackSeen = stacks, now
	} else if now.Sub(s.stackSeen) > buffDetectionGrace {
		s.stack = 0
	}
	return s.stack
}

func (s *boostSample) update(seconds int, now time.Time) int {
	if seconds > 0 {
		s.seen = now
		s.expiry = now.Add(time.Duration(seconds) * time.Second)
		return seconds
	}
	if now.Sub(s.seen) > buffDetectionGrace {
		return 0
	}
	return max(0, int(math.Ceil(s.expiry.Sub(now).Seconds())))
}

// Новый морф должен встретиться в двух последовательных кадрах. Уже
// подтверждённый морф пользуется обычным сглаживанием коротких пропусков.
func (s *boostSample) updateMorph(seconds int, now time.Time) int {
	if seconds > 0 && (now.Sub(s.seen) > buffDetectionGrace || !s.expiry.After(now)) && !s.pending {
		s.pending = true
		return 0
	}
	s.pending = false
	return s.update(seconds, now)
}
