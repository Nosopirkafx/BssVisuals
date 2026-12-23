package nativeui

import (
	"bssvisuals/internal/appearance"
	"bssvisuals/internal/webui"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"
	"testing"
	"time"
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

func TestBuffPreviewRowMotion(t *testing.T) {
	s := newShell(nil)
	s.motion.easing = "Linear"
	e := &s.buffUI
	e.state = appearance.Watermark{BuffPanel: appearance.BuffPanelSettings{
		Enabled: true, RedBoost: true, Focus: true, Precision: true, ShowStacks: true,
	}, BuffScale: 100, BuffOpacity: 100}
	var ops op.Ops
	start := time.Unix(100, 0)
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(400, 200)}, Now: start}
	frame := func(at time.Duration) int {
		ops.Reset()
		gtx.Now = start.Add(at)
		return s.buffPreviewSurface(gtx).Size.Y
	}
	full := frame(0)
	e.state.BuffPanel.RedBoost = false
	e.state.BuffPanel.ShowStacks = false
	if height := frame(time.Millisecond); height != full {
		t.Fatalf("removed buff jumped: %d != %d", height, full)
	}
	mid := frame(91 * time.Millisecond)
	if e.rowMotion[0].value(gtx.Now) != .5 || e.stackMotion[1].value(gtx.Now) != .5 {
		t.Fatal("row and stack should be halfway through fade")
	}
	end := frame(181 * time.Millisecond)
	if end >= mid || mid >= full {
		t.Fatalf("preview height did not collapse smoothly: %d, %d, %d", full, mid, end)
	}
	e.state.BuffPanel.RedBoost = true
	if height := frame(182 * time.Millisecond); height != end {
		t.Fatalf("new buff jumped: %d != %d", height, end)
	}
	if height := frame(362 * time.Millisecond); height != full {
		t.Fatalf("buff height after restoring: %d != %d", height, full)
	}
	t.Logf("buff panel height: %d -> %d -> %d px (0, 90, 180 ms)", full, mid, end)
}

func TestBuffPresetMotion(t *testing.T) {
	s := newShell(nil)
	s.motion.easing = "Linear"
	e := &s.buffUI
	e.state = appearance.Watermark{BuffPanel: appearance.BuffPanelSettings{
		Enabled: true, RedBoost: true, Focus: true, Precision: true, Stinger: true, BearMorph: true,
	}, BuffScale: 100, BuffOpacity: 100}
	var ops op.Ops
	start := time.Unix(100, 0)
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(808, 600)}, Now: start}
	frame := func(at time.Duration) (float32, float32) {
		ops.Reset()
		gtx.Now = start.Add(at)
		s.buffPanelPage(gtx, true)
		return e.presetMotion[0].value(gtx.Now), e.presetMotion[1].value(gtx.Now)
	}
	frame(0)
	e.state.BuffPanel.RedBoost = false
	if red, white := frame(time.Millisecond); red != 1 || white != 0 {
		t.Fatalf("preset highlight jumped: %v, %v", red, white)
	}
	if red, white := frame(61 * time.Millisecond); red != .5 || white != .5 {
		t.Fatalf("preset highlight midpoint: %v, %v", red, white)
	}
	e.state.BuffPanel.RedBoost = true
	if red, white := frame(61 * time.Millisecond); red != .5 || white != .5 {
		t.Fatalf("rapid switch jumped: %v, %v", red, white)
	}
	if red, white := frame(181 * time.Millisecond); red != 1 || white != 0 {
		t.Fatalf("preset highlight did not settle: %v, %v", red, white)
	}
	s.motion.enabled = false
	e.state.BuffPanel.RedBoost = false
	if red, white := frame(182 * time.Millisecond); red != 0 || white != 1 {
		t.Fatalf("animations disabled: %v, %v", red, white)
	}
}
