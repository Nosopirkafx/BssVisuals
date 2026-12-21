//go:build windows

package overlay

import (
	"image"
	"testing"
	"unsafe"
)

func TestBuffStackUsesTimerColor(t *testing.T) {
	const width, height = 172, 30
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
		namePixel, stackPixel, timerPixel := 10*width+30, 10*width+100, 10*width+145
		mask[namePixel], mask[stackPixel], mask[timerPixel] = 255, 255, 255
		icons := []image.Image{image.NewRGBA(image.Rect(0, 0, 14, 14))}
		drawBoostPanel(unsafe.Pointer(&mask[0]), unsafe.Pointer(&layer[0]), width, height, icons,
			[]int{c.seconds}, []int{c.duration}, []image.Rectangle{image.Rect(95, 4, 120, 22)}, c.bssStyle, c.want)
		if stack, timer := layer[stackPixel]&0xffffff, layer[timerPixel]&0xffffff; stack != c.want || timer != c.want {
			t.Errorf("BSS Style=%t duration=%d: stack=%06x timer=%06x want=%06x", c.bssStyle, c.duration, stack, timer, c.want)
		}
		if layer[namePixel]&0xffffff == c.want {
			t.Error("buff name unexpectedly uses timer color")
		}
	}
}
