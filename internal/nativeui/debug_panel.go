package nativeui

import (
	"fmt"
	"math"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// debugPanel хранит экспериментальные настройки отдельно от постоянных настроек приложения.
type debugPanel struct {
	theme                  *material.Theme
	family                 widget.Enum
	weight                 widget.Enum
	scroll                 layout.List
	enabled                widget.Bool
	indicator, page, hover widget.Float
	easing                 widget.Enum
	reset                  widget.Clickable
}

func newDebugPanel(choice fontChoice, motion motionChoice) *debugPanel {
	theme := material.NewTheme()
	theme.Face = "Segoe UI"
	theme.Palette = material.Palette{Bg: black.background, Fg: black.text, ContrastBg: black.accent, ContrastFg: black.onAccent}
	t := &debugPanel{theme: theme, scroll: layout.List{Axis: layout.Vertical}}
	t.setMotion(motion)
	t.family.Value = string(choice.family)
	for _, weight := range fontWeights {
		if weight.weight == choice.navWeight {
			t.weight.Value = weight.name
		}
	}
	return t
}

const maxMotionDuration = 600 * time.Millisecond

func (t *debugPanel) setMotion(choice motionChoice) {
	t.enabled.Value = choice.enabled
	t.indicator.Value = float32(choice.indicator) / float32(maxMotionDuration)
	t.page.Value = float32(choice.page) / float32(maxMotionDuration)
	t.hover.Value = float32(choice.hover) / float32(maxMotionDuration)
	t.easing.Value = choice.easing
}

func sliderDuration(slider *widget.Float) time.Duration {
	return time.Duration(math.Round(float64(slider.Value)*60)) * 10 * time.Millisecond
}

func (t *debugPanel) durationSlider(gtx layout.Context, name string, slider *widget.Float) layout.Dimensions {
	slider.Update(gtx)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.Label(t.theme, 13, fmt.Sprintf("%s · %d ms", name, sliderDuration(slider).Milliseconds())).Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return material.Slider(t.theme, slider).Layout(gtx)
		}),
	)
}

func (t *debugPanel) layout(gtx layout.Context) (fontChoice, motionChoice) {
	paint.Fill(gtx.Ops, black.background)
	if t.reset.Clicked(gtx) {
		t.setMotion(defaultMotionChoice())
	}
	t.scroll.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.UniformInset(18).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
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
				gap(18), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					label := material.Label(t.theme, 18, "Animations")
					label.Font.Weight = font.Bold
					return label.Layout(gtx)
				}), gap(6),
				layout.Rigid(material.CheckBox(t.theme, &t.enabled, "Enable animations").Layout),
				gap(8),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return t.durationSlider(gtx, "Tab indicator", &t.indicator)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return t.durationSlider(gtx, "Page crossfade", &t.page) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return t.durationSlider(gtx, "Hover", &t.hover) }),
				gap(8), layout.Rigid(material.Label(t.theme, 15, "Easing").Layout),
			)
			for _, curve := range []string{"Linear", "Ease out", "Ease in-out"} {
				children = append(children, layout.Rigid(material.RadioButton(t.theme, &t.easing, curve, curve).Layout))
			}
			children = append(children, gap(8), layout.Rigid(material.Button(t.theme, &t.reset, "Reset animations").Layout))
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})
	})
	choice := fontChoice{family: font.Typeface(t.family.Value), navWeight: defaultFontChoice().navWeight}
	for _, weight := range fontWeights {
		if weight.name == t.weight.Value {
			choice.navWeight = weight.weight
		}
	}
	return choice, motionChoice{
		enabled: t.enabled.Value, indicator: sliderDuration(&t.indicator),
		page: sliderDuration(&t.page), hover: sliderDuration(&t.hover), easing: t.easing.Value,
	}
}
