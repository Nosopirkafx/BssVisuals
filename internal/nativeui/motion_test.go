package nativeui

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestMotionFrames(t *testing.T) {
	s := newShell(nil)
	s.motion.easing = "Linear"
	var ops op.Ops
	start := time.Unix(100, 0)
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(1040, 620)), Now: start}
	frame := func(at time.Duration) {
		ops.Reset()
		gtx.Now = start.Add(at)
		s.layout(gtx)
	}
	frame(0)
	s.selectTab(3)
	frame(time.Millisecond)
	target := s.indicatorX.target
	if target <= 0 || s.indicatorX.value(gtx.Now) != 0 || s.pageFade.value(gtx.Now) != 0 {
		t.Fatal("transition must begin at the previous tab and page")
	}
	frame(61 * time.Millisecond)
	mid := s.indicatorX.value(gtx.Now)
	if mid != target/2 {
		t.Fatalf("indicator at 60 ms: %.1f px, expected %.1f px", mid, target/2)
	}
	if fade := s.pageFade.value(gtx.Now); fade < 0.33 || fade > 0.34 {
		t.Fatalf("page opacity at 60 ms: %.3f", fade)
	}
	t.Logf("indicator midpoint %.1f / %.1f px at 60 ms, page fade %.3f", mid, target, s.pageFade.value(gtx.Now))
	s.selectTab(1)
	frame(61 * time.Millisecond)
	if s.indicatorX.value(gtx.Now) != mid {
		t.Fatal("rapid tab switch must start at the current indicator position")
	}
	frame(241 * time.Millisecond)
	if s.indicatorX.value(gtx.Now) != s.indicatorX.target || s.pageFade.value(gtx.Now) != 1 {
		t.Fatal("transition must finish at the destination")
	}
	s.motion.enabled = false
	s.selectTab(4)
	frame(242 * time.Millisecond)
	if s.indicatorX.value(gtx.Now) != s.indicatorX.target || s.pageFade.value(gtx.Now) != 1 {
		t.Fatal("disabled animations must finish immediately")
	}
}

func TestSectionIndicatorMotion(t *testing.T) {
	s := newShell(nil)
	s.motion.easing = "Linear"
	s.selectTab(1)
	var ops op.Ops
	start := time.Unix(100, 0)
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(1040, 620)), Now: start}
	frame := func(at time.Duration) {
		ops.Reset()
		gtx.Now = start.Add(at)
		s.layout(gtx)
	}
	frame(0)
	s.selectSection(1, 3)
	frame(time.Millisecond)
	indicator := &s.sectionIndicator[1]
	if indicator.value(gtx.Now) != 0 || !indicator.initialized {
		t.Fatal("sidebar selection did not begin at the previous item")
	}
	frame(61 * time.Millisecond)
	target := float32(3 * (int(sectionRowHeight) + int(sectionRowGap)))
	mid := indicator.value(gtx.Now)
	if mid != target/2 || s.pageFade.value(gtx.Now) < 0.33 || s.pageFade.value(gtx.Now) > 0.34 {
		t.Fatalf("sidebar midpoint = %.1f / %.1f, page fade = %.3f", mid, target, s.pageFade.value(gtx.Now))
	}
	t.Logf("sidebar selection at 60 ms: %.1f / %.1f dp", mid, target)
	s.selectSection(1, 1)
	frame(61 * time.Millisecond)
	if indicator.value(gtx.Now) != mid {
		t.Fatal("rapid section switch jumped from the current position")
	}
	frame(241 * time.Millisecond)
	if indicator.value(gtx.Now) != float32(sectionRowHeight+sectionRowGap) || s.pageFade.value(gtx.Now) != 1 {
		t.Fatal("sidebar selection or page fade did not finish")
	}
	s.motion.enabled = false
	s.selectSection(1, 0)
	frame(242 * time.Millisecond)
	if indicator.value(gtx.Now) != 0 {
		t.Fatal("disabled animation must snap to the selected section")
	}
}

func TestDebugMotionDefaults(t *testing.T) {
	choice := defaultMotionChoice()
	panel := newDebugPanel(defaultFontChoice(), choice)
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(380, 780))}
	_, got := panel.layout(gtx)
	if got != choice {
		t.Fatalf("debug controls changed default motion: %+v", got)
	}
	panel.indicator.Value = 0.5
	panel.page.Value = 1
	panel.hover.Value = 0
	panel.easing.Value = "Ease in-out"
	ops.Reset()
	_, got = panel.layout(gtx)
	if got.indicator != 300*time.Millisecond || got.page != 600*time.Millisecond || got.hover != 0 || got.easing != "Ease in-out" {
		t.Fatalf("unexpected debug motion: %+v", got)
	}
	panel.reset.Click()
	ops.Reset()
	_, got = panel.layout(gtx)
	if got != choice {
		t.Fatalf("reset motion = %+v, want %+v", got, choice)
	}
}
