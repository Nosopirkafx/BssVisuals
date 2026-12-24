package nativeui

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"bssvisuals/internal/appearance"
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

var (
	hudSceneBackground = rgb(0x19171b)
	hudSceneShape      = rgb(0x54515a)
	hudSceneLabel      = rgb(0xd3cfd7)
	hudSceneZoneFill   = color.NRGBA{R: 0xeb, G: 0x43, B: 0x48, A: 0x47}
	hudSceneZoneBorder = color.NRGBA{R: 0xfc, G: 0x6e, B: 0x70, A: 0x75}
	hudSceneAxis       = color.NRGBA{R: 0xde, G: 0xd9, B: 0xce, A: 0xa6}
	hudSceneInvalid    = rgb(0xff806f)
)

func hudSceneRect(sx, sy, x, y, w, h float32) image.Rectangle {
	return image.Rect(
		int(math.Round(float64(x*sx))),
		int(math.Round(float64(y*sy))),
		int(math.Round(float64((x+w)*sx))),
		int(math.Round(float64((y+h)*sy))),
	)
}

func fillHudSceneRRect(gtx layout.Context, sx, sy, x, y, w, h, rx float32, fg color.NRGBA) {
	rect := hudSceneRect(sx, sy, x, y, w, h)
	if rect.Dx() <= 0 || rect.Dy() <= 0 {
		return
	}
	radius := int(math.Round(float64(rx * min(sx, sy))))
	radius = max(0, min(radius, min(rect.Dx(), rect.Dy())/2))
	paint.FillShape(gtx.Ops, fg, clip.UniformRRect(rect, radius).Op(gtx.Ops))
}

func fillHudSceneCircle(gtx layout.Context, sx, sy, cx, cy, radius float32, fg color.NRGBA) {
	centerX := float64(cx * sx)
	centerY := float64(cy * sy)
	r := float64(radius * min(sx, sy))
	if r <= 0 {
		return
	}
	rect := image.Rect(
		int(math.Round(centerX-r)),
		int(math.Round(centerY-r)),
		int(math.Round(centerX+r)),
		int(math.Round(centerY+r)),
	)
	paint.FillShape(gtx.Ops, fg, clip.Ellipse(rect).Op(gtx.Ops))
}

func (s *shell) recordHudPixelLabel(gtx layout.Context, value string, px float32, weight font.Weight, fg color.NRGBA) (op.CallOp, image.Point) {
	if value == "" || px <= 0 {
		return op.CallOp{}, image.Point{}
	}
	metric := gtx.Metric.PxPerSp
	if metric <= 0 {
		metric = 1
	}
	style := material.Label(s.theme, unit.Sp(px/metric), value)
	style.Font.Weight = weight
	style.Color = fg
	style.MaxLines = 1
	measure := gtx
	measure.Constraints = layout.Constraints{Max: image.Pt(1<<20, 1<<20)}
	recording := op.Record(gtx.Ops)
	dims := style.Layout(measure)
	return recording.Stop(), dims.Size
}

func addHudLabel(gtx layout.Context, call op.CallOp, at image.Point) {
	offset := op.Offset(at).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
}

func (s *shell) paintHudSceneCenteredLabel(gtx layout.Context, value string, center image.Point, px float32, weight font.Weight, fg color.NRGBA) {
	call, size := s.recordHudPixelLabel(gtx, value, px, weight, fg)
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	addHudLabel(gtx, call, image.Pt(center.X-size.X/2, center.Y-size.Y/2))
}

