package nativeui

import (
	"image"
	"net/http"
	"strconv"
	"testing"
	"time"

	"bssvisuals/internal/appearance"
	"bssvisuals/internal/webui"
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestHUDGeometry(t *testing.T) {
	size := hudOverlaySize{W: 172, H: 38}
	if hudAllowedPosition(100, 300, size) {
		t.Fatal("inventory zone should reject overlay")
	}
	if !hudAllowedPosition(900, 300, size) {
		t.Fatal("free scene area should allow overlay")
	}
	if hudAllowedPosition(-1, 0, size) || hudAllowedPosition(appearance.HUDWidth-171, 0, size) {
		t.Fatal("bounds should reject overlay")
	}

	none := [appearance.BuffCount]bool{}
	if got := hudBuffOverlaySize(none, 100); got != (hudOverlaySize{W: 189, H: 33}) {
		t.Fatalf("empty buff selection size = %+v", got)
	}
	all := [appearance.BuffCount]bool{true, true, true, true, true}
	if got := hudBuffOverlaySize(all, 100); got.H != 33*appearance.BuffCount {
		t.Fatalf("full buff selection size = %+v", got)
	}
	if len(hudVisibleBuffRows(none)) != 1 || hudVisibleBuffRows(none)[0].icon != 2 {
		t.Fatalf("empty buff selection rows = %+v", hudVisibleBuffRows(none))
	}
	rows := hudVisibleBuffRows(all)
	if len(rows) != appearance.BuffCount {
		t.Fatalf("full buff selection rows = %+v", rows)
	}
	for i, want := range []int{0, 1, 2, 3, 5} {
		if rows[i].icon != want {
			t.Fatalf("buff row %d icon = %d, want %d", i, rows[i].icon, want)
		}
	}

	state := appearance.Watermark{Top: appearance.DefaultWatermarkTop}
	if got := resolvedHUDPosition(hudOverlayWatermark, state, size); got != (hudPoint{X: 874, Y: 100}) {
		t.Fatalf("default watermark position = %+v", got)
	}
	if got := resolvedHUDPosition(hudOverlayBuff, state, size); got != (hudPoint{X: 960, Y: 540}) {
		t.Fatalf("default buff position = %+v", got)
	}
	state.WatermarkPosition = appearance.HUDPosition{Custom: true, X: 100, Y: 300}
	if got := resolvedHUDPosition(hudOverlayWatermark, state, size); got == (hudPoint{X: 100, Y: 300}) || !hudAllowedPosition(got.X, got.Y, size) {
		t.Fatalf("invalid custom position did not resolve outside zones: %+v", got)
	}

	centerX := (int32(appearance.HUDWidth) - size.W) / 2
	centerY := (int32(appearance.HUDHeight) - size.H) / 2
	snapped := hudDraggedPoint(hudPoint{X: centerX - 20, Y: centerY - 20}, 14, 20, appearance.HUDWidth, appearance.HUDHeight, size)
	if snapped != (hudPoint{X: centerX, Y: centerY}) {
		t.Fatalf("center snap = %+v, want (%d, %d)", snapped, centerX, centerY)
	}
	unsnapped := hudDraggedPoint(hudPoint{X: centerX - 20, Y: centerY - 20}, 35, 20, appearance.HUDWidth, appearance.HUDHeight, size)
	if unsnapped != (hudPoint{X: centerX + 15, Y: centerY}) {
		t.Fatalf("drag outside snap = %+v", unsnapped)
	}
}

func hudAllowedTestPoint(size hudOverlaySize, avoid ...hudPoint) hudPoint {
	for y := int32(0); y+size.H <= appearance.HUDHeight; y += 17 {
		for x := int32(0); x+size.W <= appearance.HUDWidth; x += 19 {
			point := hudPoint{X: x, Y: y}
			if !hudAllowedPosition(x, y, size) {
				continue
			}
			skip := false
			for _, other := range avoid {
				if point == other {
					skip = true
					break
				}
			}
			if !skip {
				return point
			}
		}
	}
	return hudPoint{}
}

func TestHUDColumnWidths(t *testing.T) {
	for _, test := range []struct {
		width, gap, left, right int
	}{
		{1048, 12, 621, 415},
		{672, 12, 396, 264},
	} {
		left, right := hudColumnWidths(test.width, test.gap)
		if left != test.left || right != test.right {
			t.Fatalf("hudColumnWidths(%d, %d) = %d, %d; want %d, %d", test.width, test.gap, left, right, test.left, test.right)
		}
	}
}

func TestHUDSelectorMotion(t *testing.T) {
	s := newShell(nil)
	s.motion.easing = "Linear"
	e := &s.hudUI
	e.state = appearance.Watermark{
		Visible:   true,
		BuffPanel: appearance.BuffPanelSettings{Enabled: true},
	}
	var ops op.Ops
	start := time.Unix(100, 0)
	gtx := layout.Context{
		Ops: &ops, Now: start, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(808, 120)),
	}
	frame := func(at time.Duration) (float32, float32) {
		ops.Reset()
		gtx.Now = start.Add(at)
		s.hudElementSelector(gtx)
		return e.selectorMotion[0].value(gtx.Now), e.selectorMotion[1].value(gtx.Now)
	}
	frame(0)
	e.selected = hudOverlayBuff
	if wm, buff := frame(time.Millisecond); wm != 1 || buff != 0 {
		t.Fatalf("selector highlight jumped: %v, %v", wm, buff)
	}
	if wm, buff := frame(61 * time.Millisecond); wm != .5 || buff != .5 {
		t.Fatalf("selector highlight midpoint: %v, %v", wm, buff)
	}
	e.selected = hudOverlayWatermark
	if wm, buff := frame(61 * time.Millisecond); wm != .5 || buff != .5 {
		t.Fatalf("rapid selector switch jumped: %v, %v", wm, buff)
	}
	if wm, buff := frame(181 * time.Millisecond); wm != 1 || buff != 0 {
		t.Fatalf("selector highlight did not settle: %v, %v", wm, buff)
	}
	s.motion.enabled = false
	e.selected = hudOverlayBuff
	if wm, buff := frame(182 * time.Millisecond); wm != 0 || buff != 1 {
		t.Fatalf("selector animations disabled: %v, %v", wm, buff)
	}
}

