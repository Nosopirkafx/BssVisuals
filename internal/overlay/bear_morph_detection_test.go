package overlay

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestBearMorphLiveScreenshots(t *testing.T) {
	for _, tc := range []struct {
		name    string
		morph   int
		tile    image.Rectangle
		seconds int
	}{
		{"bear-black-expiring.png", 0, image.Rect(14, 10, 52, 48), 1},
		{"bear-black-partial.png", 0, image.Rect(19, 11, 57, 49), 24},
		{"bear-brown-partial.png", 1, image.Rect(27, 20, 65, 58), 27},
		{"bear-polar-partial.png", 3, image.Rect(10, 5, 48, 43), 19},
		{"bear-polar-expiring-simulated.png", 3, image.Rect(10, 5, 48, 43), 1},
		{"bear-mother-short.png", 4, image.Rect(64, 41, 102, 79), 8},
		{"bear-mother-partial.png", 4, image.Rect(27, 19, 65, 57), 15},
		{"bear-science-short.png", 5, image.Rect(192, 36, 230, 74), 6},
		{"bear-science-partial.png", 5, image.Rect(28, 15, 66, 53), 17},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := os.Open(filepath.Join("testdata", tc.name))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			im, err := png.Decode(f)
			if err != nil {
				t.Fatal(err)
			}
			w, h := im.Bounds().Dx(), im.Bounds().Dy()
			pixels := make([]uint32, w*h)
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					r, g, b, _ := im.At(x, y).RGBA()
					pixels[y*w+x] = r>>8<<16 | g>>8<<8 | b>>8
				}
			}
			got := detectBearMorphs(pixels, w, h)
			for i, reading := range got {
				if i == tc.morph {
					if reading.tile != tc.tile || reading.seconds != tc.seconds {
						t.Errorf("morph %d = %+v, want %ds at %v", i, reading, tc.seconds, tc.tile)
					}
				} else if reading.seconds > 0 {
					t.Errorf("unexpected morph %d: %+v", i, reading)
				}
			}
		})
	}
}

func makeBearMorphScreen(size int, counts [bearMorphCount]int, backdrop uint32) ([]uint32, int, int) {
	width, height := bearMorphCount*(size+4)+4, size+8
	pixels := make([]uint32, width*height)
	for i := range pixels {
		pixels[i] = backdrop
	}
	for i, seconds := range counts {
		if seconds == 0 {
			continue
		}
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				p := bearMorphTemplates[i].at(x, y, size)
				if y < size-(seconds*size+15)/30 {
					var rgb uint32
					for _, shift := range []uint{0, 8, 16} {
						rgb |= (((p>>shift)&255)*60 + ((backdrop>>shift)&255)*40) / 100 << shift
					}
					p = rgb
				}
				pixels[(y+4)*width+4+i*(size+4)+x] = p
			}
		}
	}
	return pixels, width, height
}

func TestBearMorphs(t *testing.T) {
	for _, size := range []int{24, 38, 53, 72} {
		for _, background := range []uint32{0x101010, 0x679332, 0xadbacc} {
			for _, counts := range [][bearMorphCount]int{{30, 30, 30, 30, 30, 30}, {14, 8, 3, 18, 24, 9}, {0, 12, 0, 0, 5, 20}, {0, 0, 0, 0, 1, 1}} {
				pixels, width, height := makeBearMorphScreen(size, counts, background)
				got := detectBearMorphs(pixels, width, height)
				for i, v := range got {
					if counts[i] == 0 && v.seconds != 0 || counts[i] != 0 && (v.seconds == 0 || abs(v.seconds-counts[i]) > 2) {
						t.Errorf("size=%d bg=%06x want=%v type=%d got=%+v", size, background, counts, i, v)
					}
				}
			}
		}
	}
}

func TestBearMorphOtherBuffs(t *testing.T) {
	for _, name := range []string{"red-boost-partial.png", "red-boost-five.png", "focus-ten.png", "precision-dark.png", "purple-flame.png", "stinger-partial.png"} {
		f, err := os.Open(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		im, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		w, h := im.Bounds().Dx(), im.Bounds().Dy()
		pixels := make([]uint32, w*h)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r, g, b, _ := im.At(x, y).RGBA()
				pixels[y*w+x] = r>>8<<16 | g>>8<<8 | b>>8
			}
		}
		for i, v := range detectBearMorphs(pixels, w, h) {
			if v.seconds > 0 {
				t.Errorf("%s mistaken for morph %d: %+v", name, i, v)
			}
		}
	}
}
