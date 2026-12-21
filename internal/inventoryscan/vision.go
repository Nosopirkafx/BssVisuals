package inventoryscan

import (
	_ "embed"
	"encoding/json"
	"image"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

//go:embed templates.json
var templateData []byte

type glyph struct {
	Bits   string
	Aspect float64
}

type templates struct {
	Egg        [][]int
	Names      map[string][]glyph
	Digits     map[string][]glyph
	FineDigits map[string][]glyph
	Icons      map[string][][4]int
}

// Координаты в панели приведены к масштабу присланного снимка.
type panel struct {
	x, y  int
	scale float64
}

func (p panel) point(x, y int) image.Point {
	return image.Pt(p.x+int(math.Round(float64(x)*p.scale)), p.y+int(math.Round(float64(y)*p.scale)))
}

func rgb(im *image.RGBA, x, y int) (int, int, int) {
	c := im.RGBAAt(x, y)
	return int(c.R), int(c.G), int(c.B)
}

func locatePanel(im *image.RGBA, t templates) (panel, bool) {
	var best panel
	bestScore := .13
	for step := 11; step <= 40; step++ {
		p := panel{scale: float64(step) / 20}
		for p.x = 0; p.x <= 14; p.x += 2 {
			for p.y = 35; p.y < min(335, im.Bounds().Dy()-int(135*p.scale)); p.y += 2 {
				center := p.point(32, 29)
				r, g, b := rgb(im, center.X, center.Y)
				if min(r, g, b) < 198 {
					continue
				}
				mismatches := 0
				for y, row := range t.Egg {
					for x, white := range row {
						q := p.point(x*2+3, y*2)
						r, g, b := rgb(im, q.X, q.Y)
						light := min(r, g, b) >= 205 && max(r, g, b)-min(r, g, b) < 48
						if light != (white == 1) {
							mismatches++
						}
					}
				}
				score := float64(mismatches) / float64(len(t.Egg)*len(t.Egg[0]))
				if score < bestScore {
					best, bestScore = p, score
				}
			}
		}
	}
	return best, best.scale != 0
}

func (p panel) open(im *image.RGBA) bool {
	return p.hasHeader(im) || p.hasList(im)
}

func (p panel) hasHeader(im *image.RGBA) bool {
	yellow, green := 0, 0
	for y := 82; y <= 110; y += 4 {
		for x := 38; x <= 277; x += 5 {
			q := p.point(x, y)
			r, g, b := rgb(im, q.X, q.Y)
			if x < 150 && r > 165 && g > 145 && r > b+65 && g > b+55 {
				yellow++
			}
			if x > 170 && g > 160 && g > r+30 && b > r+15 {
				green++
			}
		}
	}
	return yellow >= 24 && green >= 24
}

// Уже открытую панель можно найти по её шапке, даже когда значок яйца
// выделен и отличается от шаблона.
func locateOpenPanel(im *image.RGBA) (panel, bool) {
	scales := []float64{1, .9, 1.1, .8, 1.2, .7, 1.3, .6, 1.4, 1.5, 1.65, 1.8, 2}
	for _, scale := range scales {
		p := panel{scale: scale}
		for p.x = 0; p.x <= 14; p.x += 3 {
			for p.y = 35; p.y < min(335, im.Bounds().Dy()-int(217*scale)); p.y += 3 {
				q := p.point(120, 94)
				r, g, b := rgb(im, q.X, q.Y)
				if r <= 155 || g <= 135 || r < b+54 || g < b+44 {
					continue
				}
				if p.hasHeader(im) && p.hasList(im) {
					return p.alignList(im), true
				}
			}
		}
	}
	return panel{}, false
}

func (p panel) alignList(im *image.RGBA) panel {
	best := p
	maxScore := 0
	for step := -5; step <= 5; step++ {
		candidate := p
		candidate.scale += float64(step) * .01
		for delta := -8; delta <= 8; delta++ {
			candidate.y = p.y + delta
			score := 0
			for y := 126; y <= 306; y += 3 {
				if candidate.rowBand(im, candidate.point(0, y).Y) {
					score++
				}
			}
			if candidate.hasHeader(im) && score > maxScore {
				best, maxScore = candidate, score
			}
		}
	}
	return best
}

// Подтверждаем список по повторяющейся геометрии строк. Проверка не
// зависит от цветов кнопок в шапке и от успешного чтения чисел.
func (p panel) hasList(im *image.RGBA) bool {
	matches := 0
	for y := 72; y <= 360; y += 3 {
		if p.rowBand(im, p.point(0, y).Y) {
			matches++
		}
	}
	return matches >= 27
}

func (p panel) rowBand(im *image.RGBA, y int) bool {
	left, right := 0, 0
	for _, x := range [...]int{3, 83, 91} {
		r, g, b := rgb(im, p.point(x, 0).X, y)
		if abs(r-212)+abs(g-221)+abs(b-218) <= 23 {
			left++
		}
	}
	for _, x := range [...]int{100, 116, 281, 294, 302} {
		r, g, b := rgb(im, p.point(x, 0).X, y)
		if r >= 222 && g >= 229 && b >= 226 && max(r, g, b)-min(r, g, b) <= 18 {
			right++
		}
	}
	return left >= 2 && right >= 2
}

// Ищем нижнюю границу по фонам строк, чтобы ползунок и блики на
// правой границе панели не обрезали список.
func (p panel) bottom(im *image.RGBA) int {
	top := p.point(0, 72).Y
	bottom := top
	for y := top; y < im.Bounds().Max.Y; y += 2 {
		if p.rowBand(im, y) {
			bottom = y + 2
		}
		if y-bottom > int(98*p.scale) {
			break
		}
	}
	return min(bottom, im.Bounds().Max.Y)
}

// Ползунок нужен для различения края списка и несработавшей прокрутки.
func (p panel) thumb(im *image.RGBA) (int, int, bool) {
	x := p.point(314, 0).X
	top, bottom := p.point(0, 72).Y, p.bottom(im)
	bestStart, bestEnd, start := 0, 0, top
	for y := top; y <= bottom; y++ {
		r, g, b := rgb(im, x, y)
		gray := min(r, g, b) >= 200 && max(r, g, b) <= 235 && max(r, g, b)-min(r, g, b) <= 25
		if !gray || y == bottom {
			if y-start > bestEnd-bestStart {
				bestStart, bestEnd = start, y
			}
			start = y + 1
		}
	}
	return bestStart, bestEnd, bestEnd-bestStart >= int(18*p.scale)
}

type visibleRow struct {
	item  string
	count int64
	read  bool
	y     int
}

// Начало строки определяем по переходу фоновой полосы и заголовку.
// Шапка инвентаря прокручивается вместе со списком.
func (p panel) rows(im *image.RGBA, t templates) []visibleRow {
	top := p.point(0, 72).Y
	fullHeight := p.point(0, 79).Y - p.y
	titleBand := func(y int) bool {
		hits := 0
		for _, x := range [...]int{101, 114, 281, 294, 302} {
			r, g, b := rgb(im, p.point(x, 0).X, y)
			if abs(r-244)+abs(g-247)+abs(b-246) <= 23 {
				hits++
			}
		}
		return hits >= 2
	}
	leftBand := func(y int) bool {
		r, g, b := rgb(im, p.point(3, 0).X, y)
		return abs(r-212)+abs(g-221)+abs(b-218) <= 23
	}
	isStart := func(y int) bool {
		return leftBand(y) && !leftBand(y-1) &&
			titleBand(y+int(4*p.scale)) && leftBand(y+int(30*p.scale))
	}
	var result []visibleRow
	bottom := p.bottom(im)
	for y := top; y+fullHeight < bottom; y++ {
		if !isStart(y) {
			continue
		}
		row := panel{x: p.x, y: y, scale: p.scale}
		item := row.identify(im, t)
		count, read := int64(0), false
		if item != "" {
			count, read = row.quantity(im, t, item)
		}
		result = append(result, visibleRow{item, count, read, y})
		y += fullHeight - 1
	}
	return result
}

func (p panel) box(x, y, x1, y1 int) image.Rectangle {
	return image.Rectangle{Min: p.point(x, y), Max: p.point(x1, y1)}
}

func inkBounds(r image.Rectangle, ink func(int, int) bool) image.Rectangle {
	var box image.Rectangle
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if ink(x, y) {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

func shape(r image.Rectangle, w, h int, ink func(int, int) bool) glyph {
	var out strings.Builder
	out.Grow(w * h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if ink(r.Min.X+(2*x+1)*r.Dx()/(2*w), r.Min.Y+(2*y+1)*r.Dy()/(2*h)) {
				out.WriteByte('1')
			} else {
				out.WriteByte('0')
			}
		}
	}
	return glyph{out.String(), float64(r.Dx()) / float64(r.Dy())}
}

func distance(a, b glyph) float64 {
	mismatch, ink := 0, 0
	for i := range a.Bits {
		if a.Bits[i] != b.Bits[i] {
			mismatch++
		}
		if a.Bits[i] == '1' || b.Bits[i] == '1' {
			ink++
		}
	}
	return float64(mismatch)/float64(max(1, ink)) + .2*math.Abs(math.Log(a.Aspect/b.Aspect))
}

func (p panel) identify(im *image.RGBA, t templates) string {
	dark := func(x, y int) bool {
		r, g, b := rgb(im, x, y)
		return r < 100 && g < 115 && b < 130
	}
	r := inkBounds(p.box(101, 2, 302, 29), dark)
	if r.Dx() < int(16*p.scale) || r.Dy() < int(10*p.scale) {
		return ""
	}
	s := shape(r, 80, 16, dark)
	best, next := 1.0, 1.0
	item := ""
	for id, variants := range t.Names {
		d := 1.0
		for _, v := range variants {
			d = min(d, distance(s, v))
		}
		d += .14 * p.iconDifference(im, t.Icons[id])
		if d < best {
			best, next, item = d, best, id
		} else {
			next = min(next, d)
		}
	}
	if best > .59 || next-best < .09 {
		return ""
	}
	return item
}

func (p panel) iconDifference(im *image.RGBA, icon [][4]int) float64 {
	total, samples := 0, 0
	for y := 2; y < 12; y++ {
		for x := 1; x < 14; x++ {
			c := icon[y*15+x]
			if c[3] < 210 {
				continue
			}
			q := p.point(10+4*x, 10+4*y)
			r, g, b := rgb(im, q.X, q.Y)
			total += abs(r-c[0]) + abs(g-c[1]) + abs(b-c[2])
			samples++
		}
	}
	return float64(total) / float64(765*max(1, samples))
}

func abs(n int) int { return max(n, -n) }

var quantityPattern = regexp.MustCompile(`^(?:[xX]([0-9][0-9,]*)|([0-9][0-9,]*)/[0-9][0-9,]*)$`)

func (p panel) quantity(im *image.RGBA, t templates, item string) (int64, bool) {
	capped := item == "coconut" || item == "refreshing_vial"
	if !capped && item != "royal_jelly" {
		if amount, ok := p.quantityAtThreshold(im, t, 224, false, false); ok {
			return amount, true
		}
		if amount, ok := p.readFineQuantity(im, t, false); ok {
			return amount, true
		}
		return p.readFineQuantity(im, t, true)
	}
	return p.readFineQuantity(im, t, capped)
}

func (p panel) readFineQuantity(im *image.RGBA, t templates, capped bool) (int64, bool) {
	var count int64
	found := false
	for _, threshold := range [...]int{224, 207} {
		n, ok := p.quantityAtThreshold(im, t, threshold, capped, true)
		if !ok {
			continue
		}
		if found && count != n {
			return 0, false
		}
		count, found = n, true
	}
	return count, found
}

func (p panel) quantityAtThreshold(im *image.RGBA, t templates, threshold int, capped, enhanced bool) (int64, bool) {
	area := p.box(10, 48, 96, 76)
	baselines := []int{73, 71, 69, 75, 67, 65}
	maxHeight := 23
	if enhanced {
		area = p.box(2, 41, 96, 84)
		baselines = append(baselines, 77, 63, 79, 61, 59, 57)
		maxHeight = 27
	}
	area = area.Intersect(im.Bounds())
	white := func(x, y int) bool {
		r, g, b := rgb(im, x, y)
		return min(r, g, b) >= threshold
	}
	// Количество выровнено по правому краю. Берём подряд идущие белые
	// символы, окружённые тёмной обводкой, и проверяем формат целиком.
	components := whiteComponents(area, white)
	slices.SortFunc(components, func(a, b image.Rectangle) int { return a.Min.X - b.Min.X })
	var glyphs []image.Rectangle
	for _, r := range components {
		if n := len(glyphs); n > 0 && r.Dx() <= int(2*p.scale) {
			previous := glyphs[n-1]
			if previous.Dx() <= int(3*p.scale) && r.Min.X-previous.Max.X <= 1 &&
				r.Min.Y < previous.Min.Y && previous.Union(r).Dy() <= int(21*p.scale) {
				glyphs[n-1] = previous.Union(r)
				continue
			}
		}
		glyphs = append(glyphs, r)
	}
	for _, lower := range baselines {
		var line []image.Rectangle
		for _, r := range glyphs {
			tallSlash := capped && r.Dx()*2 < r.Dy() && r.Dy() >= int(10*p.scale)
			tolerance := max(2, int(3*p.scale))
			if tallSlash {
				tolerance *= 2
			}
			if (enhanced && r.Dx() > int(16*p.scale)) || r.Dy() < max(2, int(2*p.scale)) ||
				r.Dy() > int(float64(maxHeight)*p.scale) || abs(r.Max.Y-p.point(0, lower).Y) > tolerance {
				continue
			}
			line = append(line, r)
		}
		slices.SortFunc(line, func(a, b image.Rectangle) int { return a.Min.X - b.Min.X })
		if count, ok := readLine(line, p, white, t, capped, enhanced); ok {
			return count, true
		}
	}
	return 0, false
}

func readLine(line []image.Rectangle, p panel, ink func(int, int) bool, t templates, capped, enhanced bool) (int64, bool) {
	if len(line) < 2 || len(line) > 13 || line[len(line)-1].Max.X < p.point(76, 0).X {
		return 0, false
	}
	var text strings.Builder
	for i, r := range line {
		if i > 0 && (r.Min.X-line[i-1].Max.X > int(7*p.scale) || r.Min.X < line[i-1].Max.X-1) {
			return 0, false
		}
		s := shape(r, 12, 18, ink)
		best, next, char := 1.0, 1.0, ""
		for c, variants := range t.Digits {
			if enhanced {
				if !capped && i == 0 {
					if c != "x" && c != "X" {
						continue
					}
				} else if c == "x" || c == "X" || c == "/" && (!capped || i == 0 || i == len(line)-1) {
					continue
				}
			}
			d := 1.0
			for _, v := range variants {
				d = min(d, distance(s, v))
			}
			if enhanced {
				for _, v := range t.FineDigits[c] {
					d = min(d, distance(s, v))
				}
			}
			if d < best {
				best, next, char = d, best, c
			} else {
				next = min(next, d)
			}
		}
		if best > .50 || (next-best < .035 && char != "x" && char != "X") {
			return 0, false
		}
		text.WriteString(char)
	}
	m := quantityPattern.FindStringSubmatch(text.String())
	if m == nil {
		return 0, false
	}
	bits := 32
	if enhanced {
		bits = 63
	}
	if enhanced && capped != (m[2] != "") {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.ReplaceAll(m[1]+m[2], ",", ""), 10, bits)
	if err != nil || n > 9_007_199_254_740_991 {
		return 0, false
	}
	if capped {
		_, limit, _ := strings.Cut(text.String(), "/")
		capacity, err := strconv.ParseInt(strings.ReplaceAll(limit, ",", ""), 10, 63)
		if err != nil || n > capacity {
			return 0, false
		}
	}
	return n, true
}

func whiteComponents(rect image.Rectangle, ink func(int, int) bool) []image.Rectangle {
	var boxes []image.Rectangle
	seen := make(map[image.Point]bool)
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			q := image.Pt(x, y)
			if seen[q] || !ink(x, y) {
				continue
			}
			seen[q] = true
			points := []image.Point{q}
			bounds := image.Rectangle{Min: q, Max: q.Add(image.Pt(1, 1))}
			for i := 0; i < len(points); i++ {
				point := points[i]
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						n := point.Add(image.Pt(dx, dy))
						if n.In(rect) && !seen[n] && ink(n.X, n.Y) {
							seen[n] = true
							points = append(points, n)
							bounds = bounds.Union(image.Rectangle{Min: n, Max: n.Add(image.Pt(1, 1))})
						}
					}
				}
			}
			if len(points) >= 3 {
				boxes = append(boxes, bounds)
			}
		}
	}
	return boxes
}

func loadTemplates() (templates, error) {
	var t templates
	err := json.Unmarshal(templateData, &t)
	return t, err
}
