package nativeui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bssvisuals/internal/appearance"
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/gesture"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

const (
	hudPlacementDefault     = "Drag an overlay or edit X / Y. Red areas are reserved for game controls."
	hudPlacementSaving      = "Saving position…"
	hudPlacementSaved       = "Position saved."
	hudPlacementSaveFailed  = "Could not save this position."
	hudPlacementInvalid     = "The overlay must fit outside the red zones."
	hudPlacementDragInvalid = "Protected area or outside the screen."
	hudPlacementRelease     = "Release to save this position."
)

type hudSlider struct {
	value       widget.Float
	dirty       bool
	interacting bool
}

type hudField struct {
	editor *widget.Editor
	key    string
	xAxis  bool
}

var hudSelectorAccent = rgb(appearance.AccentRGB(appearance.AccentHoney))

type hudEditor struct {
	state    appearance.Watermark
	active   bool
	selected string
	status   string
	invalid  bool

	watermarkTab, buffTab widget.Clickable
	watermarkIcon         *widget.Icon
	buffIcon              *widget.Icon
	selectorMotion        [2]tween
	selectorHover         [2]tween

	watermarkScale   hudSlider
	watermarkOpacity hudSlider
	buffScale        hudSlider
	buffOpacity      hudSlider

	watermarkX, watermarkY widget.Editor
	buffX, buffY           widget.Editor
	fieldFocus             [4]bool

	dragKey       string
	dragOrigin    hudPoint
	dragStart     f32.Point
	dragPoint     hudPoint
	watermarkDrag gesture.Drag
	buffDrag      gesture.Drag
	sceneClick    widget.Clickable

	watermarkSize hudOverlaySize
	buffSize      hudOverlaySize
	sceneWidth    float32
	sceneHeight   float32

	outlineFade    [2]tween
	scaleDisplay   tween
	opacityDisplay tween
	xDisplay       tween
	yDisplay       tween
	coordSnap      bool
}

func newHUDEditor() hudEditor {
	e := hudEditor{
		selected:      hudOverlayWatermark,
		status:        hudPlacementDefault,
		watermarkIcon: newIcon(icons.ImagePhoto),
		buffIcon:      newIcon(icons.MapsLayers),
	}
	hudSliderSet(&e.watermarkScale.value, 100, hudScaleMin, hudScaleMax)
	hudSliderSet(&e.watermarkOpacity.value, 100, hudOpacityMin, hudOpacityMax)
	hudSliderSet(&e.buffScale.value, 100, hudScaleMin, hudScaleMax)
	hudSliderSet(&e.buffOpacity.value, 100, hudOpacityMin, hudOpacityMax)
	for _, editor := range []*widget.Editor{&e.watermarkX, &e.watermarkY, &e.buffX, &e.buffY} {
		editor.SingleLine = true
		editor.Submit = true
		editor.MaxLen = 4
		editor.Filter = "0123456789"
	}
	return e
}

func (e *hudEditor) fields() [4]hudField {
	return [4]hudField{
		{editor: &e.watermarkX, key: hudOverlayWatermark, xAxis: true},
		{editor: &e.watermarkY, key: hudOverlayWatermark},
		{editor: &e.buffX, key: hudOverlayBuff, xAxis: true},
		{editor: &e.buffY, key: hudOverlayBuff},
	}
}

func (e *hudEditor) overlayEnabled(key string) bool {
	switch key {
	case hudOverlayWatermark:
		return e.state.Visible
	case hudOverlayBuff:
		return e.state.BuffPanel.Enabled
	default:
		return false
	}
}

func (e *hudEditor) orderedOverlays() [2]string {
	order := [2]string{hudOverlayWatermark, hudOverlayBuff}
	if !e.overlayEnabled(order[0]) && e.overlayEnabled(order[1]) {
		order[0], order[1] = order[1], order[0]
	}
	return order
}

func (e *hudEditor) ensureSelection() {
	if e.overlayEnabled(e.selected) {
		return
	}
	for _, key := range e.orderedOverlays() {
		if e.overlayEnabled(key) {
			e.selected = key
			return
		}
	}
	e.selected = ""
}

func hudOverlayIndex(key string) int {
	if key == hudOverlayBuff {
		return 1
	}
	return 0
}

