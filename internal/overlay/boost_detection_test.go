package overlay

import (
	"image/png"
	"os"
	"testing"
	"time"
)

func TestBuffDetectionScreenshots(t *testing.T) {
	for _, c := range []struct {
		name           string
		red, precision int
	}{
		{"red-boost-partial.png", 9, 0},
		{"precision-dark.png", 0, 47},
		{"purple-flame.png", 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			file, err := os.Open("testdata/" + c.name)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			im, err := png.Decode(file)
			if err != nil {
				t.Fatal(err)
			}
			width, height := im.Bounds().Dx(), im.Bounds().Dy()
			pixels := make([]uint32, width*height)
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					r, g, b, _ := im.At(x, y).RGBA()
					pixels[y*width+x] = r>>8<<16 | g>>8<<8 | b>>8
				}
			}
			if got := boostSeconds(pixels, width, height, redBoost); got != c.red {
				t.Errorf("Red Boost: got %d, want %d", got, c.red)
			}
			if got := precisionSeconds(pixels, width, height); got != c.precision {
				t.Errorf("Precision: got %d, want %d", got, c.precision)
			}
			if c.name == "precision-dark.png" {
				// Моделируем более низкую заливку на том же чёрном фоне.
				// В исходном кадре незалитый фон (36,20,45), черенок (22,20,22).
				for y := 14; y < 28; y++ {
					for x := 6; x < 44; x++ {
						p := pixels[y*width+x]
						r := 22 + (int(p>>16&255)-32)*14/111
						b := 22 + (int(p&255)-36)*23/144
						pixels[y*width+x] = uint32(r)<<16 | 20<<8 | uint32(b)
					}
				}
				if got := precisionSeconds(pixels, width, height); got != 25 {
					t.Errorf("low fill Precision: got %d, want 25", got)
				}
			}
		})
	}
}

func TestBoostSampleKeepsTimeDuringBriefMiss(t *testing.T) {
	now := time.Unix(100, 0)
	var sample boostSample
	if got := sample.update(6, now); got != 6 {
		t.Fatalf("first sample: %d", got)
	}
	if got := sample.update(0, now.Add(400*time.Millisecond)); got != 6 {
		t.Fatalf("brief miss: %d", got)
	}
	if got := sample.update(0, now.Add(1500*time.Millisecond)); got != 5 {
		t.Fatalf("effect obscures the icon: %d", got)
	}
	if got := sample.update(0, now.Add(2100*time.Millisecond)); got != 0 {
		t.Fatalf("expired detection: %d", got)
	}
	if got := sample.update(15, now.Add(2200*time.Millisecond)); got != 15 {
		t.Fatalf("new sample: %d", got)
	}
}

func TestBoostSampleExpiresDuringMiss(t *testing.T) {
	now := time.Unix(100, 0)
	var sample boostSample
	sample.update(1, now)
	if got := sample.update(0, now.Add(1100*time.Millisecond)); got != 0 {
		t.Fatalf("expired timer: %d", got)
	}
}