func (s *shell) hudScene(gtx layout.Context) layout.Dimensions {
	e := &s.hudUI
	width := gtx.Constraints.Max.X
	if width <= 0 {
		return layout.Dimensions{}
	}
	height := int(math.Round(float64(width) * float64(appearance.HUDHeight) / float64(appearance.HUDWidth)))
	if height <= 0 {
		return layout.Dimensions{}
	}
	size := image.Pt(width, height)
	gtx.Constraints = layout.Exact(size)
	e.sceneWidth, e.sceneHeight = float32(width), float32(height)
	sx := float32(width) / float32(appearance.HUDWidth)
	sy := float32(height) / float32(appearance.HUDHeight)

	outerRadius := gtx.Dp(8)
	paint.FillShape(gtx.Ops, black.border, clip.UniformRRect(image.Rectangle{Max: size}, outerRadius).Op(gtx.Ops))
	inner := image.Rect(1, 1, size.X-1, size.Y-1)
	rounded := clip.UniformRRect(inner, max(0, outerRadius-1))
	paint.FillShape(gtx.Ops, hudSceneBackground, rounded.Op(gtx.Ops))
	sceneClip := rounded.Push(gtx.Ops)
	defer sceneClip.Pop()

	s.drawHudSceneSchematic(gtx, sx, sy)
	s.drawHudSceneZones(gtx, sx, sy)
	s.drawHudSceneAxes(gtx, width, height)
	if gtx.Source.Enabled() {
		// Нажатие по свободной части сцены снимает фокус с полей X/Y.
		e.sceneClick.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: size}
		})
	}

	wmScale := hudSliderValue(e.watermarkScale.value.Value, hudScaleMin, hudScaleMax)
	wmOpacity := hudSliderValue(e.watermarkOpacity.value.Value, hudOpacityMin, hudOpacityMax)
	bfScale := hudSliderValue(e.buffScale.value.Value, hudScaleMin, hudScaleMax)
	bfOpacity := hudSliderValue(e.buffOpacity.value.Value, hudOpacityMin, hudOpacityMax)

	// Плашка измеряется в эталонных единицах HUD, затем рисуется в масштабе сцены.
	measure := gtx
	measure.Constraints = layout.Constraints{Max: image.Pt(measure.Dp(2048), measure.Dp(200))}
	recording := op.Record(gtx.Ops)
	dims := s.watermarkSurfaceWith(measure, wmScale, wmOpacity, false)
	watermarkCall := recording.Stop()
	metric := gtx.Metric.PxPerDp
	if metric <= 0 {
		metric = 1
	}
	wmSize := hudOverlaySize{
		W: int32(math.Round(float64(dims.Size.X) / float64(metric))),
		H: int32(math.Round(float64(dims.Size.Y) / float64(metric))),
	}
	if wmSize.W <= 0 || wmSize.H <= 0 {
		wmSize = hudOverlaySize{W: hudDefaultWatermarkWidth, H: hudDefaultWatermarkHeight}
	}
	e.watermarkSize = wmSize
	bfSize := hudBuffOverlaySize(e.state.BuffPanel.Selection(), bfScale)
	e.buffSize = bfSize

	wmPoint := resolvedHUDPosition(hudOverlayWatermark, e.state, wmSize)
	wmInvalid := false
	if e.dragKey == hudOverlayWatermark {
		wmPoint = e.dragPoint
		wmInvalid = !hudAllowedPosition(wmPoint.X, wmPoint.Y, wmSize)
	}
	bfPoint := resolvedHUDPosition(hudOverlayBuff, e.state, bfSize)
	bfInvalid := false
	if e.dragKey == hudOverlayBuff {
		bfPoint = e.dragPoint
		bfInvalid = !hudAllowedPosition(bfPoint.X, bfPoint.Y, bfSize)
	}

	wmOrigin := image.Pt(
		int(math.Round(float64(float32(wmPoint.X)*sx))),
		int(math.Round(float64(float32(wmPoint.Y)*sy))),
	)
	offset := op.Offset(wmOrigin).Push(gtx.Ops)
	factor := sx / metric
	if factor > 0 {
		scale := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(factor, factor))).Push(gtx.Ops)
		watermarkCall.Add(gtx.Ops)
		scale.Pop()
	}
	offset.Pop()
	s.hudOverlayOutline(gtx, wmPoint, wmSize, sx, sy, wmInvalid, e.selected == hudOverlayWatermark)

	bfOrigin := image.Pt(
		int(math.Round(float64(float32(bfPoint.X)*sx))),
		int(math.Round(float64(float32(bfPoint.Y)*sy))),
	)
	s.drawHUDBuffPreview(gtx, bfOrigin, e.state, bfScale, bfOpacity, sx, sy, bfSize)
	s.hudOverlayOutline(gtx, bfPoint, bfSize, sx, sy, bfInvalid, e.selected == hudOverlayBuff)

	if gtx.Source.Enabled() {
		wmArea := wmPoint
		if e.dragKey == hudOverlayWatermark {
			wmArea = e.dragOrigin
		}
		s.hudDragArea(gtx, hudOverlayWatermark, wmArea, wmSize, sx, sy, &e.watermarkDrag)
		bfArea := bfPoint
		if e.dragKey == hudOverlayBuff {
			bfArea = e.dragOrigin
		}
		s.hudDragArea(gtx, hudOverlayBuff, bfArea, bfSize, sx, sy, &e.buffDrag)
	}
	return layout.Dimensions{Size: size}
}

func (s *shell) hudDragArea(gtx layout.Context, key string, point hudPoint, size hudOverlaySize, sx, sy float32, drag *gesture.Drag) {
	rect := hudSceneRect(sx, sy, float32(point.X), float32(point.Y), float32(size.W), float32(size.H))
	if rect.Dx() <= 0 || rect.Dy() <= 0 {
		return
	}
	offset := op.Offset(rect.Min).Push(gtx.Ops)
	area := clip.Rect{Max: rect.Size()}.Push(gtx.Ops)
	drag.Add(gtx.Ops)
	if s.hudUI.dragKey == key {
		pointer.CursorGrabbing.Add(gtx.Ops)
	} else {
		pointer.CursorGrab.Add(gtx.Ops)
	}
	area.Pop()
	offset.Pop()
}