func TestHUDTransitionMotion(t *testing.T) {
	s := newShell(nil)
	s.motion.easing = "Linear"
	e := &s.hudUI
	e.state = appearance.Watermark{
		Visible: true,
		BuffPanel: appearance.BuffPanelSettings{
			Enabled: true,
		},
		WatermarkPosition: appearance.HUDPosition{Custom: true, X: 900, Y: 200},
		BuffPosition:      appearance.HUDPosition{Custom: true, X: 700, Y: 400},
		Scale:             100, Opacity: 100, BuffScale: 130, BuffOpacity: 50,
	}
	e.watermarkSize = hudOverlaySize{W: 172, H: 38}
	e.buffSize = hudOverlaySize{W: 189, H: 33}
	hudSliderSet(&e.buffScale.value, 130, hudScaleMin, hudScaleMax)
	hudSliderSet(&e.buffOpacity.value, 50, hudOpacityMin, hudOpacityMax)
	e.selected = hudOverlayWatermark

	var ops op.Ops
	start := time.Unix(100, 0)
	gtx := layout.Context{
		Ops: &ops, Now: start, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(808, 600)),
	}
	frame := func(at time.Duration, switching bool) {
		ops.Reset()
		gtx.Now = start.Add(at)
		s.updateHUDOutlineMotion(gtx)
		s.updateHUDDisplayMotion(gtx, switching)
	}
	frame(0, false)
	e.selected = hudOverlayBuff
	frame(time.Millisecond, true)
	if wm, buff := e.outlineFade[0].value(gtx.Now), e.outlineFade[1].value(gtx.Now); wm != 1 || buff != 0 {
		t.Fatalf("outline fade jumped: %v, %v", wm, buff)
	}
	if e.scaleDisplay.value(gtx.Now) != 100 || e.xDisplay.value(gtx.Now) != 900 {
		t.Fatalf("display values jumped immediately: scale=%v x=%v", e.scaleDisplay.value(gtx.Now), e.xDisplay.value(gtx.Now))
	}
	frame(61*time.Millisecond, false)
	if wm, buff := e.outlineFade[0].value(gtx.Now), e.outlineFade[1].value(gtx.Now); wm != .5 || buff != .5 {
		t.Fatalf("outline fade midpoint: %v, %v", wm, buff)
	}
	if scale := e.scaleDisplay.value(gtx.Now); scale < 114.9 || scale > 115.1 {
		t.Fatalf("scale midpoint = %v, want 115", scale)
	}
	if opacity := e.opacityDisplay.value(gtx.Now); opacity < 74.9 || opacity > 75.1 {
		t.Fatalf("opacity midpoint = %v, want 75", opacity)
	}
	if x, y := e.xDisplay.value(gtx.Now), e.yDisplay.value(gtx.Now); x != 800 || y != 300 {
		t.Fatalf("coordinate midpoint = %v, %v; want 800, 300", x, y)
	}
	e.selected = hudOverlayWatermark
	frame(61*time.Millisecond, true)
	if scale := e.scaleDisplay.value(gtx.Now); scale < 114.9 || scale > 115.1 {
		t.Fatalf("rapid switch jumped: scale=%v", scale)
	}
	frame(181*time.Millisecond, false)
	if wm, buff := e.outlineFade[0].value(gtx.Now), e.outlineFade[1].value(gtx.Now); wm != 1 || buff != 0 {
		t.Fatalf("outline fade did not settle: %v, %v", wm, buff)
	}
	if e.scaleDisplay.value(gtx.Now) != 100 || e.opacityDisplay.value(gtx.Now) != 100 {
		t.Fatalf("slider display did not settle: scale=%v opacity=%v", e.scaleDisplay.value(gtx.Now), e.opacityDisplay.value(gtx.Now))
	}
	if x, y := e.xDisplay.value(gtx.Now), e.yDisplay.value(gtx.Now); x != 900 || y != 200 {
		t.Fatalf("coordinate display did not settle: %v, %v", x, y)
	}
	s.motion.enabled = false
	e.selected = hudOverlayBuff
	frame(182*time.Millisecond, true)
	if wm, buff := e.outlineFade[0].value(gtx.Now), e.outlineFade[1].value(gtx.Now); wm != 0 || buff != 1 {
		t.Fatalf("outline with animations disabled: %v, %v", wm, buff)
	}
	if e.scaleDisplay.value(gtx.Now) != 130 || e.xDisplay.value(gtx.Now) != 700 {
		t.Fatalf("display with animations disabled: scale=%v x=%v", e.scaleDisplay.value(gtx.Now), e.xDisplay.value(gtx.Now))
	}
}

