package inventoryscan

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

// scanTrace сохраняет только кадры видимой области Roblox и данные работы
// сканера. Каждый запуск получает отдельную папку.
type scanTrace struct {
	dir    string
	file   *os.File
	start  time.Time
	frames int
}

func startTrace(configDir string) *scanTrace {
	t := &scanTrace{start: time.Now()}
	if configDir == "" {
		return t
	}
	root := filepath.Join(configDir, "CraftingScanLogs")
	if err := os.MkdirAll(root, 0700); err != nil {
		fmt.Printf("  [crafting] diagnostics: %v\n", err)
		return t
	}
	dir, err := os.MkdirTemp(root, time.Now().Format("2006-01-02_15-04-05")+"-")
	if err != nil {
		fmt.Printf("  [crafting] diagnostics: %v\n", err)
		return t
	}
	t.dir = dir
	t.file, err = os.Create(filepath.Join(dir, "scan.log"))
	if err != nil {
		fmt.Printf("  [crafting] diagnostics: %v\n", err)
	}
	return t
}

func (t *scanTrace) log(format string, args ...any) {
	if t.file != nil {
		fmt.Fprintf(t.file, "%6dms %s\n", time.Since(t.start).Milliseconds(), fmt.Sprintf(format, args...))
	}
}

func (t *scanTrace) frame(stage string, im *image.RGBA, p panel) {
	if t.dir == "" || im == nil {
		return
	}
	t.frames++
	t.log("%s: frame=%d anchor=(%d,%d) scale=%.2f header=%t list=%t bottom=%d",
		stage, t.frames, p.x, p.y, p.scale, p.scale > 0 && p.hasHeader(im),
		p.scale > 0 && p.hasList(im), p.bottom(im))
	// Ограничиваем число файлов, сохраняя при этом первый кадр и кадры конца.
	name := fmt.Sprintf("frame-%03d.png", t.frames)
	if t.frames > 45 {
		name = "last-frame.png"
	}
	area := im.Bounds()
	if p.scale > 0 {
		area.Max.X = min(area.Max.X, p.point(335, 0).X)
		area.Max.Y = min(area.Max.Y, max(p.point(0, 360).Y, p.bottom(im)+int(12*p.scale)))
	} else {
		area.Max.X = min(area.Max.X, 400)
	}
	if area.Empty() {
		return
	}
	file, err := os.Create(filepath.Join(t.dir, name))
	if err != nil {
		t.log("could not save frame: %v", err)
		return
	}
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(file, im.SubImage(area)); err != nil {
		t.log("could not encode frame: %v", err)
	}
	file.Close()
}

func (t *scanTrace) finish(inventory map[string]int64, err error) {
	t.log("finished: counts=%v error=%v", inventory, err)
	if t.file != nil {
		t.file.Close()
	}
}
