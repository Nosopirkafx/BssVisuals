package nativeui

import (
	"image"
	"image/color"
	"slices"
	"time"

	"bssvisuals/internal/appearance"
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const (
	watermarkBuilderHeight    = unit.Dp(308)
	watermarkPreviewHeight    = unit.Dp(124)
	watermarkPropertiesHeight = watermarkBuilderHeight - watermarkPreviewHeight - 12
)

func (s *shell) watermarkFixedPanel(gtx layout.Context, height unit.Dp, content layout.Widget) layout.Dimensions {
	gtx.Constraints.Min.Y = gtx.Dp(height)
	gtx.Constraints.Max.Y = gtx.Constraints.Min.Y
	return s.panel(gtx, content)
}

// Одинаковая сетка для переключателей и редактора под ними.
func watermarkColumns(gtx layout.Context, left, right layout.Widget) layout.Dimensions {
	return layout.Flex{Gap: gtx.Dp(12)}.Layout(gtx,
		layout.Flexed(0.47, left), layout.Flexed(0.53, right))
}

func disabledEditor(enabled bool, draw layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if enabled {
			return draw(gtx)
		}
		opacity := paint.PushOpacity(gtx.Ops, .48)
		defer opacity.Pop()
		return draw(gtx.Disabled())
	}
}

func (s *shell) watermarkPage(gtx layout.Context, interactive bool) layout.Dimensions {
	if !interactive {
		gtx = gtx.Disabled()
	}
	e := &s.watermarkUI
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.label(gtx, "Watermark", 24, font.Bold, black.text)
		}), gap(14),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return watermarkColumns(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return s.watermarkFixedPanel(gtx, 52, func(gtx layout.Context) layout.Dimensions {
						return s.watermarkToggle(gtx, "Show watermark", e.state.Visible, &e.visible, &e.visibleMotion)
					})
				},
				disabledEditor(e.state.Visible, func(gtx layout.Context) layout.Dimensions {
					return s.watermarkFixedPanel(gtx, 52, func(gtx layout.Context) layout.Dimensions {
						return s.watermarkToggle(gtx, "Glow", e.state.Glow, &e.glow, &e.glowMotion)
					})
				}))
		}), gap(12),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return watermarkColumns(gtx,
				disabledEditor(e.state.Visible, s.watermarkBuilder),
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(s.watermarkPreview), gap(12), layout.Rigid(disabledEditor(e.state.Visible, s.watermarkProperties)))
				})
		}), gap(12),
		layout.Rigid(s.watermarkLibraryPanel),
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

func (s *shell) watermarkToggle(gtx layout.Context, name string, value bool, button *widget.Clickable, motion *tween) layout.Dimensions {
	return button.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Switch.Add(gtx.Ops)
		semantic.LabelOp(name).Add(gtx.Ops)
		semantic.SelectedOp(value).Add(gtx.Ops)
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return s.label(gtx, name, 13, font.SemiBold, black.text) }), gap(6),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Dp(36), gtx.Dp(20))
				target := float32(0)
				if value {
					target = 1
				}
				progress := motion.set(gtx, target, s.motion.duration(120*time.Millisecond), s.motion.easing)
				fillRounded(gtx, size, 10, blendColor(rgb(0x454545), rgb(0xd2ae58), progress))
				knob := gtx.Dp(14)
				pad := (size.Y - knob) / 2
				x := pad + int(float32(size.X-knob-2*pad)*progress+.5)
				paint.FillShape(gtx.Ops, black.text, clip.Ellipse(image.Rect(x, pad, x+knob, pad+knob)).Op(gtx.Ops))
				return layout.Dimensions{Size: size}
			}))
	})
}

