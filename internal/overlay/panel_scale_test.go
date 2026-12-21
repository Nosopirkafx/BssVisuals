package overlay

import "testing"

func TestScalePanelPreservesPremultipliedAlpha(t *testing.T) {
	src := []uint32{0, 0xff804020, 0x80402010, 0xff402010}
	dst := make([]uint32, 9)
	scalePanelPixels(src, dst, 2, 2, 3, 3)
	if dst[0] != src[0] || dst[8] != src[3] || dst[4] != 0xa0402010 {
		t.Fatalf("unexpected scaled pixels: %08x", dst)
	}
	for _, p := range dst {
		if p>>16&255 > p>>24 || p>>8&255 > p>>24 || p&255 > p>>24 {
			t.Fatalf("pixel isn't premultiplied: %08x", p)
		}
	}
	if got := scaledBuffSize(172, 91); got != 157 {
		t.Fatalf("scaled width: %d", got)
	}
}
