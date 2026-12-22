package overlay

import (
	"image/png"
	"os"
	"testing"
	"time"

	"bssvisuals/internal/inventoryscan"
)

func TestBuffDetectionScreenshots(t *testing.T) {
	for _, c := range []struct {
		name                  string
		red, focus, precision int
		stinger               int
		stacks                [3]int
	}{
		{"red-boost-partial.png", 9, 0, 0, 0, [3]int{10, 0, 0}},
		{"red-boost-five.png", 6, 0, 0, 0, [3]int{5, 0, 0}},
		{"focus-ten.png", 0, 8, 0, 0, [3]int{0, 10, 0}},
		{"precision-dark.png", 0, 0, 47, 0, [3]int{0, 0, 7}},
		{"purple-flame.png", 0, 0, 0, 0, [3]int{}},
		{"stinger-partial.png", 0, 0, 0, 14, [3]int{}},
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
			readings := [...]buffReading{detectBoost(pixels, width, height, redBoost), detectBoost(pixels, width, height, focusBoost), detectPrecision(pixels, width, height)}
			wants := [...]int{c.red, c.focus, c.precision}
			for i, reading := range readings {
				if reading.seconds != wants[i] {
					t.Errorf("buff %d seconds: got %d, want %d", i, reading.seconds, wants[i])
				}
				if got := inventoryscan.ReadBuffStack(pixels, width, reading.tile); got != c.stacks[i] {
					t.Errorf("buff %d stacks: got %d, want %d", i, got, c.stacks[i])
				}
			}
			if got := detectStinger(pixels, width, height).seconds; got != c.stinger {
				t.Errorf("Stinger: got %d, want %d", got, c.stinger)
			}
			if c.name == "stinger-partial.png" {
				full := append([]uint32(nil), pixels...)
				for y := 6; y < 25; y++ {
					for x := 6; x < 44; x++ {
						p := full[y*width+x]
						if abs(int(p>>16&255)-134)+abs(int(p>>8&255)-98)+abs(int(p&255)-110) <= 12 {
							full[y*width+x] = 0xea2223
						}
					}
				}
				if got := detectStinger(full, width, height).seconds; got != 30 {
					t.Errorf("full fill Stinger: got %d, want 30", got)
				}
				// Моделируем остаток 6 пикселей заливки на тёмном фоне.
				for y := 25; y < 38; y++ {
					for x := 6; x < 44; x++ {
						p := pixels[y*width+x]
						if abs(int(p>>16&255)-234)+abs(int(p>>8&255)-34)+abs(int(p&255)-35) <= 16 {
							pixels[y*width+x] = 0x3a0909
						}
					}
				}
				if got := detectStinger(pixels, width, height).seconds; got != 4 {
					t.Errorf("low fill Stinger: got %d, want 4", got)
				}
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
				if got := detectPrecision(pixels, width, height).seconds; got != 25 {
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

func TestBearMorphRejectsSingleFalseReading(t *testing.T) {
	start := time.Unix(100, 0)
	var polar, panda boostSample
	if got := polar.updateMorph(20, start); got != 0 {
		t.Fatalf("unconfirmed Polar Bear: %d", got)
	}
	if got := polar.updateMorph(20, start.Add(200*time.Millisecond)); got != 20 {
		t.Fatalf("confirmed Polar Bear: %d", got)
	}
	if got := panda.updateMorph(1, start.Add(200*time.Millisecond)); got != 0 {
		t.Fatalf("single false Panda Bear frame: %d", got)
	}
	if got := panda.updateMorph(0, start.Add(400*time.Millisecond)); got != 0 {
		t.Fatalf("false Panda Bear survived a missing frame: %d", got)
	}
	if got := polar.updateMorph(0, start.Add(400*time.Millisecond)); got != 20 {
		t.Fatalf("confirmed Polar Bear lost its grace period: %d", got)
	}
	if got := panda.updateMorph(30, start.Add(600*time.Millisecond)); got != 0 {
		t.Fatalf("new Panda Bear was not confirmed yet: %d", got)
	}
	if got := panda.updateMorph(29, start.Add(800*time.Millisecond)); got != 29 {
		t.Fatalf("real simultaneous Panda Bear not displayed: %d", got)
	}
}

func TestBuffStackDuringMissAndDisable(t *testing.T) {
	now := time.Unix(100, 0)
	var sample boostSample
	if got := sample.updateStack(5, true, now); got != 5 {
		t.Fatalf("initial: %d", got)
	}
	if got := sample.updateStack(0, true, now.Add(time.Second)); got != 5 {
		t.Fatalf("brief miss: %d", got)
	}
	if got := sample.updateStack(0, true, now.Add(2100*time.Millisecond)); got != 0 {
		t.Fatalf("stale count: %d", got)
	}
	sample.updateStack(10, true, now.Add(3*time.Second))
	if got := sample.updateStack(0, false, now.Add(3100*time.Millisecond)); got != 0 {
		t.Fatalf("disabled count: %d", got)
	}
	if got := sample.updateStack(0, true, now.Add(3200*time.Millisecond)); got != 0 {
		t.Fatalf("old count after enabling: %d", got)
	}
}