func TestHUDEditorSelector(t *testing.T) {
	dir := t.TempDir()
	settings, err := webui.Start("", nil, 100, nil, nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer settings.Close()
	s := newShell(nil)
	s.watermarkUI.connection = WatermarkConnection{Read: settings.Watermark, URL: settings.URL()}
	s.openFeature(1, "visuals/hud")
	var ops op.Ops
	gtx := layout.Context{
		Ops: &ops, Now: time.Unix(100, 0),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(1040, 620)),
	}
	e := &s.hudUI
	save := func(change map[string]any) {
		t.Helper()
		var state appearance.Watermark
		if err := s.watermarkUI.connection.request(http.MethodPut, "/api/watermark", change, &state); err != nil {
			t.Fatal(err)
		}
	}
	s.update(gtx)
	if e.selected != hudOverlayWatermark {
		t.Fatalf("initial selection = %q", e.selected)
	}
	e.buffTab.Click()
	s.update(gtx)
	if e.selected != hudOverlayWatermark {
		t.Fatalf("disabled Buff Panel changed selection to %q", e.selected)
	}

	save(map[string]any{"buffPanel": map[string]any{"enabled": true}})
	s.update(gtx)
	e.buffTab.Click()
	s.update(gtx)
	if e.selected != hudOverlayBuff {
		t.Fatalf("selected after enabling and clicking Buff Panel = %q", e.selected)
	}

	save(map[string]any{"visible": false})
	s.update(gtx)
	if e.selected != hudOverlayBuff {
		t.Fatalf("disabled Watermark did not hand selection to Buff Panel: %q", e.selected)
	}
	if got := e.orderedOverlays(); got != [2]string{hudOverlayBuff, hudOverlayWatermark} {
		t.Fatalf("disabled Watermark order = %v", got)
	}
	e.watermarkTab.Click()
	s.update(gtx)
	if e.selected != hudOverlayBuff {
		t.Fatalf("disabled Watermark click changed selection to %q", e.selected)
	}

	save(map[string]any{"buffPanel": map[string]any{"enabled": false}})
	s.update(gtx)
	if e.selected != "" {
		t.Fatalf("both disabled selection = %q, want empty", e.selected)
	}
	if e.overlayEnabled(hudOverlayWatermark) || e.overlayEnabled(hudOverlayBuff) {
		t.Fatal("both overlays should be disabled")
	}
	before := settings.Watermark()
	if s.saveHUDPosition(hudOverlayWatermark, hudPoint{X: 900, Y: 300}) ||
		s.saveHUDPosition(hudOverlayBuff, hudPoint{X: 900, Y: 300}) {
		t.Fatal("disabled overlay position was saved")
	}
	if settings.Watermark().WatermarkPosition != before.WatermarkPosition ||
		settings.Watermark().BuffPosition != before.BuffPosition {
		t.Fatal("disabled overlay save mutated state")
	}

	save(map[string]any{"visible": true})
	s.update(gtx)
	if e.selected != hudOverlayWatermark {
		t.Fatalf("selection after re-enabling Watermark = %q", e.selected)
	}
	if got := e.orderedOverlays(); got != [2]string{hudOverlayWatermark, hudOverlayBuff} {
		t.Fatalf("enabled/disabled order = %v", got)
	}

	save(map[string]any{"buffPanel": map[string]any{"enabled": true}})
	e.buffTab.Click()
	s.update(gtx)
	if e.selected != hudOverlayBuff {
		t.Fatalf("selection after enabling Buff Panel = %q", e.selected)
	}
	save(map[string]any{"visible": false, "buffPanel": map[string]any{"enabled": false}})
	s.update(gtx)
	if e.selected != "" {
		t.Fatalf("both disabled selection = %q, want empty", e.selected)
	}
	if e.orderedOverlays() != [2]string{hudOverlayWatermark, hudOverlayBuff} {
		t.Fatalf("both disabled order = %v", e.orderedOverlays())
	}
}

