package nativeui

import (
	"embed"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"net/http"
	"sync"
	"time"

	"bssvisuals/internal/appearance"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Пример для локального предпросмотра, без имитации результатов детектора.
var buffPreviewRows = [...]appearance.BuffRow{
	{Icon: 0, Name: "Red Boost", Seconds: 12, Duration: 15, Stack: 9},
	{Icon: 1, Name: "Focus", Seconds: 18, Duration: 20, Stack: 10},
	{Icon: 2, Name: "Precision", Seconds: 55, Duration: 60, Stack: 4},
	{Icon: 3, Name: "Stinger", Seconds: 14, Duration: 30},
	{Icon: 5, Name: "Brown Bear", Seconds: 19, Duration: 30},
}

type buffPanelEditor struct {
	state                                    appearance.Watermark
	icons                                    []widget.Image
	enabled, showStacks, hideMax, red, white widget.Clickable
	choices                                  [appearance.BuffCount]widget.Clickable
	controlMotion                            [3]tween
	choiceMotion                             [appearance.BuffCount]tween
	rowMotion, stackMotion                   [appearance.BuffCount]tween
	previewVisibility                        tween
	presetMotion, presetHover                [2]tween
	status                                   string
}

func (e *buffPanelEditor) setIcons(sources []string) {
	e.icons = make([]widget.Image, len(sources))
	for i, src := range sources {
		e.icons[i] = decodeWatermarkImage(src)
	}
}

func (s *shell) updateBuffPanel(gtx layout.Context) {
	e := &s.buffUI
	connection := s.watermarkUI.connection
	if connection.Read != nil {
		e.state = connection.Read()
	}
	if !gtx.Now.IsZero() {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
	}
	p := e.state.BuffPanel
	editable := p.Enabled
	if e.enabled.Clicked(gtx) {
		p.Enabled = !p.Enabled
	}
	editable = editable && p.Enabled
	if e.showStacks.Clicked(gtx) && editable {
		p.ShowStacks = !p.ShowStacks
	}
	if e.hideMax.Clicked(gtx) && editable && p.ShowStacks {
		p.HideMaxStacks = !p.HideMaxStacks
	}
	for i, field := range []*bool{&p.RedBoost, &p.Focus, &p.Precision, &p.Stinger, &p.BearMorph} {
		if e.choices[i].Clicked(gtx) && editable {
			*field = !*field
		}
	}
	if e.red.Clicked(gtx) && editable {
		p.RedBoost, p.Focus, p.Precision, p.Stinger, p.BearMorph = true, true, true, true, true
	}
	if e.white.Clicked(gtx) && editable {
		p.RedBoost, p.Focus, p.Precision, p.Stinger, p.BearMorph = false, true, true, true, true
	}
	if p == e.state.BuffPanel {
		return
	}
	var state appearance.Watermark
	if err := connection.request(http.MethodPut, "/api/watermark", map[string]any{"buffPanel": p}, &state); err != nil {
		e.status = err.Error()
		return
	}
	e.state = state
	e.status = ""
}

func (s *shell) buffPanelPage(gtx layout.Context, interactive bool) layout.Dimensions {
	if !interactive {
		gtx = gtx.Disabled()
	}
	e := &s.buffUI
	p := e.state.BuffPanel
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.label(gtx, "Buff Panel", 24, font.Bold, black.text)
		}), gap(14),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return watermarkColumns(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return s.watermarkFixedPanel(gtx, 66, func(gtx layout.Context) layout.Dimensions {
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return s.watermarkToggle(gtx, "Show buff panel", p.Enabled, &e.enabled, &e.controlMotion[0])
						})
					})
				},
				disabledEditor(p.Enabled, func(gtx layout.Context) layout.Dimensions {
					images := hivePresetImages()
					return s.watermarkFixedPanel(gtx, 66, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(6)}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return s.label(gtx, "Presets", 13, font.SemiBold, black.text)
								})
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return s.buffPresetButton(gtx, &e.red, "Red Hive", images[0], p.Selection() == [appearance.BuffCount]bool{true, true, true, true, true}, rgb(0xff9a91), &e.presetMotion[0], &e.presetHover[0])
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return s.buffPresetButton(gtx, &e.white, "White Hive", images[1], p.Selection() == [appearance.BuffCount]bool{false, true, true, true, true}, black.text, &e.presetMotion[1], &e.presetHover[1])
							}),
							layout.Flexed(1, disabledEditor(false, func(gtx layout.Context) layout.Dimensions {
								return s.buffPresetButton(gtx, nil, "Blue Hive", images[2], false, rgb(0x82b9ff), nil, nil)
							})))
					})
				}))
		}), gap(12),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return watermarkColumns(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(s.buffPreviewCard), gap(12), layout.Rigid(disabledEditor(p.Enabled, s.buffDisplayCard)))
			}, disabledEditor(p.Enabled, s.buffTrackedCard))
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if e.status == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, e.status, 12, font.Normal, rgb(0xf19a91))
			})
		}),
	)
}

