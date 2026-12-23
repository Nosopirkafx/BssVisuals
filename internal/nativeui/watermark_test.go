package nativeui

import (
	"encoding/base64"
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
	e.block("clock").add.Click()
	s.update(gtx)
	e.up.Click()
	s.update(gtx)
	if got := session.Watermark(); !got.Glow || got.Visible || !slices.Equal(got.Blocks, []string{"image", "clock", "text"}) {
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
	e.chooseFile = func() (string, error) { <-allowChoice; return path, nil }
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
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(244, 303)})
	frame()
	if !slices.Equal(session.Watermark().Blocks, []string{"text", "image"}) {
		t.Fatalf("drag did not reorder: %v", session.Watermark().Blocks)
	}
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