func TestHUDEditorSharedSettings(t *testing.T) {
	dir := t.TempDir()
	settings, err := webui.Start("", nil, 100, nil, nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer settings.Close()
	s := newShell(nil)
	s.watermarkUI.connection = WatermarkConnection{Read: settings.Watermark, URL: settings.URL()}
	var initial appearance.Watermark
	if err := s.watermarkUI.connection.request(http.MethodPut, "/api/watermark", map[string]any{"buffPanel": map[string]any{"enabled": true}}, &initial); err != nil {
		t.Fatal(err)
	}
	s.openFeature(1, "visuals/hud")
	e := &s.hudUI

	var ops op.Ops
	var router input.Router
	now := time.Unix(100, 0)
	frame := func() {
		ops.Reset()
		gtx := layout.Context{
			Ops: &ops, Source: router.Source(), Now: now,
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(1040, 620)),
		}
		s.update(gtx)
		s.layout(gtx)
		router.Frame(&ops)
		now = now.Add(16 * time.Millisecond)
	}
	frame()
	frame()
	if e.watermarkSize.W <= 0 || e.sceneWidth <= 0 {
		t.Fatalf("scene was not measured: watermark=%+v scene=%vx%v", e.watermarkSize, e.sceneWidth, e.sceneHeight)
	}
	wmPoint := resolvedHUDPosition(hudOverlayWatermark, settings.Watermark(), e.sizeFor(hudOverlayWatermark))
	if e.watermarkX.Text() != strconv.Itoa(int(wmPoint.X)) || e.watermarkY.Text() != strconv.Itoa(int(wmPoint.Y)) {
		t.Fatalf("watermark fields = %q,%q want %d,%d", e.watermarkX.Text(), e.watermarkY.Text(), wmPoint.X, wmPoint.Y)
	}

	wmSize := e.sizeFor(hudOverlayWatermark)
	centerX := (int32(appearance.HUDWidth) - wmSize.W) / 2
	wmTarget := hudAllowedTestPoint(wmSize, wmPoint, hudPoint{X: centerX, Y: wmPoint.Y})
	e.watermarkX.SetText(strconv.Itoa(int(wmTarget.X)))
	e.watermarkY.SetText(strconv.Itoa(int(wmTarget.Y)))
	s.commitHUDCoordinates(hudOverlayWatermark, e.fields())
	saved := settings.Watermark().WatermarkPosition
	wantCenterX := wmTarget.X == centerX
	if !saved.Custom || saved.X != wmTarget.X || saved.Y != wmTarget.Y || saved.CenterX != wantCenterX {
		t.Fatalf("saved watermark position = %+v, want %+v", saved, wmTarget)
	}
	beforeInvalid := settings.Watermark().WatermarkPosition
	if s.saveHUDPosition(hudOverlayWatermark, hudPoint{X: 100, Y: 300}) {
		t.Fatal("position inside protected zone was saved")
	}
	if settings.Watermark().WatermarkPosition != beforeInvalid || !e.invalid || e.status != hudPlacementInvalid {
		t.Fatalf("invalid save changed state or status: %+v %q", settings.Watermark().WatermarkPosition, e.status)
	}

	bfSize := e.sizeFor(hudOverlayBuff)
	bfTarget := hudAllowedTestPoint(bfSize, resolvedHUDPosition(hudOverlayBuff, settings.Watermark(), bfSize))
	if !s.saveHUDPosition(hudOverlayBuff, bfTarget) {
		t.Fatalf("valid buff position failed: %s", e.status)
	}
	savedBuff := settings.Watermark().BuffPosition
	if !savedBuff.Custom || savedBuff.X != bfTarget.X || savedBuff.Y != bfTarget.Y {
		t.Fatalf("saved buff position = %+v, want %+v", savedBuff, bfTarget)
	}

	e.watermarkScale.value.Value = (130 - hudScaleMin) / float32(hudScaleMax-hudScaleMin)
	e.watermarkScale.interacting = true
	e.watermarkScale.dirty = true
	gtx := layout.Context{}
	s.update(gtx)
	if got := settings.Watermark().Scale; got != 130 {
		t.Fatalf("slider scale = %d, want 130", got)
	}
	if e.watermarkScale.dirty || e.watermarkScale.interacting {
		t.Fatal("slider interaction did not finish")
	}
	e.buffOpacity.value.Value = 0.4
	e.buffOpacity.interacting = true
	e.buffOpacity.dirty = true
	s.update(gtx)
	if got := settings.Watermark().BuffOpacity; got != 40 {
		t.Fatalf("slider opacity = %d, want 40", got)
	}
	expected := settings.Watermark()
	settings.Close()
	reopened, err := webui.Start("", nil, 100, nil, nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if got := reopened.Watermark(); got.Scale != expected.Scale || got.BuffOpacity != expected.BuffOpacity ||
		got.WatermarkPosition != expected.WatermarkPosition ||
		got.BuffPosition != expected.BuffPosition {
		t.Fatalf("reopened HUD settings = %+v, want %+v", got, expected)
	}
}

func TestHUDEditorLayout(t *testing.T) {
	for _, size := range []image.Point{{X: 900, Y: 480}, {X: 1040, Y: 620}} {
		s := newShell(nil)
		s.openFeature(1, "visuals/hud")
		var ops op.Ops
		gtx := layout.Context{
			Ops: &ops, Now: time.Unix(100, 0),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size),
		}
		s.update(gtx)
		if got := s.layout(gtx).Size; got != size {
			t.Fatalf("HUD editor window %v = %v", size, got)
		}
		if s.hudUI.sceneWidth <= 0 || s.hudUI.watermarkSize.W <= 0 {
			t.Fatalf("HUD editor scene not rendered at %v: %v %+v", size, s.hudUI.sceneWidth, s.hudUI.watermarkSize)
		}
	}
}

