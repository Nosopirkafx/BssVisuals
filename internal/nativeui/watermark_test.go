package nativeui

import (
	"encoding/base64"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"bssvisuals/internal/webui"
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Проверяем обычные действия Gio через общий API с настоящим временным профилем.
func TestWatermarkBuilderSharedSettings(t *testing.T) {
	logo, err := os.ReadFile("../hud/stickers/Hivesticker_flying_photon_bee.webp")
	if err != nil {
		t.Fatal(err)
	}
	sticker := "data:image/webp;base64," + base64.StdEncoding.EncodeToString(logo)
	dir := t.TempDir()
	updates := make(chan struct{}, 1)
	session, err := webui.Start("", logo, 100, updates, map[string]string{"Bee": sticker}, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	s := newShell(logo)
	e := &s.watermarkUI
	e.connection = WatermarkConnection{Read: session.Watermark, ReadLibrary: session.LibrarySnapshot, URL: session.URL()}
	s.selectTab(1)
	gtx := layout.Context{Now: time.Now()}
	s.update(gtx)
	e.glow.Click()
	s.update(gtx)
	e.visible.Click()
	s.update(gtx)
	e.glow.Click()
	e.block("clock").add.Click()
	s.update(gtx)
	if got := session.Watermark(); got.Visible || !got.Glow || slices.Contains(got.Blocks, "clock") {
		t.Fatal("disabled watermark changed")
	}
	e.visible.Click()
	s.update(gtx)
	e.block("clock").add.Click()
	s.update(gtx)
	e.up.Click()
	s.update(gtx)
	if got := session.Watermark(); !got.Glow || !got.Visible || !slices.Equal(got.Blocks, []string{"image", "clock", "text"}) {
		t.Fatalf("unexpected state: %+v", got)
	}
	e.move(1, 0)
	if !slices.Equal(session.Watermark().Blocks, []string{"clock", "image", "text"}) {
		t.Fatal("reorder not saved")
	}
	e.remove.Click()
	s.update(gtx)
	e.text.SetText("Native test")
	e.textDirty = true
	e.saveText()
	e.library.Click()
	s.update(gtx)
	if len(e.images) != 1 {
		t.Fatalf("library: %d, %s", len(e.images), e.status)
	}
	e.images[0].use.Click()
	s.update(gtx)
	if session.Watermark().Sticker != sticker || e.sticker.Src.Size().X == 0 {
		t.Fatal("image not selected or decoded")
	}
	path := filepath.Join(dir, "upload.webp")
	if err := os.WriteFile(path, logo, 0600); err != nil {
		t.Fatal(err)
	}
	// Модальный picker может ждать пользователя сколько угодно, но update
	// обязан вернуть управление и принять события других вкладок.
	allowChoice := make(chan struct{})
	e.chooseFile = func() (string, error) {
		select {
		case <-allowChoice:
			return path, nil
		case <-time.After(2 * time.Second):
			return "", fmt.Errorf("test dialog was blocked")
		}
	}
	invalidated := make(chan struct{}, 1)
	e.invalidate = func() { invalidated <- struct{}{} }
	e.upload.Click()
	s.update(gtx)
	if e.importResult == nil {
		t.Fatal("file picker did not start asynchronously")
	}
	s.selectTab(2)
	s.update(gtx)
	close(allowChoice)
	select {
	case <-invalidated:
	case <-time.After(2 * time.Second):
		t.Fatal("image picker did not complete")
	}
	s.update(gtx)
	s.selectTab(1)
	s.update(gtx)
	if len(e.images) != 2 {
		t.Fatalf("upload: %d, %s", len(e.images), e.status)
	}
	e.images[1].use.Click()
	s.update(gtx)
	e.images[1].remove.Click()
	s.update(gtx)
	if len(e.images) != 1 || session.Watermark().Sticker != "" {
		t.Fatal("remove did not update shared library")
	}
	if e.status != "" {
		t.Fatal(e.status)
	}
	// Реальный маршрут событий Gio на ручке перетаскивания первой карточки.
	e.libraryOpen = false
	s.motion.enabled = false
	var router input.Router
	var ops op.Ops
	frame := func() {
		ops.Reset()
		ctx := layout.Context{Ops: &ops, Source: router.Source(), Now: time.Now(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1040, 620))}
		s.update(ctx)
		s.layout(ctx)
		router.Frame(&ops)
	}
	frame()
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(244, 265)})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(244, 303)})
	frame()
	if e.dragKind != "image" || e.dragTarget != 1 || e.dragY != 38 {
		t.Fatalf("drag visual: %s target=%d y=%v", e.dragKind, e.dragTarget, e.dragY)
	}
	// При движении над уже переставленной строкой координатная система жеста
	// остаётся прежней, включая смену направления.
	router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(244, 275)})
	frame()
	if e.dragTarget != 0 || e.dragY != 10 {
		t.Fatalf("drag reversal: target=%d y=%v", e.dragTarget, e.dragY)
	}
	router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(244, 303)})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(244, 303)})
	frame()
	if !slices.Equal(session.Watermark().Blocks, []string{"text", "image"}) {
		t.Fatalf("drag did not reorder: %v", session.Watermark().Blocks)
	}
	click := func(x, y float32) {
		router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y)})
		frame()
		router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(x, y)})
		frame()
	}
	click(400, 474)
	if !e.picker {
		t.Fatal("Add block dropdown did not open")
	}
	click(300, 435)
	if !slices.Equal(session.Watermark().Blocks, []string{"text", "image", "clock"}) || e.picker {
		t.Fatal("dropdown option did not add block and close")
	}
	e.remove.Click()
	frame()
	select {
	case <-updates:
	default:
		t.Fatal("HUD update missing")
	}
	session.Close()
	reopened, err := webui.Start("", logo, 100, nil, map[string]string{"Bee": sticker}, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got := reopened.Watermark()
	if got.Text != "Native test" || !got.Glow || !got.Visible || !slices.Equal(got.Blocks, []string{"text", "image"}) {
		t.Fatalf("reopened state: %+v", got)
	}
}