func (e *hudEditor) sizeFor(key string) hudOverlaySize {
	if key == hudOverlayBuff {
		return e.buffSize
	}
	if e.watermarkSize.W > 0 && e.watermarkSize.H > 0 {
		return e.watermarkSize
	}
	return hudOverlaySize{W: hudDefaultWatermarkWidth, H: hudDefaultWatermarkHeight}
}

func (e *hudEditor) displayPoint(key string) hudPoint {
	if e.dragKey == key {
		return e.dragPoint
	}
	return resolvedHUDPosition(key, e.state, e.sizeFor(key))
}

func (e *hudEditor) setStatus(message string, invalid bool) {
	e.status = message
	e.invalid = invalid
}

func (s *shell) updateHUDEditor(gtx layout.Context) {
	e := &s.hudUI
	s.watermarkUI.sync()
	e.state = s.watermarkUI.state
	e.active = true
	previous := e.selected
	e.ensureSelection()
	if e.selected != previous {
		s.clearHUDCoordFields(gtx)
	}
	if e.dragKey != "" && !e.overlayEnabled(e.dragKey) {
		e.dragKey = ""
	}
	selectorChanged := false
	if e.watermarkTab.Clicked(gtx) && e.overlayEnabled(hudOverlayWatermark) {
		s.commitHUDCoordFields(gtx)
		e.selected = hudOverlayWatermark
		selectorChanged = true
	}
	if e.buffTab.Clicked(gtx) && e.overlayEnabled(hudOverlayBuff) {
		s.commitHUDCoordFields(gtx)
		e.selected = hudOverlayBuff
		selectorChanged = true
	}
	if e.watermarkSize.W <= 0 || e.watermarkSize.H <= 0 {
		e.watermarkSize = hudOverlaySize{W: hudDefaultWatermarkWidth, H: hudDefaultWatermarkHeight}
	}
	s.updateHUDSlider(gtx, &e.watermarkScale, "scale", e.state.Visible, e.state.Scale, hudScaleMin, hudScaleMax)
	s.updateHUDSlider(gtx, &e.watermarkOpacity, "opacity", e.state.Visible, e.state.Opacity, hudOpacityMin, hudOpacityMax)
	s.updateHUDSlider(gtx, &e.buffScale, "buffScale", e.state.BuffPanel.Enabled, e.state.BuffScale, hudScaleMin, hudScaleMax)
	s.updateHUDSlider(gtx, &e.buffOpacity, "buffOpacity", e.state.BuffPanel.Enabled, e.state.BuffOpacity, hudOpacityMin, hudOpacityMax)
	e.buffSize = hudBuffOverlaySize(e.state.BuffPanel.Selection(), hudSliderValue(e.buffScale.value.Value, hudScaleMin, hudScaleMax))

	s.hudHandleDrag(gtx, hudOverlayWatermark, &e.watermarkDrag)
	s.hudHandleDrag(gtx, hudOverlayBuff, &e.buffDrag)
	if e.sceneClick.Clicked(gtx) {
		s.commitHUDCoordFields(gtx)
	}

	fields := e.fields()
	for i := range fields {
		field := fields[i]
		submit := false
		for {
			event, ok := field.editor.Update(gtx)
			if !ok {
				break
			}
			if _, ok := event.(widget.SubmitEvent); ok {
				submit = true
			}
		}
		focused := gtx.Focused(field.editor) && e.overlayEnabled(field.key)
		wasFocused := e.fieldFocus[i]
		e.fieldFocus[i] = focused
		if focused && !selectorChanged {
			e.selected = field.key
		}
		if focused && !wasFocused {
			point := e.displayPoint(field.key)
			value := point.Y
			if field.xAxis {
				value = point.X
			}
			text := strconv.FormatInt(int64(value), 10)
			if field.editor.Text() != text {
				field.editor.SetText(text)
			}
		}
		committed := false
		if submit && e.dragKey == "" {
			s.commitHUDCoordinates(field.key, fields)
			committed = true
		}
		if wasFocused && !focused && e.dragKey == "" {
			s.commitHUDCoordinates(field.key, fields)
			committed = true
		}
		if committed {
			e.coordSnap = true
		}
	}
	s.updateHUDOutlineMotion(gtx)
	s.updateHUDDisplayMotion(gtx, e.selected != previous)
	e.coordSnap = false
	for i := range fields {
		field := fields[i]
		if e.fieldFocus[i] {
			continue
		}
		point := e.displayPoint(field.key)
		value := point.Y
		if field.xAxis {
			value = point.X
		}
		if field.key == e.selected && e.overlayEnabled(field.key) {
			if field.xAxis {
				value = int32(math.Round(float64(e.xDisplay.value(gtx.Now))))
			} else {
				value = int32(math.Round(float64(e.yDisplay.value(gtx.Now))))
			}
		}
		text := strconv.FormatInt(int64(value), 10)
		if field.editor.Text() != text {
			field.editor.SetText(text)
		}
	}
}

