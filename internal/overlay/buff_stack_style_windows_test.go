//go:build windows

package overlay

import (
	"image"
	"testing"
	"unsafe"
)

func TestBuffStackUsesTimerColor(t *testing.T) {
	s := func(n int32) int32 { return scaledBuffSize(n, 100) }
	width, height := s(172), s(30)
	for _, c := range []struct {
		bssStyle          bool
		duration, seconds int
		want              uint32
	}{
		{false, redBoostDuration, 9, 0xffd23f},
		{true, focusDuration, 12, 0xc3a7ff},
		{false, 60, 18, 0x79dfb6},
		{true, 60, 18, 0x86caff},
	} {
		mask, layer := make([]uint32, width*height), make([]uint32, width*height)
		namePixel, stackPixel, timerPixel := s(10)*width+s(30), s(10)*width+s(100), s(10)*width+s(145)
		mask[namePixel], mask[stackPixel], mask[timerPixel] = 255, 255, 255
		icons := []image.Image{image.NewRGBA(image.Rect(0, 0, int(s(14)), int(s(14))))}
		drawBoostPanel(unsafe.Pointer(&mask[0]), unsafe.Pointer(&layer[0]), width, height, icons,
			[]int{c.seconds}, []int{c.duration}, []image.Rectangle{image.Rect(int(s(95)), int(s(4)), int(s(120)), int(s(22)))}, c.bssStyle, c.want, 100)
		if stack, timer := layer[stackPixel]&0xffffff, layer[timerPixel]&0xffffff; stack != c.want || timer != c.want {
			t.Errorf("BSS Style=%t duration=%d: stack=%06x timer=%06x want=%06x", c.bssStyle, c.duration, stack, timer, c.want)
		}
		if layer[namePixel]&0xffffff == c.want {
			t.Error("buff name unexpectedly uses timer color")
		}
	}
}

func TestBuffPanelSmoothCornersAtScale(t *testing.T) {
	for _, scale := range []int{75, 100, 150} {
		width, height := scaledBuffSize(172, scale), scaledBuffSize(30, scale)
		mask, layer := make([]uint32, width*height), make([]uint32, width*height)
		icon := resizeBuffIcon(image.NewRGBA(image.Rect(0, 0, 14, 14)), int(scaledBuffSize(14, scale)))
		drawBoostPanel(unsafe.Pointer(&mask[0]), unsafe.Pointer(&layer[0]), width, height,
			[]image.Image{icon}, []int{15}, []int{20}, []image.Rectangle{{}}, false, 0xffd23f, scale)
		partial := 0
		for i, p := range layer {
			alpha := p >> 24
			if alpha > 0 && alpha < 240 {
				partial++
			}
			if p>>16&255 > alpha || p>>8&255 > alpha || p&255 > alpha {
				t.Fatalf("scale %d: pixel %d is not premultiplied", scale, i)
			}
		}
		if layer[0] != 0 || layer[width/2]>>24 != 240 || partial == 0 {
			t.Fatalf("scale %d: missing transparent, solid, or antialiased edge pixels", scale)
		}
		t.Logf("scale=%d%% panel=%dx%d antialiased edge pixels=%d", scale, width, height, partial)
	}
}
