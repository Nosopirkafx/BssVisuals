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
			return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return s.watermarkToggle(gtx, "Show watermark", e.state.Visible, &e.visible, &e.visibleMotion)
					}), gap(20),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return s.watermarkToggle(gtx, "Glow", e.state.Glow, &e.glow, &e.glowMotion)
					}))
			})
		}), gap(12),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Gap: gtx.Dp(12)}.Layout(gtx,
				layout.Flexed(0.47, s.watermarkBuilder),
				layout.Flexed(0.53, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(s.watermarkPreview), gap(12), layout.Rigid(s.watermarkProperties))
				}))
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
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Builder") }), gap(10)}
		for i, kind := range e.state.Blocks {
			b := e.block(kind)
			if b == nil {
				continue
			}
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.watermarkBlockRow(gtx, b, i) }), layout.Rigid(s.rule))
		}
		if len(e.state.Blocks) == 0 {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, "No blocks", 13, font.Normal, black.muted)
			}))
		}
		children = append(children, gap(10), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.watermarkButton(gtx, &e.add, "+ Add block", len(e.state.Blocks) < len(e.blocks))
		}))
		if e.picker {
			for i := range e.blocks {
				b := &e.blocks[i]
				if slices.Contains(e.state.Blocks, b.kind) {
					continue
				}
				children = append(children, gap(4), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.watermarkButton(gtx, &b.add, b.title, true) }))
			}
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (s *shell) watermarkBlockRow(gtx layout.Context, b *watermarkBlock, index int) layout.Dimensions {
	e := &s.watermarkUI
	gtx.Constraints.Min.Y = gtx.Dp(watermarkRowHeight - 1)
	gtx.Constraints.Max.Y = gtx.Constraints.Min.Y
	bg := black.surface
	if e.selected == b.kind || b.selectBlock.Hovered() {
		bg = black.hover
	}
	if e.dragTarget == index {
		bg = rgb(0x4c4230)
	}
	fillRounded(gtx, gtx.Constraints.Min, 5, bg)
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
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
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
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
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
							return s.watermarkButton(gtx, &item.use, label, e.pinned != item.item.ID)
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
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Preview") }), gap(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, gtx.Dp(82)))
				fillRounded(gtx, gtx.Constraints.Min, 6, black.background)
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if !e.state.Visible {
						return s.label(gtx, "Watermark hidden", 12, font.Normal, black.muted)
					}
					return layout.UniformInset(8).Layout(gtx, s.watermarkSurface)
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
	floatScale := float32(state.Scale) / 100
	if floatScale <= 0 {
		floatScale = 1
	}
	alpha := float32(state.Opacity) / 100
	if alpha == 0 {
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
			children := []layout.FlexChild{}
			for _, kind := range state.Blocks {
				if kind == "image" && e.sticker.Src.Size().X == 0 {
					continue
				}
				if len(children) > 0 {
					children = append(children, gap(5), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.watermarkLabel(gtx, "·", 12*unit.Sp(floatScale), separator)
					}), gap(5))
				}
				if kind == "image" {
					children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						px := gtx.Dp(unit.Dp(24 * floatScale))
						gtx.Constraints = layout.Exact(image.Pt(px, px))
						return e.sticker.Layout(gtx)
					}))
					continue
				}
				value := state.Text
				if e.textDirty && e.text.Text() != "" {
					value = e.text.Text()
				}
				value = previewBlockText(kind, value, state.Started, gtx.Now)
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return s.watermarkLabel(gtx, value, 13*unit.Sp(floatScale), fg)
				}))
			}
			if len(children) == 0 {
				return s.label(gtx, "No visible blocks", 12, font.Normal, black.muted)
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