func (e *hudEditor) selectedFieldFocused() bool {
	if e.selected == "" {
		return false
	}
	fields := e.fields()
	for i, field := range fields {
		if field.key == e.selected && e.fieldFocus[i] {
			return true
		}
	}
	return false
}

func (s *shell) updateHUDOutlineMotion(gtx layout.Context) {
	e := &s.hudUI
	duration := s.motion.duration(s.motion.indicator)
	for _, key := range [2]string{hudOverlayWatermark, hudOverlayBuff} {
		target := float32(0)
		if e.selected == key && e.overlayEnabled(key) {
			target = 1
		}
		e.outlineFade[hudOverlayIndex(key)].set(gtx, target, duration, s.motion.easing)
	}
}

func (s *shell) updateHUDDisplayMotion(gtx layout.Context, switching bool) {
	e := &s.hudUI
	key := e.selected
	if (key != hudOverlayWatermark && key != hudOverlayBuff) || !e.overlayEnabled(key) {
		return
	}
	var scaleSlider, opacitySlider *hudSlider
	if key == hudOverlayBuff {
		scaleSlider, opacitySlider = &e.buffScale, &e.buffOpacity
	} else {
		scaleSlider, opacitySlider = &e.watermarkScale, &e.watermarkOpacity
	}
	base := s.motion.duration(s.motion.indicator)
	durationFor := func(t *tween) time.Duration {
		if switching || t.animating(gtx.Now) {
			return base
		}
		return 0
	}
	scaleDuration := durationFor(&e.scaleDisplay)
	opacityDuration := durationFor(&e.opacityDisplay)
	if scaleSlider.interacting || scaleSlider.value.Dragging() {
		scaleDuration = 0
	}
	if opacitySlider.interacting || opacitySlider.value.Dragging() {
		opacityDuration = 0
	}
	e.scaleDisplay.set(gtx, float32(hudSliderValue(scaleSlider.value.Value, hudScaleMin, hudScaleMax)), scaleDuration, s.motion.easing)
	e.opacityDisplay.set(gtx, float32(hudSliderValue(opacitySlider.value.Value, hudOpacityMin, hudOpacityMax)), opacityDuration, s.motion.easing)
	point := e.displayPoint(key)
	coordDuration := durationFor(&e.xDisplay)
	if durationFor(&e.yDisplay) > coordDuration {
		coordDuration = durationFor(&e.yDisplay)
	}
	if e.dragKey != "" || e.coordSnap || e.selectedFieldFocused() {
		coordDuration = 0
	}
	e.xDisplay.set(gtx, float32(point.X), coordDuration, s.motion.easing)
	e.yDisplay.set(gtx, float32(point.Y), coordDuration, s.motion.easing)
}

func (s *shell) finishHUDEditor(gtx layout.Context) {
	e := &s.hudUI
	if !e.active {
		return
	}
	idle := layout.Context{}
	s.updateHUDSlider(idle, &e.watermarkScale, "scale", e.state.Visible, e.state.Scale, hudScaleMin, hudScaleMax)
	s.updateHUDSlider(idle, &e.watermarkOpacity, "opacity", e.state.Visible, e.state.Opacity, hudOpacityMin, hudOpacityMax)
	s.updateHUDSlider(idle, &e.buffScale, "buffScale", e.state.BuffPanel.Enabled, e.state.BuffScale, hudScaleMin, hudScaleMax)
	s.updateHUDSlider(idle, &e.buffOpacity, "buffOpacity", e.state.BuffPanel.Enabled, e.state.BuffOpacity, hudOpacityMin, hudOpacityMax)
	s.commitHUDCoordFields(gtx)
	e.dragKey = ""
	e.active = false
}

