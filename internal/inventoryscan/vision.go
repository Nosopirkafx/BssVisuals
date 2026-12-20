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
	Egg    [][]int
	Names  map[string][]glyph
	Digits map[string][]glyph
	Icons  map[string][][4]int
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
	return yellow >= 24 && green >= 24 || p.hasList(im)
}

// Подтверждаем список по повторяющейся геометрии строк. Проверка не
// зависит от цветов кнопок в шапке и от успешного чтения чисел.
func (p panel) hasList(im *image.RGBA) bool {
	matches := 0
	for y := 126; y <= 306; y += 3 {
		left, right := p.point(91, y), p.point(296, y)
		lr, lg, lb := rgb(im, left.X, left.Y)
		rr, rg, rb := rgb(im, right.X, right.Y)
		// В строке область описания светлее области с иконкой.
		if lr >= 187 && lg >= 196 && lb >= 193 && max(lr, lg, lb)-min(lr, lg, lb) < 27 &&
			rr >= lr+9 && rg >= lg+9 && rb >= lb+9 && max(rr, rg, rb)-min(rr, rg, rb) < 25 {
			matches++
		}
	}
	return matches >= 27
}

// Правая граница списка однотонная. Она отделяет панель от кадра игры.
func (p panel) bottom(im *image.RGBA) int {
	ref := p.point(306, 134)
	r, g, b := rgb(im, ref.X, ref.Y)
	run := 0
	for y := ref.Y; y < im.Bounds().Max.Y; y++ {
		cr, cg, cb := rgb(im, ref.X, y)
		if abs(cr-r)+abs(cg-g)+abs(cb-b) > 40 {
			run++
			if run >= max(5, int(8*p.scale)) {
				return y - run + 1
			}
		} else {
			run = 0
		}
	}
	return im.Bounds().Max.Y
}

type visibleRow struct {
	item  string
	count int64
	read  bool
}

// Строки начинаются после тёмного разделителя и имеют два светлых фона.
func (p panel) rows(im *image.RGBA, t templates) []visibleRow {
	bright := func(x, y int) bool {
		r, g, b := rgb(im, x, y)
		return r > 208 && g > 214 && b > 210 && max(r, g, b)-min(r, g, b) < 23
	}
	top := p.point(0, 126).Y
	fullHeight := p.point(0, 76).Y - p.y
	x1, x2 := p.point(117, 0).X, p.point(296, 0).X
	isStart := func(y int) bool {
		return bright(x1, y+1) && bright(x2, y+1) &&
			!bright(x1, y-2) && !bright(x2, y-2) &&
			bright(x2, y+fullHeight-2)
	}
	var result []visibleRow
	bottom := p.bottom(im)
	for y := top; y+fullHeight < bottom; y++ {
		if !isStart(y) {
			continue
		}
		if y > top && isStart(y-1) {
			continue
		}
		row := panel{x: p.x, y: y, scale: p.scale}
		item := row.identify(im, t)
		count, read := int64(0), false
		if item != "" {
			count, read = row.quantity(im, t)
		}
		result = append(result, visibleRow{item, count, read})
		y += p.point(0, 77).Y - p.y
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

func (p panel) quantity(im *image.RGBA, t templates) (int64, bool) {
	area := p.box(10, 48, 96, 76)
	white := func(x, y int) bool {
		r, g, b := rgb(im, x, y)
		return min(r, g, b) >= 224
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
	for _, lower := range []int{73, 71, 69, 75, 67, 65} {
		var line []image.Rectangle
		for _, r := range glyphs {
			if r.Dy() < max(2, int(2*p.scale)) || r.Dy() > int(23*p.scale) ||
				abs(r.Max.Y-p.point(0, lower).Y) > max(2, int(3*p.scale)) {
				continue
			}
			line = append(line, r)
		}
		slices.SortFunc(line, func(a, b image.Rectangle) int { return a.Min.X - b.Min.X })
		if count, ok := readLine(line, p, white, t); ok {
			return count, true
		}
	}
	return 0, false
}

func readLine(line []image.Rectangle, p panel, ink func(int, int) bool, t templates) (int64, bool) {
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
			d := 1.0
			for _, v := range variants {
				d = min(d, distance(s, v))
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
	n, err := strconv.ParseInt(strings.ReplaceAll(m[1]+m[2], ",", ""), 10, 32)
	return n, err == nil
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
