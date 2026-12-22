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
}

func TestBuffPanelBaseScale(t *testing.T) {
	for _, c := range []struct {
		scale            int
		width, rowHeight int32
	}{
		{75, 142, 25},
		{91, 172, 30},
		{100, 189, 33},
		{150, 284, 50},
	} {
		if w, h := scaledBuffSize(172, c.scale), scaledBuffSize(30, c.scale); w != c.width || h != c.rowHeight {
			t.Errorf("scale=%d%%: got %dx%d, want %dx%d", c.scale, w, h, c.width, c.rowHeight)
		}
	}
	for size := int32(1); size <= 172; size++ {
		old110 := (size*110 + 50) / 100
		if got := scaledBuffSize(size, 100); got != old110 {
			t.Errorf("size=%d: new 1.00×=%d, old 1.10×=%d", size, got, old110)
		}
	}
}