func (s *shell) commitHUDCoordFields(gtx layout.Context) {
	e := &s.hudUI
	fields := e.fields()
	focused := false
	for i := range e.fieldFocus {
		if e.fieldFocus[i] {
			s.commitHUDCoordinates(fields[i].key, fields)
			e.fieldFocus[i] = false
			focused = true
		}
	}
	if focused && gtx.Source.Enabled() {
		gtx.Execute(key.FocusCmd{})
	}
}

func (s *shell) clearHUDCoordFields(gtx layout.Context) {
	e := &s.hudUI
	focused := false
	for i := range e.fieldFocus {
		if e.fieldFocus[i] {
			e.fieldFocus[i] = false
			focused = true
		}
	}
	if focused && gtx.Source.Enabled() {
		gtx.Execute(key.FocusCmd{})
	}
}

func (s *shell) updateHUDSlider(gtx layout.Context, slider *hudSlider, field string, enabled bool, saved, lo, hi int) {
	e := &s.hudUI
	value := hudSliderValue(slider.value.Value, lo, hi)
	if !enabled {
		slider.interacting = false
		slider.dirty = false
		if value != saved {
			hudSliderSet(&slider.value, saved, lo, hi)
		}
		return
	}
	changed := slider.value.Update(gtx)
	dragging := slider.value.Dragging()
	value = hudSliderValue(slider.value.Value, lo, hi)
	if changed || dragging {
		s.commitHUDCoordFields(gtx)
		if value != saved {
			slider.dirty = true
		}
		slider.interacting = true
		return
	}
	if slider.interacting || slider.dirty {
		if value != saved {
			var state appearance.Watermark
			if err := s.watermarkUI.connection.request(http.MethodPut, "/api/watermark", map[string]any{field: value}, &state); err != nil {
				e.setStatus(err.Error(), true)
				hudSliderSet(&slider.value, saved, lo, hi)
			} else {
				e.state = state
			}
		}
		slider.interacting = false
		slider.dirty = false
		return
	}
	if value != saved {
		hudSliderSet(&slider.value, saved, lo, hi)
	}
}

func (s *shell) hudHandleDrag(gtx layout.Context, key string, drag *gesture.Drag) {
	e := &s.hudUI
	if !e.overlayEnabled(key) {
		if e.dragKey == key {
			e.dragKey = ""
		}
		return
	}
	for {
		event, ok := drag.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !ok {
			break
		}
		switch event.Kind {
		case pointer.Press:
			s.commitHUDCoordFields(gtx)
			e.selected = key
			e.dragKey = key
			origin := resolvedHUDPosition(key, e.state, e.sizeFor(key))
			e.dragOrigin = origin
			e.dragPoint = origin
			e.dragStart = event.Position
		case pointer.Drag:
			if e.dragKey != key || e.sceneWidth <= 0 || e.sceneHeight <= 0 {
				continue
			}
			size := e.sizeFor(key)
			point := hudDraggedPoint(
				e.dragOrigin,
				event.Position.X-e.dragStart.X,
				event.Position.Y-e.dragStart.Y,
				e.sceneWidth,
				e.sceneHeight,
				size,
			)
			e.dragPoint = point
			invalid := !hudAllowedPosition(point.X, point.Y, size)
			if invalid {
				e.setStatus(hudPlacementDragInvalid, true)
			} else {
				e.setStatus(hudPlacementRelease, false)
			}
		case pointer.Release:
			if e.dragKey != key {
				continue
			}
			point, origin := e.dragPoint, e.dragOrigin
			e.dragKey = ""
			if point != origin {
				s.saveHUDPosition(key, point)
			}
		case pointer.Cancel:
			if e.dragKey == key {
				e.dragKey = ""
			}
		}
	}
}

func absInt32(value int32) int32 {
	if value < 0 {
		return -value
	}
	return value
}

func parseHUDCoordinate(raw string, maximum int32) (int32, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 || int32(value) > maximum {
		return 0, false
	}
	return int32(value), true
}

func (s *shell) commitHUDCoordinates(key string, fields [4]hudField) {
	e := &s.hudUI
	if e.dragKey != "" || !e.overlayEnabled(key) {
		return
	}
	var xEditor, yEditor *widget.Editor
	for _, field := range fields {
		if field.key != key {
			continue
		}
		if field.xAxis {
			xEditor = field.editor
		} else {
			yEditor = field.editor
		}
	}
	if xEditor == nil || yEditor == nil {
		return
	}
	x, okX := parseHUDCoordinate(xEditor.Text(), appearance.HUDWidth-1)
	y, okY := parseHUDCoordinate(yEditor.Text(), appearance.HUDHeight-1)
	if !okX || !okY {
		return
	}
	point := hudPoint{X: x, Y: y}
	if point == e.displayPoint(key) {
		return
	}
	s.saveHUDPosition(key, point)
}

