package overlay

import (
	"math"
	"time"
)

const (
	redBoostDuration = 15
	focusDuration    = 20
)

type boostIcon struct {
	fill     uint32
	duration int
	focus    bool
}

var (
	redBoost   = boostIcon{fill: 0x90ff8e, duration: redBoostDuration}
	focusBoost = boostIcon{fill: 0x22ff06, duration: focusDuration, focus: true}
)

// boostSeconds привязывается к нижней границе заливки. Верх значка
// проверяется по форме, так как его цвет меняется вместе с игровым фоном.
func boostSeconds(pixels []uint32, width, height int, icon boostIcon) int {
	fill := func(x, y int) bool {
		p := pixels[y*width+x]
		return abs(int(p>>16&255)-int(icon.fill>>16&255))+
			abs(int(p>>8&255)-int(icon.fill>>8&255))+
			abs(int(p&255)-int(icon.fill&255)) <= 21
	}
	bestScore, bestSize, bestSeconds := 0, 0, 0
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
				if icon.focus {
					if abs(end-start-size) > 3 || score < 6 {
						continue
					}
					score += 4 - abs(end-start-size)
				}
				if score < 6 || score < bestScore || (score == bestScore && size <= bestSize) {
					continue
				}
				rows := 0
				// Лопасти красного креста закрывают края в середине плитки.
				// Ищем верхнюю границу по обеим сторонам, включая зоны над лопастями.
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
					bestSeconds = max(1, int(math.Round(float64(icon.duration*rows)/float64(size))))
				}
			}
		}
	}
	return bestSeconds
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
	seen   time.Time
	expiry time.Time
}

func (s *boostSample) update(seconds int, now time.Time) int {
	if seconds > 0 {
		s.seen = now
		s.expiry = now.Add(time.Duration(seconds) * time.Second)
		return seconds
	}
	if now.Sub(s.seen) > 600*time.Millisecond {
		return 0
	}
	return max(0, int(math.Ceil(s.expiry.Sub(now).Seconds())))
}