func TestHUDOverlayDrag(t *testing.T) {
	dir := t.TempDir()
	settings, err := webui.Start("", nil, 100, nil, nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer settings.Close()
	s := newShell(nil)
	s.watermarkUI.connection = WatermarkConnection{Read: settings.Watermark, URL: settings.URL()}
	s.openFeature(1, "visuals/hud")
	var ops op.Ops
	var router input.Router
	frame := func() {
		ops.Reset()
		ctx := layout.Context{
			Ops: &ops, Source: router.Source(), Now: time.Now(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(416, 234)),
		}
		s.updateHUDEditor(ctx)
		s.hudScene(ctx)
		router.Frame(&ops)
	}
	frame()
	frame()
	e := &s.hudUI
	origin := e.displayPoint(hudOverlayWatermark)
	size := e.sizeFor(hudOverlayWatermark)
	sx, sy := 416.0/float32(appearance.HUDWidth), 234.0/float32(appearance.HUDHeight)
	start := f32.Pt(float32(origin.X+size.W/2)*sx, float32(origin.Y+size.H/2)*sy)
	end := f32.Pt(start.X+30, start.Y+20)
	want := hudDraggedPoint(origin, 30, 20, 416, 234, size)
	if !hudAllowedPosition(want.X, want.Y, size) {
		t.Fatalf("test drag target is not allowed: %+v", want)
	}

	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: start})
	frame()
	if e.dragKey != hudOverlayWatermark {
		t.Fatalf("drag did not start: %q", e.dragKey)
	}
	router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: end})
	frame()
	if e.dragPoint != want || e.status != hudPlacementRelease {
		t.Fatalf("drag point = %+v status %q, want %+v", e.dragPoint, e.status, want)
	}
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: end})
	frame()
	saved := settings.Watermark().WatermarkPosition
	if !saved.Custom || saved.X != want.X || saved.Y != want.Y || e.status != hudPlacementSaved {
		t.Fatalf("drag save = %+v status %q, want %+v", saved, e.status, want)
	}
}