func (s *shell) saveHUDPosition(key string, point hudPoint) bool {
	e := &s.hudUI
	if !e.overlayEnabled(key) {
		return false
	}
	size := e.sizeFor(key)
	if !hudAllowedPosition(point.X, point.Y, size) {
		e.setStatus(hudPlacementInvalid, true)
		return false
	}
	e.setStatus(hudPlacementSaving, false)
	centerX := point.X == (appearance.HUDWidth-size.W)/2
	change := map[string]any{
		key: map[string]any{
			"custom":  true,
			"x":       point.X,
			"y":       point.Y,
			"centerX": centerX,
		},
	}
	var state appearance.Watermark
	if err := s.watermarkUI.connection.request(http.MethodPut, "/api/watermark", change, &state); err != nil {
		e.setStatus(hudPlacementSaveFailed, true)
		return false
	}
	e.state = state
	e.setStatus(hudPlacementSaved, false)
	return true
}

func (s *shell) hudEditorPage(gtx layout.Context, interactive bool) layout.Dimensions {
	if !interactive {
		gtx = gtx.Disabled()
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.label(gtx, "HUD Editor", 24, font.Bold, black.text)
		}), gap(14),
		layout.Rigid(s.hudElementSelector), gap(12),
		layout.Rigid(s.hudEditorColumns))
}

func (s *shell) hudElementSelector(gtx layout.Context) layout.Dimensions {
	e := &s.hudUI
	order := e.orderedOverlays()
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		children := make([]layout.FlexChild, 0, 3)
		for _, key := range order {
			key := key
			button, label, icon := &e.watermarkTab, "Watermark", e.watermarkIcon
			if key == hudOverlayBuff {
				button, label, icon = &e.buffTab, "Buff Panel", e.buffIcon
			}
			index := hudOverlayIndex(key)
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.hudElementButton(gtx, button, label, icon, e.selected == key, e.overlayEnabled(key), &e.selectorMotion[index], &e.selectorHover[index])
			}))
		}
		children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{}
		}))
		return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(8)}.Layout(gtx, children...)
	})
}

func (s *shell) hudElementButton(gtx layout.Context, button *widget.Clickable, label string, icon *widget.Icon, selected, enabled bool, selectionMotion, hoverMotion *tween) layout.Dimensions {
	if !enabled {
		gtx = gtx.Disabled()
	}
	return button.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.LabelOp(label).Add(gtx.Ops)
		semantic.SelectedOp(selected).Add(gtx.Ops)
		semantic.EnabledOp(enabled).Add(gtx.Ops)
		selection, hover := float32(0), float32(0)
		if !enabled {
			selectionMotion.set(gtx, 0, s.motion.duration(s.motion.indicator), s.motion.easing)
			hoverMotion.set(gtx, 0, s.motion.duration(s.motion.hover), s.motion.easing)
		} else {
			if selected {
				selection = 1
			}
			if button.Hovered() || button.Pressed() {
				hover = 1
			}
			selection = selectionMotion.set(gtx, selection, s.motion.duration(s.motion.indicator), s.motion.easing)
			hover = hoverMotion.set(gtx, hover, s.motion.duration(s.motion.hover), s.motion.easing)
		}
		fg := blendColor(black.muted, black.text, selection)
		iconFg := fg
		border := blendColor(blendColor(black.border, black.muted, 0.35), hudSelectorAccent, selection)
		bg := blendColor(blendColor(black.raised, black.hover, hover), blendColor(black.raised, hudSelectorAccent, 0.14), selection)
		if !enabled {
			fg, iconFg = black.muted, black.muted
			border = blendColor(black.border, black.background, 0.35)
			bg = blendColor(black.raised, black.background, 0.45)
		} else {
			fg = blendColor(black.text, hudSelectorAccent, selection)
			iconFg = fg
		}
		return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			fillRounded(gtx, size, 8, border)
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: size}.Inset(1), gtx.Dp(7)).Op(gtx.Ops))
			if gtx.Focused(button) {
				focusOutline(gtx, size, 8, black.muted)
			}
			return layout.Dimensions{Size: size}
		}, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return fixedIcon(gtx, icon, 16, iconFg)
					}), gap(7),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, label, 13, font.Medium, fg)
					}))
			})
		})
	})
}

