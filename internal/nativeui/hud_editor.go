package nativeui

import (
	"fmt"
	"image"
	"net/http"
	"strconv"
	"strings"

	"bssvisuals/internal/appearance"
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/gesture"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const (
	hudPlacementDefault     = "Drag an overlay or edit X / Y and press Enter. Red areas are reserved for game controls."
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

type hudEditor struct {
	state    appearance.Watermark
	active   bool
	selected string
	status   string
	invalid  bool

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
}

func newHUDEditor() hudEditor {
	e := hudEditor{
		selected: hudOverlayWatermark,
		status:   hudPlacementDefault,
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
	if e.watermarkSize.W <= 0 || e.watermarkSize.H <= 0 {
		e.watermarkSize = hudOverlaySize{W: hudDefaultWatermarkWidth, H: hudDefaultWatermarkHeight}
	}
	s.updateHUDSlider(gtx, &e.watermarkScale, "scale", e.state.Scale, hudScaleMin, hudScaleMax)
	s.updateHUDSlider(gtx, &e.watermarkOpacity, "opacity", e.state.Opacity, hudOpacityMin, hudOpacityMax)
	s.updateHUDSlider(gtx, &e.buffScale, "buffScale", e.state.BuffScale, hudScaleMin, hudScaleMax)
	s.updateHUDSlider(gtx, &e.buffOpacity, "buffOpacity", e.state.BuffOpacity, hudOpacityMin, hudOpacityMax)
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
		focused := gtx.Focused(field.editor)
		wasFocused := e.fieldFocus[i]
		e.fieldFocus[i] = focused
		if focused {
			e.selected = field.key
		}
		if submit && e.dragKey == "" {
			s.commitHUDCoordinates(field.key, fields)
		}
		if wasFocused && !focused && e.dragKey == "" {
			s.commitHUDCoordinates(field.key, fields)
		}
		if !focused {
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
	}
}

func (s *shell) finishHUDEditor(gtx layout.Context) {
	e := &s.hudUI
	if !e.active {
		return
	}
	idle := layout.Context{}
	s.updateHUDSlider(idle, &e.watermarkScale, "scale", e.state.Scale, hudScaleMin, hudScaleMax)
	s.updateHUDSlider(idle, &e.watermarkOpacity, "opacity", e.state.Opacity, hudOpacityMin, hudOpacityMax)
	s.updateHUDSlider(idle, &e.buffScale, "buffScale", e.state.BuffScale, hudScaleMin, hudScaleMax)
	s.updateHUDSlider(idle, &e.buffOpacity, "buffOpacity", e.state.BuffOpacity, hudOpacityMin, hudOpacityMax)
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

func (s *shell) updateHUDSlider(gtx layout.Context, slider *hudSlider, field string, saved, lo, hi int) {
	e := &s.hudUI
	changed := slider.value.Update(gtx)
	dragging := slider.value.Dragging()
	value := hudSliderValue(slider.value.Value, lo, hi)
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
	if e.dragKey != "" {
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
	e := &s.hudUI
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.label(gtx, "HUD Editor", 24, font.Bold, black.text)
		}), gap(14),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return watermarkColumns(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.hudCard(gtx, e.selected == hudOverlayWatermark, func(gtx layout.Context) layout.Dimensions {
								return s.hudPositionCard(gtx, hudOverlayWatermark)
							})
						}), gap(12),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.hudCard(gtx, e.selected == hudOverlayBuff, func(gtx layout.Context) layout.Dimensions {
								return s.hudPositionCard(gtx, hudOverlayBuff)
							})
						}))
				},
				s.hudPreviewCard)
		}))
}

func (s *shell) hudCard(gtx layout.Context, selected bool, content layout.Widget) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	border := black.border
	if selected {
		border = blendColor(black.border, black.accent, 0.45)
	}
	return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Min
		fillRounded(gtx, size, 12, border)
		inner := image.Rect(1, 1, size.X-1, size.Y-1)
		paint.FillShape(gtx.Ops, black.surface, clip.UniformRRect(inner, gtx.Dp(11)).Op(gtx.Ops))
		return layout.Dimensions{Size: size}
	}, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(16).Layout(gtx, content)
	})
}

func (s *shell) hudPositionCard(gtx layout.Context, key string) layout.Dimensions {
	e := &s.hudUI
	fields := e.fields()
	var xEditor, yEditor *widget.Editor
	var scaleSlider, opacitySlider *hudSlider
	title := "Watermark"
	if key == hudOverlayBuff {
		title = "Buff panel"
		xEditor, yEditor = fields[2].editor, fields[3].editor
		scaleSlider, opacitySlider = &e.buffScale, &e.buffOpacity
	} else {
		xEditor, yEditor = fields[0].editor, fields[1].editor
		scaleSlider, opacitySlider = &e.watermarkScale, &e.watermarkOpacity
	}
	scale := hudSliderValue(scaleSlider.value.Value, hudScaleMin, hudScaleMax)
	opacity := hudSliderValue(opacitySlider.value.Value, hudOpacityMin, hudOpacityMax)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.cardHeading(gtx, title)
		}), gap(12),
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
			return s.hudSliderControl(gtx, "Size", fmt.Sprintf("%.2f×", float64(scale)/100), &scaleSlider.value)
		}), gap(8),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.hudSliderControl(gtx, "Opacity", fmt.Sprintf("%d%%", opacity), &opacitySlider.value)
		}))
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

func (s *shell) hudSliderControl(gtx layout.Context, name, value string, slider *widget.Float) layout.Dimensions {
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
			style := material.Slider(s.theme, slider)
			style.Color = black.text
			style.FingerSize = unit.Dp(20)
			return style.Layout(gtx)
		}))
}

func (s *shell) hudPreviewCard(gtx layout.Context) layout.Dimensions {
	e := &s.hudUI
	return s.hudCard(gtx, false, func(gtx layout.Context) layout.Dimensions {
		statusColor := black.muted
		if e.invalid {
			statusColor = rgb(0xf19a91)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(12)}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return s.cardHeading(gtx, "HUD editor")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, "1919 × 1079 reference", 12, font.Normal, black.muted)
					}))
			}), gap(10),
			layout.Rigid(s.hudScene), gap(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, e.status, 12, font.Normal, statusColor)
			}))
	})
}
