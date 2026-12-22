package overlay

import (
	"image"

	"bssvisuals/internal/appearance"
)

func scaledBuffSize(size int32, percent int) int32 {
	return (size*int32(percent)*appearance.BuffPanelBaseScale + 5000) / 10000
}

// scalePanelPixels интерполирует премультиплицированные BGRA-пиксели.
func scalePanelPixels(src, dst []uint32, sw, sh, dw, dh int) {
	for y := 0; y < dh; y++ {
		sy := max(0, min((sh-1)*256, (2*y+1)*sh*128/dh-128))
		y0, fy := sy/256, uint32(sy%256)
		y1 := min(y0+1, sh-1)
		for x := 0; x < dw; x++ {
			sx := max(0, min((sw-1)*256, (2*x+1)*sw*128/dw-128))
			x0, fx := sx/256, uint32(sx%256)
			x1 := min(x0+1, sw-1)
			p00, p01 := src[y0*sw+x0], src[y0*sw+x1]
			p10, p11 := src[y1*sw+x0], src[y1*sw+x1]
			var pixel uint32
			for shift := uint(0); shift < 32; shift += 8 {
				top := ((p00>>shift)&255)*(256-fx) + ((p01>>shift)&255)*fx
				bottom := ((p10>>shift)&255)*(256-fx) + ((p11>>shift)&255)*fx
				pixel |= ((top*(256-fy) + bottom*fy + 32768) >> 16) << shift
			}
			dst[y*dw+x] = pixel
		}
	}
}

func resizeBuffIcon(src image.Image, size int) image.Image {
	bounds := src.Bounds()
	if bounds.Dx() == size && bounds.Dy() == size {
		return src
	}
	pixels := make([]uint32, bounds.Dx()*bounds.Dy())
	for i := range pixels {
		r, g, b, a := src.At(bounds.Min.X+i%bounds.Dx(), bounds.Min.Y+i/bounds.Dx()).RGBA()
		pixels[i] = a>>8<<24 | r>>8<<16 | g>>8<<8 | b>>8
	}
	scaled := make([]uint32, size*size)
	scalePanelPixels(pixels, scaled, bounds.Dx(), bounds.Dy(), size, size)
	result := image.NewRGBA(image.Rect(0, 0, size, size))
	for i, p := range scaled {
		result.Pix[4*i], result.Pix[4*i+1], result.Pix[4*i+2], result.Pix[4*i+3] = byte(p>>16), byte(p>>8), byte(p), byte(p>>24)
	}
	return result
}

// roundedPanelCoverage рассчитывает долю пикселя внутри скруглённого угла.
// Четыре выборки по каждой оси дают мягкую границу при любом масштабе.
func roundedPanelCoverage(x, y, w, h, radius int32) uint32 {
	x, y = min(x, w-1-x), min(y, h-1-y)
	if x >= radius || y >= radius {
		return 255
	}
	r := radius * 8
	var inside uint32
	for sy := int32(1); sy < 8; sy += 2 {
		for sx := int32(1); sx < 8; sx += 2 {
			dx, dy := r-x*8-sx, r-y*8-sy
			if dx*dx+dy*dy <= r*r {
				inside++
			}
		}
	}
	return inside * 255 / 16
}