func TestHUDSliderPointer(t *testing.T) {
	dir := t.TempDir()
	settings, err := webui.Start("", nil, 100, nil, nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer settings.Close()
	s := newShell(nil)
	s.watermarkUI.connection = WatermarkConnection{Read: settings.Watermark, URL: settings.URL()}
	s.openFeature(1, "visuals/hud")
	slider := &s.hudUI.watermarkScale
	var ops op.Ops
	var router input.Router
	frame := func() {
		ops.Reset()
		ctx := layout.Context{
			Ops: &ops, Source: router.Source(), Now: time.Now(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(320, 64)),
		}
		s.updateHUDSlider(ctx, slider, "scale", true, settings.Watermark().Scale, hudScaleMin, hudScaleMax)
		s.hudSliderControl(ctx, "Size", "1.00×", slider.value.Value, &slider.value)
		router.Frame(&ops)
	}
	frame()
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(96, 24)})
	frame()
	if settings.Watermark().Scale != 100 {
		t.Fatalf("scale saved while dragging: %d", settings.Watermark().Scale)
	}
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(96, 24)})
	frame()
	frame()
	if got := settings.Watermark().Scale; got == 100 || got < hudScaleMin || got > hudScaleMax {
		t.Fatalf("pointer slider scale = %d", got)
	}
}