//go:embed hive_presets/*.webp
var hivePresetAssets embed.FS

var hivePresetImages = sync.OnceValue(func() [3]widget.Image {
	var images [3]widget.Image
	for i, name := range []string{"Spicy_Bee", "Vector_Bee", "Buoyant_Bee"} {
		data, _ := hivePresetAssets.ReadFile("hive_presets/" + name + ".webp")
		images[i] = decodeWatermarkImage("data:image/webp;base64," + base64.StdEncoding.EncodeToString(data))
	}
	return images
})

func (s *shell) buffPresetButton(gtx layout.Context, button *widget.Clickable, label string, bee widget.Image, selected bool, fg color.NRGBA, selectionMotion, hoverMotion *tween) layout.Dimensions {
	draw := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, gtx.Dp(32)))
		border, bg := black.border, black.raised
		if button != nil {
			selection, hover := float32(0), float32(0)
			if selected {
				selection = 1
			}
			if button.Hovered() {
				hover = 1
			}
			selection = selectionMotion.set(gtx, selection, s.motion.duration(s.motion.indicator), s.motion.easing)
			hover = hoverMotion.set(gtx, hover, s.motion.duration(s.motion.hover), s.motion.easing)
			border = blendColor(black.border, fg, selection)
			bg = blendColor(blendColor(black.raised, black.hover, hover), blendColor(black.raised, fg, .12), selection)
		}
		fillRounded(gtx, gtx.Constraints.Min, 9, border)
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}.Inset(1), gtx.Dp(8)).Op(gtx.Ops))
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(22), gtx.Dp(22)))
					return bee.Layout(gtx)
				}), gap(2),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.label(gtx, label, 10.5, font.SemiBold, fg) }))
		})
	}
	if button == nil {
		return draw(gtx)
	}
	return button.Layout(gtx, draw)
}

func (s *shell) buffIcon(gtx layout.Context, index int, size unit.Dp) layout.Dimensions {
	px := gtx.Dp(size)
	gtx.Constraints = layout.Exact(image.Pt(px, px))
	if index < 0 || index >= len(s.buffUI.icons) || s.buffUI.icons[index].Src.Size().X == 0 {
		return layout.Dimensions{Size: gtx.Constraints.Min}
	}
	return s.buffUI.icons[index].Layout(gtx)
}

func (s *shell) buffTrackedCard(gtx layout.Context) layout.Dimensions {
	e := &s.buffUI
	return s.watermarkFixedPanel(gtx, 356, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Tracked buffs") }), gap(10)}
		for i, row := range buffPreviewRows {
			name := row.Name
			if i == 4 {
				name = "Bear Morph"
			}
			children = append(children, layout.Rigid(s.rule), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 12, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.buffIcon(gtx, row.Icon, 23) }), gap(10),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return s.watermarkToggle(gtx, name, e.state.BuffPanel.Selection()[i], &e.choices[i], &e.choiceMotion[i])
						}))
				})
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (s *shell) buffDisplayCard(gtx layout.Context) layout.Dimensions {
	e := &s.buffUI
	p := e.state.BuffPanel
	return s.watermarkFixedPanel(gtx, 112, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Display") }), gap(8),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.watermarkToggle(gtx, "Show stacks", p.ShowStacks, &e.showStacks, &e.controlMotion[1])
			}), gap(7),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !p.ShowStacks {
					gtx = gtx.Disabled()
				}
				return s.watermarkToggle(gtx, "Hide stacks at x10", p.HideMaxStacks && p.ShowStacks, &e.hideMax, &e.controlMotion[2])
			}))
	})
}

func (s *shell) buffPreviewCard(gtx layout.Context) layout.Dimensions {
	e := &s.buffUI
	return s.watermarkFixedPanel(gtx, 232, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Preview") }), gap(8),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Max
				gtx.Constraints = layout.Exact(size)
				fillRounded(gtx, size, 6, black.background)
				hidden := !e.state.BuffPanel.Enabled || e.state.BuffOpacity == 0
				selected := e.state.BuffPanel.Selection() != [appearance.BuffCount]bool{}
				progress := s.motion.presence(gtx, &e.previewVisibility, !hidden && selected)
				return previewLayers(gtx, progress, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(8).Layout(gtx, s.buffPreviewSurface)
				}, func(gtx layout.Context) layout.Dimensions {
					message := "No buffs selected"
					if hidden {
						message = "Buff panel hidden"
					}
					return s.label(gtx, message, 12, font.Normal, black.muted)
				})
			}))
	})
}