func (s *shell) watermarkButton(gtx layout.Context, button *widget.Clickable, label string, enabled bool) layout.Dimensions {
	if !enabled {
		gtx = gtx.Disabled()
	}
	return button.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		fg, bg := black.text, black.raised
		if !enabled {
			fg = black.muted
		} else if button.Hovered() || button.Pressed() {
			bg = black.hover
		}
		return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			fillRounded(gtx, gtx.Constraints.Min, 5, black.border)
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}.Inset(1), gtx.Dp(4)).Op(gtx.Ops))
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 7, Bottom: 7, Left: 10, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return s.label(gtx, label, 12, font.Medium, fg) })
			})
		})
	})
}

func (s *shell) watermarkBuilder(gtx layout.Context) layout.Dimensions {
	e := &s.watermarkUI
	return s.watermarkFixedPanel(gtx, watermarkBuilderHeight, func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		gtx.Constraints = layout.Exact(size)
		layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Builder") }), gap(10),
			layout.Rigid(s.watermarkRows), layout.Flexed(1, layout.Spacer{}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				label := "+ Add block  ▾"
				if e.picker {
					label = "+ Add block  ▴"
				}
				return s.watermarkButton(gtx, &e.add, label, len(e.state.Blocks) < len(e.blocks))
			}))
		s.watermarkBlockPicker(gtx)
		return layout.Dimensions{Size: size}
	})
}

func (s *shell) watermarkRows(gtx layout.Context) layout.Dimensions {
	e := &s.watermarkUI
	step := gtx.Dp(watermarkRowHeight)
	size := image.Pt(gtx.Constraints.Max.X, len(e.blocks)*step)
	order := e.previewOrder()
	positionDuration := s.motion.duration(s.motion.indicator)
	fadeDuration := s.motion.duration(s.motion.page)
	var floating *watermarkBlock
	// Сначала исчезающие строки, затем текущие, а захваченная строка поверх всех.
	for i := range e.blocks {
		b := &e.blocks[i]
		if slices.Contains(order, b.kind) || !b.presence.initialized {
			continue
		}
		alpha := b.presence.set(gtx, 0, fadeDuration, s.motion.easing)
		if alpha > 0 {
			s.paintWatermarkRow(gtx, b, b.position.value(gtx.Now), alpha, false, false, size.X)
		}
	}
	for index, kind := range order {
		b := e.block(kind)
		if b == nil {
			continue
		}
		target := float32(index * step)
		if !b.presence.initialized || b.presence.target == 0 {
			if e.rowsInitialized {
				b.position.set(gtx, max(0, target-float32(gtx.Dp(8))), 0, s.motion.easing)
				b.presence.set(gtx, 0, 0, s.motion.easing)
			} else {
				b.presence.set(gtx, 1, 0, s.motion.easing)
			}
		}
		alpha := b.presence.set(gtx, 1, fadeDuration, s.motion.easing)
		if e.dragKind == kind {
			floating = b
			continue
		}
		y := b.position.set(gtx, target, positionDuration, s.motion.easing)
		b.drawnY = y
		s.paintWatermarkRow(gtx, b, y, alpha, false, e.dragKind == "" && !e.picker, size.X)
	}
	e.rowsInitialized = true
	if floating != nil {
		s.paintWatermarkRow(gtx, floating, e.dragY, 1, true, false, size.X)
		// Оставляем область gesture в исходных координатах на всё время захвата,
		// поэтому Position остаётся стабильной при движении нарисованной строки.
		if gtx.Source.Enabled() {
			offset := op.Offset(image.Pt(0, int(e.dragOrigin+.5))).Push(gtx.Ops)
			area := clip.Rect{Max: image.Pt(gtx.Dp(24), step-1)}.Push(gtx.Ops)
			floating.drag.Add(gtx.Ops)
			pointer.CursorGrabbing.Add(gtx.Ops)
			area.Pop()
			offset.Pop()
			area = clip.Rect(image.Rect(0, int(e.dragY+.5), size.X, int(e.dragY+.5)+step-1)).Push(gtx.Ops)
			pointer.CursorGrabbing.Add(gtx.Ops)
			area.Pop()
		}
	} else if len(order) == 0 {
		s.label(gtx, "No blocks", 13, font.Normal, black.muted)
	}
	return layout.Dimensions{Size: size}
}