func hudColumnWidths(width, gapPx int) (int, int) {
	available := width - gapPx
	if available < 0 {
		available = 0
	}
	left := available * 60 / 100
	return left, available - left
}

func (s *shell) hudMeasureCard(gtx layout.Context, width int, widget layout.Widget) int {
	gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, 1<<20)}
	recording := op.Record(gtx.Ops)
	dims := widget(gtx)
	recording.Stop()
	return dims.Size.Y
}

func (s *shell) hudEditorColumns(gtx layout.Context) layout.Dimensions {
	width := gtx.Constraints.Max.X
	if width <= 0 {
		return layout.Dimensions{}
	}
	gapPx := gtx.Dp(12)
	leftWidth, rightWidth := hudColumnWidths(width, gapPx)
	if leftWidth <= 0 || rightWidth <= 0 {
		return layout.Dimensions{}
	}
	leftHeight := s.hudMeasureCard(gtx, leftWidth, s.hudPreviewCard)
	rightHeight := s.hudMeasureCard(gtx, rightWidth, s.hudPropertiesCard)
	height := max(leftHeight, rightHeight)
	if height <= 0 {
		return layout.Dimensions{}
	}
	leftGtx := gtx
	leftGtx.Constraints = layout.Exact(image.Pt(leftWidth, height))
	s.hudPreviewCard(leftGtx)
	offset := op.Offset(image.Pt(leftWidth+gapPx, 0)).Push(gtx.Ops)
	rightGtx := gtx
	rightGtx.Constraints = layout.Exact(image.Pt(rightWidth, height))
	s.hudPropertiesCard(rightGtx)
	offset.Pop()
	return layout.Dimensions{Size: image.Pt(width, height)}
}

func (s *shell) hudPropertiesCard(gtx layout.Context) layout.Dimensions {
	e := &s.hudUI
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.cardHeading(gtx, "Properties")
			}), gap(14),
		}
		if !e.overlayEnabled(e.selected) {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, "No enabled overlays", 12, font.Normal, black.muted)
			}))
		} else {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.hudPositionControls(gtx, e.selected)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (s *shell) hudPositionControls(gtx layout.Context, key string) layout.Dimensions {
	e := &s.hudUI
	fields := e.fields()
	var xEditor, yEditor *widget.Editor
	var scaleSlider, opacitySlider *hudSlider
	if key == hudOverlayBuff {
		xEditor, yEditor = fields[2].editor, fields[3].editor
		scaleSlider, opacitySlider = &e.buffScale, &e.buffOpacity
	} else {
		xEditor, yEditor = fields[0].editor, fields[1].editor
		scaleSlider, opacitySlider = &e.watermarkScale, &e.watermarkOpacity
	}
	scale := max(float32(hudScaleMin), min(float32(hudScaleMax), e.scaleDisplay.value(gtx.Now)))
	opacity := max(float32(hudOpacityMin), min(float32(hudOpacityMax), e.opacityDisplay.value(gtx.Now)))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Gap: gtx.Dp(10)}.Layout(gtx,
				layout.Flexed(0.5, func(gtx layout.Context) layout.Dimensions {
					return s.hudCoordinateField(gtx, "X", xEditor)
				}),
				layout.Flexed(0.5, func(gtx layout.Context) layout.Dimensions {
					return s.hudCoordinateField(gtx, "Y", yEditor)
				}))
		}), gap(10),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.hudSliderControl(gtx, "Size", fmt.Sprintf("%.2f×", float64(scale)/100), hudSliderFraction(scale, hudScaleMin, hudScaleMax), &scaleSlider.value)
		}), gap(8),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.hudSliderControl(gtx, "Opacity", fmt.Sprintf("%d%%", int(math.Round(float64(opacity)))), hudSliderFraction(opacity, hudOpacityMin, hudOpacityMax), &opacitySlider.value)
		}))
}

func hudSliderFraction(value float32, lo, hi int) float32 {
	if hi <= lo {
		return 0
	}
	return max(0, min(1, (value-float32(lo))/float32(hi-lo)))
}