func (s *shell) buffPreviewSurface(gtx layout.Context) layout.Dimensions {
	e := &s.buffUI
	state := e.state
	p := state.BuffPanel
	var rowProgress, stackProgress [appearance.BuffCount]float32
	var total float32
	selection := p.Selection()
	for i, row := range buffPreviewRows {
		rowProgress[i] = s.motion.presence(gtx, &e.rowMotion[i], selection[i])
		stackProgress[i] = s.motion.presence(gtx, &e.stackMotion[i], p.DisplayStack(row.Stack) > 0)
		total += rowProgress[i]
	}
	if total <= 0 {
		return layout.Dimensions{}
	}
	scale := float32(state.BuffScale) / 100 * 1.1
	if !appearance.ValidWatermarkScale(state.BuffScale) {
		scale = 1.1
	}
	actualScale := min(scale, float32(gtx.Constraints.Max.X)/float32(gtx.Dp(172)), float32(gtx.Constraints.Max.Y)/(float32(gtx.Dp(30))*total))
	if actualScale <= 0 {
		return layout.Dimensions{}
	}
	px := func(v int) int { return max(1, gtx.Dp(unit.Dp(float32(v)*actualScale))) }
	w, rowH := px(172), px(30)
	size := image.Pt(w, int(float32(rowH)*total+.5))
	gtx.Constraints = layout.Exact(size)
	bg, divider, track, name := rgb(0x171820), rgb(0x31333d), rgb(0x333541), rgb(0xf5f2fa)
	accent := rgb(appearance.AccentRGB(state.Accent))
	if state.BSSStyle {
		bg, divider, track, name = rgb(0xe9f3f5), rgb(0xc3d4d7), rgb(0xb9cbd0), rgb(0x233440)
	}
	opacity := paint.PushOpacity(gtx.Ops, float32(state.BuffOpacity)/100)
	defer opacity.Pop()
	fillRounded(gtx, size, unit.Dp(7*actualScale), bg)
	var position float32
	for i, row := range buffPreviewRows {
		y := int(position + .5)
		position += float32(rowH) * rowProgress[i]
		bottom := int(position + .5)
		if bottom <= y {
			continue
		}
		// Строка затухает, а остальные плавно занимают освободившееся место.
		region := clip.Rect(image.Rect(0, y, w, bottom)).Push(gtx.Ops)
		rowOpacity := paint.PushOpacity(gtx.Ops, rowProgress[i])
		if y > 0 {
			paint.FillShape(gtx.Ops, divider, clip.Rect(image.Rect(px(8), y, w-px(8), y+px(1))).Op())
		}
		barY := y + rowH - px(6)
		barW := w - 2*px(10)
		barH := max(1, px(2))
		paint.FillShape(gtx.Ops, track, clip.Rect(image.Rect(px(10), barY, px(10)+barW, barY+barH)).Op())
		fill := rgb(0xff8e85)
		if row.Duration == 20 {
			fill = rgb(0x9fe5a9)
		} else if row.Duration == 60 {
			fill = rgb(0xe4caff)
		}
		if state.BSSStyle {
			fill = rgb(0xaf4b44)
			if row.Duration == 20 {
				fill = rgb(0x4c805a)
			} else if row.Duration == 60 {
				fill = rgb(0x8065a9)
			}
		}
		paint.FillShape(gtx.Ops, fill, clip.Rect(image.Rect(px(10), barY, px(10)+barW*row.Seconds/row.Duration, barY+barH)).Op())
		offset := op.Offset(image.Pt(px(8), y+px(5))).Push(gtx.Ops)
		s.buffIcon(gtx, row.Icon, unit.Dp(14*actualScale))
		offset.Pop()
		text := func(g layout.Context, value string, fg color.NRGBA) layout.Dimensions {
			style := material.Label(s.theme, unit.Sp(11*actualScale), value)
			style.Font = font.Font{Typeface: "Segoe UI", Weight: font.Bold}
			style.Color = fg
			style.MaxLines = 1
			return style.Layout(g)
		}
		width := w - px(36)
		rowContext := gtx
		rowContext.Constraints = layout.Exact(image.Pt(width, px(22)))
		offset = op.Offset(image.Pt(px(26), y+px(3))).Push(gtx.Ops)
		layout.Flex{Alignment: layout.Middle}.Layout(rowContext,
			layout.Flexed(1, func(g layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(g,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return text(gtx, row.Name, name) }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return previewItem(gtx, stackProgress[i], func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return text(gtx, " | ", name) }),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return text(gtx, fmt.Sprintf("x%d", row.Stack), accent) }))
						})
					}))
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return text(gtx, fmt.Sprintf("%ds", row.Seconds), accent) }))
		offset.Pop()
		rowOpacity.Pop()
		region.Pop()
	}
	return layout.Dimensions{Size: size}
}
