package overlay

import "image"

const stingerDuration = 30

// detectStinger определяет нижнюю границу красной заливки и форму лезвия.
func detectStinger(pixels []uint32, width, height int) buffReading {
	fill := func(x, y int) bool {
		p := pixels[y*width+x]
		return abs(int(p>>16&255)-234)+abs(int(p>>8&255)-34)+abs(int(p&255)-35) <= 16
	}
	var best buffReading
	bestScore := 0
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
			if size < 20 || size > 75 || size > bottom+1 || gap < 2 || gap > size*2/5 ||
				left < size/5 || right < size/4 || fill(x+size/8, bottom+1) || fill(end-1-size/8, bottom+1) {
				continue
			}
			top := bottom - size + 1
			score := stingerShape(pixels, width, x, top, size)
			if score < 7 || score <= bestScore {
				continue
			}
			for y := top; y <= bottom; y++ {
				// Лезвие в центре плитки не перекрывает её внешние края.
				if !fill(x+size/8, y) || !fill(end-1-size/8, y) {
					continue
				}
				rows := bottom - y + 1
				// Граница заливки округляется до пикселя, а подсказка игры
				// показывает целые секунды. Учитываем половину пикселя.
				seconds := max(1, (stingerDuration*(2*rows-1))/(2*size))
				if rows >= size-1 {
					seconds = stingerDuration
				}
				best = buffReading{seconds, image.Rect(x, top, end, bottom+1)}
				bestScore = score
				break
			}
		}
	}
	return best
}

// Контролируем светлую диагональ и тёмную сторону серебристого лезвия,
// не используя меняющийся цвет игровой сцены за пределами значка.
func stingerShape(pixels []uint32, width, x, y, size int) int {
	at := func(dx, dy int) uint32 {
		return pixels[(y+size*dy/100)*width+x+size*dx/100]
	}
	score := 0
	for _, point := range [...][5]int{
		{25, 10, 134, 150, 155}, {35, 20, 211, 215, 217}, {40, 30, 185, 202, 206},
		{50, 40, 215, 222, 224}, {55, 50, 204, 209, 212}, {65, 55, 212, 213, 215},
		{65, 65, 209, 212, 215}, {60, 75, 171, 185, 189}, {45, 85, 131, 136, 144},
	} {
		p := at(point[0], point[1])
		if abs(int(p>>16&255)-point[2])+abs(int(p>>8&255)-point[3])+abs(int(p&255)-point[4]) <= 90 {
			score++
		}
	}
	brightness := func(dx, dy int) int {
		p := at(dx, dy)
		return (int(p>>16&255) + int(p>>8&255) + int(p&255)) / 3
	}
	if brightness(70, 75)-brightness(40, 75) < 30 || brightness(60, 85)-brightness(40, 85) < 25 {
		return 0
	}
	return score
}