func (s *shell) paintWatermarkRow(gtx layout.Context, b *watermarkBlock, y, alpha float32, held, interactive bool, width int) {
	if alpha <= 0 {
		return
	}
	offset := op.Offset(image.Pt(0, int(y+.5))).Push(gtx.Ops)
	defer offset.Pop()
	opacity := paint.PushOpacity(gtx.Ops, alpha)
	defer opacity.Pop()
	if !interactive {
		gtx = gtx.Disabled()
	}
	gtx.Constraints = layout.Exact(image.Pt(width, gtx.Dp(watermarkRowHeight)-1))
	s.watermarkBlockRow(gtx, b, held)
	if !held {
		line := image.Rect(0, gtx.Constraints.Max.Y, width, gtx.Constraints.Max.Y+1)
		paint.FillShape(gtx.Ops, black.divider, clip.Rect(line).Op())
	}
}

func (s *shell) watermarkBlockPicker(gtx layout.Context) {
	e := &s.watermarkUI
	var missing []*watermarkBlock
	for i := range e.blocks {
		b := &e.blocks[i]
		if !slices.Contains(e.state.Blocks, b.kind) {
			missing = append(missing, b)
		}
	}
	target := float32(0)
	if e.picker && len(missing) > 0 {
		target = 1
	}
	progress := e.pickerMotion.set(gtx, target, s.motion.duration(s.motion.hover), s.motion.easing)
	if progress <= 0 || len(missing) == 0 {
		return
	}
	rowHeight := gtx.Dp(31)
	width := gtx.Constraints.Max.X
	height := len(missing)*rowHeight + gtx.Dp(8)
	y := gtx.Constraints.Max.Y - gtx.Dp(36) - height + int((1-progress)*float32(gtx.Dp(8)))
	offset := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
	defer offset.Pop()
	opacity := paint.PushOpacity(gtx.Ops, progress)
	defer opacity.Pop()
	fillRounded(gtx, image.Pt(width, height), 6, rgb(0x565656))
	paint.FillShape(gtx.Ops, black.raised, clip.UniformRRect(image.Rect(1, 1, width-1, height-1), gtx.Dp(5)).Op(gtx.Ops))
	for i, b := range missing {
		rowOffset := op.Offset(image.Pt(gtx.Dp(4), gtx.Dp(4)+i*rowHeight)).Push(gtx.Ops)
		row := gtx
		row.Constraints = layout.Exact(image.Pt(width-gtx.Dp(8), rowHeight))
		if !e.picker {
			row = row.Disabled()
		}
		b.add.Layout(row, func(gtx layout.Context) layout.Dimensions {
			if b.add.Hovered() || b.add.Pressed() {
				fillRounded(gtx, gtx.Constraints.Min, 4, black.hover)
			}
			return layout.Inset{Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return fixedIcon(gtx, b.icon, 16, rgb(0xe4c376)) }), gap(8),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.Y = gtx.Dp(31)
						return layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.Y = 0
							return s.label(gtx, b.title, 12, font.Medium, black.text)
						})
					}))
			})
		})
		rowOffset.Pop()
	}
}

