package nativeui

import (
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// debugPanel хранит экспериментальные настройки отдельно от постоянных настроек приложения.
type debugPanel struct {
	theme  *material.Theme
	family widget.Enum
	weight widget.Enum
}

func newDebugPanel(choice fontChoice) *debugPanel {
	theme := material.NewTheme()
	theme.Face = "Segoe UI"
	theme.Palette = material.Palette{Bg: black.background, Fg: black.text, ContrastBg: black.accent, ContrastFg: black.onAccent}
	t := &debugPanel{theme: theme}
	t.family.Value = string(choice.family)
	for _, weight := range fontWeights {
		if weight.weight == choice.navWeight {
			t.weight.Value = weight.name
		}
	}
	return t
}

func (t *debugPanel) layout(gtx layout.Context) fontChoice {
	paint.Fill(gtx.Ops, black.background)
	layout.UniformInset(18).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				label := material.Label(t.theme, 22, "Debug Panel")
				label.Font.Weight = font.Bold
				return label.Layout(gtx)
			}), gap(6),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				label := material.Label(t.theme, 13, "Changes apply to Native UI instantly.")
				label.Color = black.muted
				return label.Layout(gtx)
			}), gap(18),
			layout.Rigid(material.Label(t.theme, 15, "Font family").Layout), gap(3),
		}
		for _, family := range fontFamilies {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.RadioButton(t.theme, &t.family, family.name, family.name).Layout(gtx)
			}))
		}
		children = append(children, gap(12),
			layout.Rigid(material.Label(t.theme, 15, "Navigation weight").Layout), gap(3),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				weights := make([]layout.FlexChild, 0, len(fontWeights))
				for _, weight := range fontWeights {
					weights = append(weights, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return material.RadioButton(t.theme, &t.weight, weight.name, weight.name).Layout(gtx)
					}))
				}
				return layout.Flex{}.Layout(gtx, weights...)
			}),
		)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
	choice := fontChoice{family: font.Typeface(t.family.Value), navWeight: defaultFontChoice().navWeight}
	for _, weight := range fontWeights {
		if weight.name == t.weight.Value {
			choice.navWeight = weight.weight
		}
	}
	return choice
}
