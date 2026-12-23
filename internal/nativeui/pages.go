package nativeui

import (
	"image"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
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
				return s.featurePanel(gtx, "HUD", visualFeatures, nil)
			case 2:
				return s.featurePanel(gtx, "Tools", toolFeatures, nil)
			case 3:
				return s.featurePanel(gtx, "Settings", settingFeatures, nil)
			default:
				return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, "Coming soon", 14, font.Medium, black.muted)
				})
			}
		}),
	)
}

func (s *shell) overview(gtx layout.Context, interactive bool) layout.Dimensions {
	var shortcuts [3]*widget.Clickable
	if interactive {
		for i := range shortcuts {
			shortcuts[i] = &s.shortcuts[i]
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return s.label(gtx, "Native UI", 17, font.SemiBold, black.text)
							}), gap(4),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return s.label(gtx, "Settings are available in WebUI during the transition.", 13, font.Normal, black.muted)
							}),
						)
					}), gap(16),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							fillRounded(gtx, gtx.Constraints.Min, 5, black.raised)
							return layout.Dimensions{Size: gtx.Constraints.Min}
						}, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: 6, Bottom: 6, Left: 10, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return s.label(gtx, "BETA", 11, font.Medium, black.muted)
							})
						})
					}),
				)
			})
		}), gap(12),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Gap: gtx.Dp(12)}.Layout(gtx,
				layout.Flexed(0.56, func(gtx layout.Context) layout.Dimensions {
					return s.featurePanel(gtx, "Visuals", visualFeatures, shortcuts[0])
				}),
				layout.Flexed(0.44, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.featurePanel(gtx, "Tools", toolFeatures, shortcuts[1])
						}), gap(12),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.featurePanel(gtx, "Settings", settingFeatures, shortcuts[2])
						}),
					)
				}),
			)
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

func (s *shell) featurePanel(gtx layout.Context, title string, features []feature, shortcut *widget.Clickable) layout.Dimensions {
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				heading := func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, title, 16, font.SemiBold, black.text)
				}
				if shortcut == nil {
					return heading(gtx)
				}
				return shortcut.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					semantic.Button.Add(gtx.Ops)
					fg := black.muted
					if shortcut.Hovered() || gtx.Focused(shortcut) {
						fg = black.text
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, heading),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return fixedIcon(gtx, s.arrow, 17, fg)
						}),
					)
				})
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