func (s *shell) watermarkBlockRow(gtx layout.Context, b *watermarkBlock, held bool) layout.Dimensions {
	e := &s.watermarkUI
	gtx.Constraints.Min.Y = gtx.Dp(watermarkRowHeight - 1)
	gtx.Constraints.Max.Y = gtx.Constraints.Min.Y
	bg := black.surface
	if e.selected == b.kind || b.selectBlock.Hovered() {
		bg = black.hover
	}
	if held {
		fillRounded(gtx, gtx.Constraints.Min, 6, rgb(0xc9a65a))
		paint.FillShape(gtx.Ops, rgb(0x383128), clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}.Inset(1), gtx.Dp(5)).Op(gtx.Ops))
	} else {
		fillRounded(gtx, gtx.Constraints.Min, 5, bg)
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(24), gtx.Dp(watermarkRowHeight-1))
			gtx.Constraints = layout.Exact(size)
			if gtx.Source.Enabled() {
				region := clip.Rect{Max: size}.Push(gtx.Ops)
				b.drag.Add(gtx.Ops)
				pointer.CursorGrab.Add(gtx.Ops)
				region.Pop()
			}
			for row := -1; row <= 1; row++ {
				for column := -1; column <= 1; column += 2 {
					x, y := size.X/2+column*gtx.Dp(2), size.Y/2+row*gtx.Dp(4)
					paint.FillShape(gtx.Ops, black.muted, clip.Ellipse(image.Rect(x-1, y-1, x+1, y+1)).Op(gtx.Ops))
				}
			}
			return layout.Dimensions{Size: size}
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return b.selectBlock.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				semantic.SelectedOp(e.selected == b.kind).Add(gtx.Ops)
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return fixedIcon(gtx, b.icon, 16, rgb(0xe4c376)) }), gap(8),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.Y = gtx.Dp(watermarkRowHeight - 1)
						gtx.Constraints.Max.Y = gtx.Constraints.Min.Y
						label := b.title
						if b.kind == "text" {
							label = e.state.Text
							if e.textDirty && e.text.Text() != "" {
								label = e.text.Text()
							}
						}
						style := material.Label(s.theme, 13, label)
						style.MaxLines = 1
						style.Color = black.text
						style.Font.Weight = font.Medium
						return layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.Y = 0
							return style.Layout(gtx)
						})
					}), gap(6))
			})
		}))
}

func (s *shell) watermarkProperties(gtx layout.Context) layout.Dimensions {
	e := &s.watermarkUI
	return s.watermarkFixedPanel(gtx, watermarkPropertiesHeight, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Properties") }), gap(10)}
		b := e.block(e.selected)
		if b == nil {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, "Select a block.", 12, font.Normal, black.muted)
			}))...)
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.label(gtx, b.title, 12, font.Medium, black.muted) }), gap(6))
		if b.kind == "text" {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					fillRounded(gtx, gtx.Constraints.Min, 5, black.raised)
					return layout.Dimensions{Size: gtx.Constraints.Min}
				}, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(9).Layout(gtx, material.Editor(s.theme, &e.text, "Watermark text").Layout)
				})
			}), gap(12))
		} else if b.kind == "image" {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, "Choose an image in the library below.", 12, font.Normal, black.muted)
			}), gap(12))
		}
		index := slices.Index(e.state.Blocks, b.kind)
		children = append(children, layout.Flexed(1, layout.Spacer{}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.watermarkButton(gtx, &e.up, "↑", index > 0) }), gap(6),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return s.watermarkButton(gtx, &e.down, "↓", index >= 0 && index < len(e.state.Blocks)-1)
				}), gap(6),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return s.watermarkButton(gtx, &e.remove, "Remove", index >= 0)
				}))
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (s *shell) watermarkLibraryPanel(gtx layout.Context) layout.Dimensions {
	e := &s.watermarkUI
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Image library") }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					label := "Open"
					if e.libraryOpen {
						label = "Close"
					}
					return s.watermarkButton(gtx, &e.library, label, true)
				}))
		})}
		if e.libraryOpen {
			children = append(children, gap(10), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						label := "+ Upload image"
						if e.importResult != nil {
							label = "Choosing image…"
						}
						return s.watermarkButton(gtx, &e.upload, label, len(e.images) < 16 && e.importResult == nil)
					}), gap(6),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.watermarkButton(gtx, &e.refresh, "Refresh", true) }), gap(10),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, "PNG, JPEG, WebP, GIF · 512 KB max", 11, font.Normal, black.muted)
					}))
			}))
			for i := range e.images {
				item := e.images[i]
				children = append(children, gap(8), layout.Rigid(s.rule), gap(8), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(32), gtx.Dp(32)))
							return item.image.Layout(gtx)
						}), gap(10),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							style := material.Label(s.theme, 13, item.item.Name)
							style.Color = black.text
							style.MaxLines = 1
							return style.Layout(gtx)
						}), gap(6),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							label := "Use image"
							if e.pinned == item.item.ID {
								label = "Selected"
							}
							return s.watermarkButton(gtx, &item.use, label, e.state.Visible && e.pinned != item.item.ID)
						}), gap(6),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.watermarkButton(gtx, &item.remove, "Remove", true)
						}))
				}))
			}
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (s *shell) watermarkPreview(gtx layout.Context) layout.Dimensions {
	e := &s.watermarkUI
	return s.watermarkFixedPanel(gtx, watermarkPreviewHeight, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Preview") }), gap(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, max(0, gtx.Constraints.Max.Y)))
				fillRounded(gtx, gtx.Constraints.Min, 6, black.background)
				progress := s.motion.presence(gtx, &e.previewVisibility, e.state.Visible)
				return previewLayers(gtx, progress, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(8).Layout(gtx, s.watermarkSurface)
				}, func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, "Watermark hidden", 12, font.Normal, black.muted)
				})
			}))
	})
}

