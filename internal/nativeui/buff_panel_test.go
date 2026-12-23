package nativeui

import (
	"bssvisuals/internal/appearance"
	"bssvisuals/internal/webui"
	"gioui.org/layout"
	"testing"
)

func TestBuffPanelEditorSharedSettings(t *testing.T) {
	dir := t.TempDir()
	settings, err := webui.Start("", nil, 100, nil, nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer settings.Close()
	s := newShell(nil)
	s.watermarkUI.connection = WatermarkConnection{Read: settings.Watermark, URL: settings.URL()}
	s.openFeature(1, "visuals/buffs")
	gtx := layout.Context{}
	s.update(gtx)
	e := &s.buffUI
	initial := settings.Watermark().BuffPanel
	e.red.Click()
	e.showStacks.Click()
	s.update(gtx)
	if settings.Watermark().BuffPanel != initial {
		t.Fatal("disabled panel changed")
	}
	e.enabled.Click()
	s.update(gtx)
	e.red.Click()
	e.showStacks.Click()
	e.hideMax.Click()
	s.update(gtx)
	p := settings.Watermark().BuffPanel
	if !p.Enabled || !p.ShowStacks || !p.HideMaxStacks || p.Selection() != [appearance.BuffCount]bool{true, true, true, true, true} {
		t.Fatalf("red state %+v", p)
	}
	e.white.Click()
	s.update(gtx)
	p = settings.Watermark().BuffPanel
	if !p.Enabled || !p.ShowStacks || !p.HideMaxStacks || p.Selection() != [appearance.BuffCount]bool{false, true, true, true, true} {
		t.Fatalf("white state %+v", p)
	}
	e.choices[1].Click()
	s.update(gtx)
	p = settings.Watermark().BuffPanel
	if p.Focus || !p.Precision {
		t.Fatalf("custom choice %+v", p)
	}
	e.showStacks.Click()
	s.update(gtx)
	e.hideMax.Click()
	s.update(gtx)
	p = settings.Watermark().BuffPanel
	if p.ShowStacks || !p.HideMaxStacks {
		t.Fatalf("hidden setting changed while disabled: %+v", p)
	}
	settings.Close()
	reopened, err := webui.Start("", nil, 100, nil, nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if got := reopened.Watermark().BuffPanel; got != p {
		t.Fatalf("reopened %+v want %+v", got, p)
	}
}
