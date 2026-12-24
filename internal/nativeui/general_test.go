package nativeui

import (
	"image"
	"testing"
	"time"

	"bssvisuals/internal/appearance"
	"bssvisuals/internal/webui"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestGeneralSettings(t *testing.T) {
	dir := t.TempDir()
	settings, err := webui.Start("", nil, 100, nil, nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer settings.Close()
	s := newShell(nil)
	s.watermarkUI.connection = WatermarkConnection{Read: settings.Watermark, URL: settings.URL()}
	s.openFeature(1, "visuals/general")
	var ops op.Ops
	gtx := layout.Context{
		Ops: &ops, Now: time.Unix(100, 0),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(1040, 620)),
	}
	s.update(gtx)
	e := &s.miscUI
	e.font[1].click.Click()
	s.update(gtx)
	if got := settings.Watermark().Font; got != "roboto" {
		t.Fatalf("font after click = %q, want roboto", got)
	}
	e.hud[1].click.Click()
	s.update(gtx)
	if got := settings.Watermark(); !got.BSSStyle {
		t.Fatalf("BSS style after click = %v, want true", got.BSSStyle)
	}
	before := settings.Watermark().Accent
	e.accent[1].click.Click()
	s.update(gtx)
	if got := settings.Watermark().Accent; got != before {
		t.Fatalf("accent changed while BSS Style enabled: %q", got)
	}
	e.hud[0].click.Click()
	s.update(gtx)
	e.accent[1].click.Click()
	s.update(gtx)
	if got := settings.Watermark().Accent; got != appearance.AccentMint {
		t.Fatalf("accent after click = %q, want mint", got)
	}

	settings.Close()
	reopened, err := webui.Start("", nil, 100, nil, nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got := reopened.Watermark()
	if got.Font != "roboto" || got.BSSStyle || got.Accent != appearance.AccentMint {
		t.Fatalf("reopened general settings = %+v", got)
	}
}

func TestGeneralPageLayout(t *testing.T) {
	s := newShell(nil)
	s.openFeature(1, "visuals/general")
	for _, size := range []image.Point{{X: 900, Y: 480}, {X: 1280, Y: 860}} {
		var ops op.Ops
		gtx := layout.Context{
			Ops: &ops, Now: time.Unix(100, 0),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size),
		}
		s.update(gtx)
		if got := s.layout(gtx).Size; got != size {
			t.Fatalf("Misc window %v = %v", size, got)
		}
	}
}