func (s *shell) watermarkSurface(gtx layout.Context) layout.Dimensions {
	// При длинном тексте сохраняем все блоки, уменьшая всю плашку до ширины карточки.
	available := gtx.Constraints.Max
	gtx.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(2048), gtx.Dp(200))}
	recording := op.Record(gtx.Ops)
	dims := s.watermarkSurfaceNatural(gtx)
	call := recording.Stop()
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		return dims
	}
	factor := min(float32(1), float32(available.X)/float32(dims.Size.X), float32(available.Y)/float32(dims.Size.Y))
	scale := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(factor, factor))).Push(gtx.Ops)
	call.Add(gtx.Ops)
	scale.Pop()
	return layout.Dimensions{Size: image.Pt(int(float32(dims.Size.X)*factor+.5), int(float32(dims.Size.Y)*factor+.5))}
}

func (s *shell) watermarkSurfaceNatural(gtx layout.Context) layout.Dimensions {
	e := &s.watermarkUI
	return s.watermarkSurfaceWith(gtx, e.state.Scale, e.state.Opacity, true)
}

// watermarkSurfaceWith рисует плашку с заданными масштабом и прозрачностью.
// Редактор HUD использует предпросмотр без подписи-заглушки при нулевой прозрачности.
func (s *shell) watermarkSurfaceWith(gtx layout.Context, scale, opacityPercent int, placeholder bool) layout.Dimensions {
	e := &s.watermarkUI
	state := e.state
	fg, bg, border := rgb(appearance.AccentRGB(state.Accent)), rgb(0x0f1014), rgb(0x252629)
	separator := rgb(0x929297)
	if state.Glow {
		bg = rgb(0x16171b)
		border = blendColor(bg, fg, .45)
	}
	if state.BSSStyle {
		fg, bg, border, separator = rgb(0x233844), rgb(0xebf6f8), rgb(0xc3d4d7), rgb(0x526977)
	}
	floatScale := float32(scale) / 100
	if floatScale <= 0 {
		floatScale = 1
	}
	alpha := float32(opacityPercent) / 100
	if alpha == 0 && placeholder {
		return s.label(gtx, "Opacity 0%", 12, font.Normal, black.muted)
	}
	opacity := paint.PushOpacity(gtx.Ops, alpha)
	defer opacity.Pop()
	return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Min
		if state.Glow && !state.BSSStyle {
			for i := 5; i > 0; i-- {
				c := fg
				c.A = uint8(12 - i)
				paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rectangle{Max: size}.Inset(-i), gtx.Dp(8)+i).Op(gtx.Ops))
			}
		}
		fillRounded(gtx, size, 8, border)
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: size}.Inset(1), gtx.Dp(7)).Op(gtx.Ops))
		return layout.Dimensions{Size: size}
	}, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: unit.Dp(10 * floatScale), Right: unit.Dp(10 * floatScale), Top: unit.Dp(5 * floatScale), Bottom: unit.Dp(5 * floatScale)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			// Исчезающий блок сохраняет место в прежнем порядке до конца анимации.
			order := slices.Clone(state.Blocks)
			if e.sticker.Src.Size().X == 0 {
				order = slices.DeleteFunc(order, func(kind string) bool { return kind == "image" })
			} else {
				e.previewSticker = e.sticker
			}
			empty := s.motion.presence(gtx, &e.previewEmpty, len(order) == 0)
			progress := make(map[string]float32, len(e.blocks))
			for i := range e.blocks {
				block := &e.blocks[i]
				progress[block.kind] = s.motion.presence(gtx, &block.previewPresence, slices.Contains(order, block.kind))
			}
			for i := len(e.previewContentOrder) - 1; i >= 0; i-- {
				kind := e.previewContentOrder[i]
				if progress[kind] <= 0 || slices.Contains(order, kind) {
					continue
				}
				at := len(order)
				for _, next := range e.previewContentOrder[i+1:] {
					if index := slices.Index(order, next); index >= 0 {
						at = index
						break
					}
				}
				order = slices.Insert(order, at, kind)
			}
			e.previewContentOrder = order
			children := []layout.FlexChild{}
			var previous float32
			for _, kind := range order {
				alpha := progress[kind]
				if alpha <= 0 {
					continue
				}
				if previous > 0 {
					dividerAlpha := min(previous, alpha)
					children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return previewItem(gtx, dividerAlpha, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: 5, Right: 5}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return s.watermarkLabel(gtx, "·", 12*unit.Sp(floatScale), separator)
							})
						})
					}))
				}
				previous = max(previous, alpha)
				if kind == "image" {
					children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return previewItem(gtx, alpha, func(gtx layout.Context) layout.Dimensions {
							px := gtx.Dp(unit.Dp(24 * floatScale))
							gtx.Constraints = layout.Exact(image.Pt(px, px))
							return e.previewSticker.Layout(gtx)
						})
					}))
					continue
				}
				value := state.Text
				if e.textDirty && e.text.Text() != "" {
					value = e.text.Text()
				}
				value = previewBlockText(kind, value, state.Started, gtx.Now)
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return previewItem(gtx, alpha, func(gtx layout.Context) layout.Dimensions {
						return s.watermarkLabel(gtx, value, 13*unit.Sp(floatScale), fg)
					})
				}))
			}
			if empty > 0 {
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return previewItem(gtx, empty, func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, "No visible blocks", 12, font.Normal, black.muted)
					})
				}))
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
		})
	})
}