func (s *shell) hudOverlayOutline(gtx layout.Context, point hudPoint, size hudOverlaySize, sx, sy float32, invalid, selected bool) {
	if !invalid && !selected {
		return
	}
	rect := hudSceneRect(sx, sy, float32(point.X), float32(point.Y), float32(size.W), float32(size.H))
	if rect.Dx() <= 0 || rect.Dy() <= 0 {
		return
	}
	rect = rect.Inset(-gtx.Dp(3))
	width := gtx.Dp(2)
	fg := black.accent
	if invalid {
		fg = hudSceneInvalid
		width = gtx.Dp(3)
	}
	path := clip.UniformRRect(rect, gtx.Dp(4))
	paint.FillShape(gtx.Ops, fg, clip.Stroke{Path: path.Path(gtx.Ops), Width: float32(width)}.Op())
}

func (s *shell) drawHudSceneSchematic(gtx layout.Context, sx, sy float32) {
	fillHudSceneCircle(gtx, sx, sy, 38, 34, 22, hudSceneShape)
	fillHudSceneRRect(gtx, sx, sy, 68, 12, 96, 44, 22, hudSceneShape)
	fillHudSceneRRect(gtx, sx, sy, 660, 22, 294, 36, 7, hudSceneShape)
	fillHudSceneRRect(gtx, sx, sy, 960, 22, 294, 36, 7, hudSceneShape)
	fillHudSceneCircle(gtx, sx, sy, 1845, 124, 17, hudSceneShape)
	fillHudSceneCircle(gtx, sx, sy, 27, 1051, 14, hudSceneShape)

	drawClipped := func(rect image.Rectangle, draw func()) {
		stack := clip.Rect(rect).Push(gtx.Ops)
		draw()
		stack.Pop()
	}
	drawClipped(hudSceneRect(sx, sy, 0, 58, 380, 38), func() {
		for x := float32(0); x < 380; x += 38 {
			fillHudSceneRRect(gtx, sx, sy, x, 58, 34, 34, 4, hudSceneShape)
		}
	})
	drawClipped(hudSceneRect(sx, sy, 4, 101, 326, 56), func() {
		for x := float32(4); x < 330; x += 56 {
			fillHudSceneRRect(gtx, sx, sy, x, 101, 46, 50, 12, hudSceneShape)
		}
	})
	drawClipped(hudSceneRect(sx, sy, 0, 168, 322, 804), func() {
		for y := float32(168); y < 972; y += 90 {
			fillHudSceneRRect(gtx, sx, sy, 0, y, 322, 82, 5, hudSceneShape)
		}
	})
	drawClipped(hudSceneRect(sx, sy, 702, 936, 400, 40), func() {
		for x := float32(702); x < 1102; x += 40 {
			fillHudSceneCircle(gtx, sx, sy, x+18, 955, 17, hudSceneShape)
		}
	})
	drawClipped(hudSceneRect(sx, sy, 698, 977, 525, 72), func() {
		for x := float32(698); x < 1223; x += 75 {
			fillHudSceneRRect(gtx, sx, sy, x, 977, 69, 69, 13, hudSceneShape)
		}
	})
	drawClipped(hudSceneRect(sx, sy, 1222, 955, 62, 31), func() {
		for x := float32(1222); x < 1284; x += 31 {
			fillHudSceneCircle(gtx, sx, sy, x+14, 969, 13, hudSceneShape)
		}
	})
	drawClipped(hudSceneRect(sx, sy, 1222, 986, 124, 92), func() {
		for y := float32(986); y < 1078; y += 31 {
			for x := float32(1222); x < 1346; x += 31 {
				fillHudSceneCircle(gtx, sx, sy, x+14, y+14, 13, hudSceneShape)
			}
		}
	})

	labelPX := 24 * sx
	for _, label := range []struct {
		text string
		x, y float32
	}{
		{text: "Honey", x: 807, y: 40},
		{text: "Pollen", x: 1107, y: 40},
		{text: "Inventory", x: 161, y: 562},
	} {
		center := image.Pt(
			int(math.Round(float64(label.x*sx))),
			int(math.Round(float64(label.y*sy))),
		)
		s.paintHudSceneCenteredLabel(gtx, label.text, center, labelPX, font.Normal, hudSceneLabel)
	}
}

