package nativeui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

type feature struct {
	name, description string
}

var visualFeatures = []feature{
	{"Watermark", "Text, color and appearance"},
	{"Buff Panel", "Buff selection and timers"},
	{"HUD editor", "Placement, size and opacity"},
}

var toolFeatures = []feature{
	{"Crafting Calculator", "Recipes and inventory"},
}

var settingFeatures = []feature{
	{"Profiles", "Saved configurations"},
	{"General", "Application appearance"},
}

func (s *shell) page(gtx layout.Context) layout.Dimensions {
	return s.pageFor(gtx, s.selected, true)
}

func (s *shell) pageFor(gtx layout.Context, index int, interactive bool) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.label(gtx, s.tabs[index].name, 24, font.Bold, black.text)
		}), gap(16),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			switch index {
			case 0:
				return s.overview(gtx, interactive)
			case 1:
				return s.featurePanel(gtx, "HUD", visualFeatures)
			case 2:
				return s.featurePanel(gtx, "Tools", toolFeatures)
			case 3:
				return s.featurePanel(gtx, "Settings", settingFeatures)
			default:
				return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, "Coming soon", 14, font.Medium, black.muted)
				})
			}
		}),
	)
}

func (s *shell) panel(gtx layout.Context, content layout.Widget) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Min
		fillRounded(gtx, size, 12, black.border)
		inner := image.Rect(1, 1, size.X-1, size.Y-1)
		paint.FillShape(gtx.Ops, black.surface, clip.UniformRRect(inner, gtx.Dp(11)).Op(gtx.Ops))
		return layout.Dimensions{Size: size}
	}, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(16).Layout(gtx, content)
	})
}

func (s *shell) featurePanel(gtx layout.Context, title string, features []feature) layout.Dimensions {
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.cardHeading(gtx, title)
			}), gap(10),
		}
		for _, feature := range features {
			children = append(children,
				layout.Rigid(s.rule),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.featureRow(gtx, feature) }),
			)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (s *shell) rule(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, 1)
	paint.FillShape(gtx.Ops, black.divider, clip.Rect{Max: size}.Op())
	return layout.Dimensions{Size: size}
}

func (s *shell) featureRow(gtx layout.Context, feature feature) layout.Dimensions {
	return layout.Inset{Top: 12, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, feature.name, 14, font.Medium, black.text)
					}), gap(3),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, feature.description, 12, font.Normal, black.muted)
					}),
				)
			}), gap(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, "WebUI", 11, font.Normal, black.muted)
			}),
		)
	})
}