var hudPreviewShaper *text.Shaper

func (s *shell) watermarkLabel(gtx layout.Context, value string, size unit.Sp, fg color.NRGBA) layout.Dimensions {
	if hudPreviewShaper == nil {
		faces, _ := loadFontFaces()
		faces = append([]font.FontFace(nil), faces...)
		for _, name := range []string{"roboto", "nunito", "spacegrotesk", "cormorantgaramond", "jetbrainsmono"} {
			data, err := appearance.Font(name)
			if err != nil {
				continue
			}
			extra, err := opentype.ParseCollection(data)
			if err != nil {
				continue
			}
			for i := range extra {
				extra[i].Font.Typeface = font.Typeface(name)
			}
			faces = append(faces, extra...)
		}
		hudPreviewShaper = text.NewShaper(text.WithCollection(faces))
	}
	style := material.Label(s.theme, size, value)
	style.Shaper = hudPreviewShaper
	style.Color = fg
	style.MaxLines = 1
	style.Font.Weight = font.SemiBold
	switch s.watermarkUI.state.Font {
	case appearance.FontInter, "":
		style.Font.Typeface = "Inter"
	case appearance.FontSegoe:
		style.Font.Typeface = "Segoe UI"
	case appearance.FontArial:
		style.Font.Typeface = "Arial"
	default:
		style.Font.Typeface = font.Typeface(s.watermarkUI.state.Font)
	}
	return style.Layout(gtx)
}