func (s *shell) drawHudSceneZones(gtx layout.Context, sx, sy float32) {
	for _, zone := range appearance.HUDZones {
		rect := hudSceneRect(sx, sy, float32(zone.Left), float32(zone.Top), float32(zone.Right-zone.Left), float32(zone.Bottom-zone.Top))
		if rect.Dx() <= 0 || rect.Dy() <= 0 {
			continue
		}
		paint.FillShape(gtx.Ops, hudSceneZoneFill, clip.Rect(rect).Op())
		width := max(1, gtx.Dp(1))
		path := clip.UniformRRect(rect, 0)
		paint.FillShape(gtx.Ops, hudSceneZoneBorder, clip.Stroke{Path: path.Path(gtx.Ops), Width: float32(width)}.Op())
	}
}

func (s *shell) drawHudSceneAxes(gtx layout.Context, width, height int) {
	thickness := max(1, gtx.Dp(1))
	const step, dash = 8, 4
	centerX := width / 2
	for y := 0; y < height; y += step {
		paint.FillShape(gtx.Ops, hudSceneAxis, clip.Rect(image.Rect(centerX, y, centerX+thickness, min(height, y+dash))).Op())
	}
	centerY := height / 2
	for x := 0; x < width; x += step {
		paint.FillShape(gtx.Ops, hudSceneAxis, clip.Rect(image.Rect(x, centerY, min(width, x+dash), centerY+thickness)).Op())
	}
}

func (s *shell) drawHUDBuffPreview(gtx layout.Context, origin image.Point, state appearance.Watermark, scale, opacity int, sx, sy float32, size hudOverlaySize) {
	rows := hudVisibleBuffRows(state.BuffPanel.Selection())
	if len(rows) == 0 {
		return
	}
	rectW := max(1, int(math.Round(float64(float32(size.W)*sx))))
	rectH := max(1, int(math.Round(float64(float32(size.H)*sy))))
	rowH := max(1, rectH/len(rows))
	rect := image.Rect(origin.X, origin.Y, origin.X+rectW, origin.Y+rectH)
	factor := float32(hudBuffScaleFactor(scale))

	bg, divider, textColor := rgb(0x171820), rgb(0x31333d), rgb(0xf5f2fa)
	if state.BSSStyle {
		bg, divider, textColor = rgb(0xe9f3f5), rgb(0xc3d4d7), rgb(0x233440)
	}
	accent := rgb(appearance.AccentRGB(state.Accent))
	opacityStack := paint.PushOpacity(gtx.Ops, float32(opacity)/100)
	defer opacityStack.Pop()

	radius := int(math.Round(float64(7 * factor * min(sx, sy))))
	radius = max(0, min(radius, min(rectW, rectH)/2))
	rounded := clip.UniformRRect(rect, radius)
	paint.FillShape(gtx.Ops, bg, rounded.Op(gtx.Ops))
	panelClip := rounded.Push(gtx.Ops)
	defer panelClip.Pop()

	padX := max(1, int(math.Round(float64(10*factor*sx))))
	fontPX := max(1, 13*factor*sx)
	dividerHeight := max(1, int(math.Round(float64(factor*sy))))
	for i, row := range rows {
		top := origin.Y + i*rowH
		if i > 0 {
			paint.FillShape(gtx.Ops, divider, clip.Rect(image.Rect(origin.X, top, origin.X+rectW, top+dividerHeight)).Op())
		}
		x := origin.X + padX
		nameCall, nameSize := s.recordHudPixelLabel(gtx, row.label, fontPX, font.Normal, textColor)
		if nameSize.X > 0 {
			addHudLabel(gtx, nameCall, image.Pt(x, top+(rowH-nameSize.Y)/2))
			x += nameSize.X
		}
		if row.stacks > 0 {
			show := state.BuffPanel.ShowStacks && !(state.BuffPanel.HideMaxStacks && row.stacks == 10)
			if show {
				separatorCall, separatorSize := s.recordHudPixelLabel(gtx, " | ", fontPX, font.Normal, textColor)
				if separatorSize.X > 0 {
					addHudLabel(gtx, separatorCall, image.Pt(x, top+(rowH-separatorSize.Y)/2))
					x += separatorSize.X
				}
				stackCall, stackSize := s.recordHudPixelLabel(gtx, fmt.Sprintf("x%d", row.stacks), fontPX, font.Normal, accent)
				if stackSize.X > 0 {
					addHudLabel(gtx, stackCall, image.Pt(x, top+(rowH-stackSize.Y)/2))
				}
			}
		}
		dashCall, dashSize := s.recordHudPixelLabel(gtx, "–", fontPX, font.SemiBold, accent)
		if dashSize.X > 0 {
			addHudLabel(gtx, dashCall, image.Pt(origin.X+rectW-padX-dashSize.X, top+(rowH-dashSize.Y)/2))
		}
	}
}
