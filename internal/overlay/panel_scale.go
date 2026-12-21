package overlay

func scaledBuffSize(size int32, percent int) int32 {
	return (size*int32(percent) + 50) / 100
}

// scalePanelPixels интерполирует премультиплицированные BGRA-пиксели, чтобы
// полупрозрачные края сохранялись при изменении размера панели.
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
