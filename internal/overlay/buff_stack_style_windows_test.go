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
		{false, redBoostDuration, 9, 0xe4caff},
		{true, focusDuration, 12, 0xffe6a3},
		{false, 60, 18, 0xffc867},
		{true, 60, 18, 0xffc867},
	} {
		mask, layer := make([]uint32, width*height), make([]uint32, width*height)
		namePixel, stackPixel, timerPixel := 10*width+30, 10*width+100, 10*width+145
		mask[namePixel], mask[stackPixel], mask[timerPixel] = 255, 255, 255
		icons := []image.Image{image.NewRGBA(image.Rect(0, 0, 14, 14))}
		drawBoostPanel(unsafe.Pointer(&mask[0]), unsafe.Pointer(&layer[0]), width, height, icons,
			[]int{c.seconds}, []int{c.duration}, []image.Rectangle{image.Rect(95, 4, 120, 22)}, c.bssStyle)
		if stack, timer := layer[stackPixel]&0xffffff, layer[timerPixel]&0xffffff; stack != c.want || timer != c.want {
			t.Errorf("BSS Style=%t duration=%d: stack=%06x timer=%06x want=%06x", c.bssStyle, c.duration, stack, timer, c.want)
		}
		if layer[namePixel]&0xffffff == c.want {
			t.Error("buff name unexpectedly uses timer color")
		}
	}
}