func TestWatermarkCardsAndRowMotion(t *testing.T) {
	s := newShell(nil)
	e := &s.watermarkUI
	e.state.Blocks = []string{"image", "text", "session", "clock"}
	s.motion.easing = "Linear"
	var ops op.Ops
	start := time.Unix(100, 0)
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: start, Constraints: layout.Constraints{Max: image.Pt(380, 1000)}}
	frame := func(at time.Duration) { ops.Reset(); gtx.Now = start.Add(at); s.watermarkBuilder(gtx) }
	frame(0)
	e.dragKind = "image"
	e.dragTarget = 2
	e.dragY = 76
	frame(time.Millisecond)
	frame(61 * time.Millisecond)
	if y := e.block("text").drawnY; y != 19 {
		t.Fatalf("neighbor midpoint y=%v want 19", y)
	}
	if y := e.block("session").drawnY; y != 57 {
		t.Fatalf("second neighbor midpoint y=%v want 57", y)
	}
	if !slices.Equal(e.state.Blocks, []string{"image", "text", "session", "clock"}) {
		t.Fatal("drag preview changes persisted order before release")
	}
	e.dragKind = ""
	e.dragTarget = -1
	e.state.Blocks = []string{"text", "session", "image"}
	frame(121 * time.Millisecond)
	frame(211 * time.Millisecond)
	if alpha := e.block("clock").presence.value(gtx.Now); alpha != .5 {
		t.Fatalf("remove opacity=%v want .5", alpha)
	}
	frame(301 * time.Millisecond)
	e.state.Blocks = append(e.state.Blocks, "clock")
	frame(302 * time.Millisecond)
	frame(392 * time.Millisecond)
	if alpha := e.block("clock").presence.value(gtx.Now); alpha != .5 {
		t.Fatalf("add opacity=%v want .5", alpha)
	}
	for _, kind := range []string{"image", "text", "session", "clock", ""} {
		e.selected = kind
		for _, card := range []struct {
			want   int
			layout layout.Widget
		}{{308, s.watermarkBuilder}, {124, s.watermarkPreview}, {172, s.watermarkProperties}} {
			ops.Reset()
			if got := card.layout(gtx).Size.Y; got != card.want {
				t.Fatalf("%q height=%d want %d", kind, got, card.want)
			}
		}
	}
}

func TestWatermarkPreviewBlockMotion(t *testing.T) {
	s := newShell(nil)
	s.motion.easing = "Linear"
	e := &s.watermarkUI
	e.state.Blocks = []string{"text", "session"}
	var ops op.Ops
	start := time.Unix(100, 0)
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(400, 200)}, Now: start}
	frame := func(at time.Duration) int {
		ops.Reset()
		gtx.Now = start.Add(at)
		return s.watermarkSurfaceNatural(gtx).Size.X
	}
	full := frame(0)
	e.state.Blocks = []string{"text"}
	if width := frame(time.Millisecond); width != full {
		t.Fatalf("removed block jumped: %d != %d", width, full)
	}
	mid := frame(91 * time.Millisecond)
	end := frame(181 * time.Millisecond)
	if end >= mid || mid >= full {
		t.Fatalf("preview width did not collapse smoothly: %d, %d, %d", full, mid, end)
	}
	e.state.Blocks = []string{"text", "session"}
	if width := frame(182 * time.Millisecond); width != end {
		t.Fatalf("new block jumped: %d != %d", width, end)
	}
	restored := frame(362 * time.Millisecond)
	if restored != full {
		t.Fatalf("readded block has different width: %d != %d", restored, full)
	}
	t.Logf("watermark width: %d -> %d -> %d px (0, 90, 180 ms)", full, mid, end)
	s.motion.enabled = false
	e.state.Blocks = []string{"text"}
	if width := frame(363 * time.Millisecond); width != end {
		t.Fatalf("animations disabled: %d != %d", width, end)
	}
}