func (s *shell) hudCoordinateField(gtx layout.Context, name string, editor *widget.Editor) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.label(gtx, name, 12, font.Normal, black.muted)
		}), gap(4),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Min
				border := black.border
				if gtx.Focused(editor) {
					border = blendColor(black.border, black.accent, 0.6)
				}
				fillRounded(gtx, size, 5, border)
				paint.FillShape(gtx.Ops, black.raised, clip.UniformRRect(image.Rectangle{Max: size}.Inset(1), gtx.Dp(4)).Op(gtx.Ops))
				return layout.Dimensions{Size: size}
			}, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					style := material.Editor(s.theme, editor, "")
					style.TextSize = 13
					style.Color = black.text
					style.SelectionColor = blendColor(black.raised, black.accent, 0.28)
					return style.Layout(gtx)
				})
			})
		}))
}

func (s *shell) hudSliderControl(gtx layout.Context, name, value string, fraction float32, slider *widget.Float) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, name, 12, font.Medium, black.text)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, value, 12, font.Medium, black.accent)
				}))
		}), gap(4),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(20))
			gtx.Constraints.Max.Y = gtx.Constraints.Min.Y
			return s.hudSlider(gtx, slider, fraction, black.text, 20)
		}))
}

func (s *shell) hudSlider(gtx layout.Context, value *widget.Float, display float32, fg color.NRGBA, fingerSize unit.Dp) layout.Dimensions {
	const (
		trackHeight unit.Dp = 2
		thumbWidth  unit.Dp = 8
		thumbHeight unit.Dp = 16
		thumbRadius unit.Dp = 2
		pointerPad  unit.Dp = 6
	)
	sizeMain := max(gtx.Constraints.Max.X, gtx.Dp(1))
	sizeCross := gtx.Constraints.Max.Y
	if sizeCross <= 0 {
		sizeCross = gtx.Dp(fingerSize)
	}
	track := max(1, gtx.Dp(trackHeight))
	thumbW := max(1, gtx.Dp(thumbWidth))
	thumbH := min(sizeCross, max(gtx.Dp(thumbHeight), 1))
	radius := min(gtx.Dp(thumbRadius), min(thumbW, thumbH)/2)

	centerY := sizeCross / 2
	offset := op.Offset(image.Pt(thumbW/2, 0)).Push(gtx.Ops)
	rec := gtx
	rec.Constraints = layout.Exact(image.Pt(max(1, sizeMain-thumbW), sizeCross))
	value.Layout(rec, layout.Horizontal, pointerPad)
	offset.Pop()

	// Дорожка и бегунок рисуются вручную, при этом widget.Float сохраняет
	// обработку нажатия, перетаскивания и клавиатуры.
	progress := max(0, min(1, display))
	trackStart := thumbW / 2
	trackEnd := max(trackStart, sizeMain-thumbW+thumbW/2)
	thumbX := trackStart + int(math.Round(float64(float32(trackEnd-trackStart)*progress)))
	inactive := color.NRGBA{R: fg.R, G: fg.G, B: fg.B, A: 0x40}
	if !gtx.Enabled() {
		inactive.A = 0x20
	}
	paint.FillShape(gtx.Ops, inactive, clip.UniformRRect(
		image.Rect(thumbX, centerY-track/2, trackEnd, centerY-track/2+track),
		max(0, track/2),
	).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, fg, clip.UniformRRect(
		image.Rect(trackStart, centerY-track/2, thumbX, centerY-track/2+track),
		max(0, track/2),
	).Op(gtx.Ops))
	thumb := image.Rect(thumbX-thumbW/2, centerY-thumbH/2, thumbX-thumbW/2+thumbW, centerY-thumbH/2+thumbH)
	paint.FillShape(gtx.Ops, fg, clip.UniformRRect(thumb, radius).Op(gtx.Ops))
	return layout.Dimensions{Size: image.Pt(sizeMain, sizeCross)}
}

func (s *shell) hudPreviewCard(gtx layout.Context) layout.Dimensions {
	e := &s.hudUI
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		statusColor := black.muted
		if e.invalid {
			statusColor = rgb(0xf19a91)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(12)}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return s.cardHeading(gtx, "HUD Preview")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, "1920 × 1080 reference", 12, font.Normal, black.muted)
					}))
			}), gap(10),
			layout.Rigid(s.hudScene), gap(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, e.status, 12, font.Normal, statusColor)
			}))
	})
}
