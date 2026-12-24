package nativeui

import (
	"image"
	"net/http"

	"bssvisuals/internal/appearance"
	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

type generalOption struct {
	value, label string
	click        widget.Clickable
	selection    tween
	hover        tween
	disabled     bool
}

type generalEditor struct {
	status  string
	font    [8]generalOption
	hud     [2]generalOption
	accent  [6]generalOption
	enabled bool
}

func newGeneralEditor() generalEditor {
	e := generalEditor{}
	fonts := [][2]string{
		{appearance.FontInter, "Inter"},
		{"roboto", "Roboto"},
		{"nunito", "Nunito"},
		{"spacegrotesk", "Space Grotesk"},
		{"cormorantgaramond", "Cormorant Garamond"},
		{"jetbrainsmono", "JetBrains Mono"},
		{appearance.FontSegoe, "Segoe UI"},
		{appearance.FontArial, "Arial"},
	}
	for i, option := range fonts {
		e.font[i] = generalOption{value: option[0], label: option[1]}
	}
	e.hud[0] = generalOption{value: "color", label: "Color"}
	e.hud[1] = generalOption{value: "bss", label: "BSS Style"}
	accents := [][2]string{
		{appearance.AccentHoney, "Honey"},
		{appearance.AccentMint, "Mint"},
		{appearance.AccentLilac, "Lilac"},
		{appearance.AccentSky, "Sky"},
		{appearance.AccentRose, "Rose"},
		{appearance.AccentPeach, "Peach"},
	}
	for i, option := range accents {
		e.accent[i] = generalOption{value: option[0], label: option[1]}
	}
	return e
}

func (e *generalEditor) selectedAccent(state appearance.Watermark) string {
	if state.Accent == "" {
		return appearance.AccentHoney
	}
	return state.Accent
}

func (s *shell) updateMiscPage(gtx layout.Context) {
	e := &s.miscUI
	s.watermarkUI.sync()
	state := s.watermarkUI.state
	e.enabled = true
	change := map[string]any{}
	for i := range e.font {
		if e.font[i].click.Clicked(gtx) && state.Font != e.font[i].value {
			change["font"] = e.font[i].value
		}
	}
	for i := range e.hud {
		value := e.hud[i].value == "bss"
		if e.hud[i].click.Clicked(gtx) && state.BSSStyle != value {
			change["bssStyle"] = value
		}
	}
	if !state.BSSStyle {
		for i := range e.accent {
			if e.accent[i].click.Clicked(gtx) && e.selectedAccent(state) != e.accent[i].value {
				change["accent"] = e.accent[i].value
			}
		}
	}
	if len(change) == 0 {
		return
	}
	var updated appearance.Watermark
	if err := s.watermarkUI.connection.request(http.MethodPut, "/api/watermark", change, &updated); err != nil {
		e.status = err.Error()
		return
	}
	e.status = ""
	s.watermarkUI.state = updated
}

func (s *shell) syncGeneralOptions(gtx layout.Context, state appearance.Watermark) {
	e := &s.miscUI
	selectedFont := state.Font
	if selectedFont == "" {
		selectedFont = appearance.FontInter
	}
	for i := range e.font {
		e.font[i].selection.set(gtx, float32(boolValue(e.font[i].value == selectedFont)), s.motion.duration(s.motion.hover), s.motion.easing)
		if !e.font[i].click.Pressed() {
			target := float32(0)
			if e.font[i].click.Hovered() {
				target = 1
			}
			e.font[i].hover.set(gtx, target, s.motion.duration(s.motion.hover), s.motion.easing)
		}
	}
	for i := range e.hud {
		selected := e.hud[i].value == "bss"
		e.hud[i].selection.set(gtx, float32(boolValue(selected == state.BSSStyle)), s.motion.duration(s.motion.hover), s.motion.easing)
		if !e.hud[i].click.Pressed() {
			target := float32(0)
			if e.hud[i].click.Hovered() {
				target = 1
			}
			e.hud[i].hover.set(gtx, target, s.motion.duration(s.motion.hover), s.motion.easing)
		}
	}
	selectedAccent := e.selectedAccent(state)
	for i := range e.accent {
		e.accent[i].disabled = state.BSSStyle
		selection := float32(boolValue(e.accent[i].value == selectedAccent))
		e.accent[i].selection.set(gtx, selection, s.motion.duration(s.motion.hover), s.motion.easing)
		target := float32(0)
		if !state.BSSStyle && (e.accent[i].click.Hovered() || e.accent[i].click.Pressed()) {
			target = 1
		}
		e.accent[i].hover.set(gtx, target, s.motion.duration(s.motion.hover), s.motion.easing)
	}
}

func boolValue(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (s *shell) miscPage(gtx layout.Context, interactive bool) layout.Dimensions {
	if !interactive {
		gtx = gtx.Disabled()
	}
	e := &s.miscUI
	state := s.watermarkUI.state
	s.syncGeneralOptions(gtx, state)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(10)}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, "Misc", 24, font.Bold, black.text)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, "General", 13, font.Medium, black.muted)
				}))
		}), gap(14),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, "Choose the font and accent color for your settings and in-game overlays.", 12, font.Normal, black.muted)
					}), gap(16),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.generalSection(gtx, "Font", func(gtx layout.Context) layout.Dimensions {
							return s.generalOptions(gtx, e.font[:], 4, false)
						})
					}), gap(18),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.generalSection(gtx, "HUD style", func(gtx layout.Context) layout.Dimensions {
							return s.generalOptions(gtx, e.hud[:], 2, false)
						})
					}), gap(18),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.generalSection(gtx, "Accent color", func(gtx layout.Context) layout.Dimensions {
							return s.generalOptions(gtx, e.accent[:], 6, false)
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if e.status == "" {
							return layout.Dimensions{}
						}
						return layout.Inset{Top: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return s.label(gtx, e.status, 12, font.Normal, rgb(0xf19a91))
						})
					}),
				)
			})
		}),
	)
}

func (s *shell) generalSection(gtx layout.Context, title string, content layout.Widget) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, title) }), gap(10),
		layout.Rigid(content))
}

func (s *shell) generalOptions(gtx layout.Context, options []generalOption, columns int, disabled bool) layout.Dimensions {
	if disabled {
		gtx = gtx.Disabled()
	}
	width := gtx.Constraints.Max.X
	if width <= 0 {
		return layout.Dimensions{}
	}
	gapPx := gtx.Dp(8)
	columnWidth := (width - gapPx*(columns-1)) / columns
	rows := (len(options) + columns - 1) / columns
	children := make([]layout.FlexChild, 0, rows)
	for row := 0; row < rows; row++ {
		row := row
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			rowChildren := make([]layout.FlexChild, 0, columns)
			for column := 0; column < columns; column++ {
				index := row*columns + column
				if index >= len(options) {
					rowChildren = append(rowChildren, gap(0))
					continue
				}
				option := &options[index]
				rowChildren = append(rowChildren, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = columnWidth
					gtx.Constraints.Max.X = columnWidth
					return s.generalOption(gtx, option, disabled || option.disabled)
				}))
				if column < columns-1 {
					rowChildren = append(rowChildren, gap(8))
				}
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, rowChildren...)
		}))
		if row < rows-1 {
			children = append(children, gap(8))
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

func (s *shell) generalOption(gtx layout.Context, option *generalOption, disabled bool) layout.Dimensions {
	if disabled {
		gtx = gtx.Disabled()
	}
	return option.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.LabelOp(option.label).Add(gtx.Ops)
		semantic.EnabledOp(!disabled).Add(gtx.Ops)
		selection := option.selection.value(gtx.Now)
		hover := option.hover.value(gtx.Now)
		accent := rgb(appearance.AccentRGB(s.watermarkUI.state.Accent))
		if disabled {
			selection, hover = 0, 0
		}
		border := blendColor(blendColor(black.border, black.muted, 0.35), accent, selection)
		bg := blendColor(blendColor(black.raised, black.hover, hover), blendColor(black.raised, accent, 0.14), selection)
		fg := blendColor(black.text, accent, selection)
		if disabled {
			border = blendColor(black.border, black.background, 0.35)
			bg = blendColor(black.raised, black.background, 0.45)
			fg = black.muted
		}
		return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			fillRounded(gtx, size, 8, border)
			paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: size}.Inset(1), gtx.Dp(7)).Op(gtx.Ops))
			if gtx.Focused(&option.click) {
				focusOutline(gtx, size, 8, black.muted)
			}
			return layout.Dimensions{Size: size}
		}, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, option.label, 12, font.Medium, fg)
				})
			})
		})
	})
}
