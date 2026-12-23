package nativeui

import (
	"image"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

const sectionSidebarWidth = unit.Dp(192)

type sectionCard struct {
	title string
	rows  []string
}

type sectionLink struct {
	id, title string
	icon      *widget.Icon
	cards     []sectionCard
	click     widget.Clickable
	hover     tween
}

func newSections() [5][]sectionLink {
	return [5][]sectionLink{
		1: {
			{id: "visuals/general", title: "General", icon: newIcon(icons.ActionSettings),
				cards: []sectionCard{{"Appearance", []string{"Theme", "Font", "HUD style"}}, {"Display", []string{"Accent color", "Watermark glow"}}}},
			{id: "visuals/watermark", title: "Watermark", icon: newIcon(icons.ImagePhoto),
				cards: []sectionCard{{"Content", []string{"Image", "Text", "Clock", "Session timer"}}, {"Appearance", []string{"Watermark visibility", "Image library"}}}},
			{id: "visuals/buffs", title: "Buff Panel", icon: newIcon(icons.ActionTrackChanges),
				cards: []sectionCard{{"Tracked buffs", []string{"Red Boost", "Focus", "Precision", "Stinger", "Bear Morph"}}, {"Display", []string{"Preset", "Show stacks", "Hide stacks at x10"}}}},
			{id: "visuals/hud", title: "HUD Editor", icon: newIcon(icons.ActionSettingsOverscan),
				cards: []sectionCard{{"Watermark", []string{"Position X / Y", "Size", "Opacity"}}, {"Buff Panel", []string{"Position X / Y", "Size", "Opacity"}}}},
		},
		2: {
			{id: "tools/crafting", title: "Crafting Calculator", icon: newIcon(icons.ActionBuild),
				cards: []sectionCard{{"Recipe", []string{"Select item", "Amount", "Required materials"}}, {"Saved inventory", []string{"Inventory scan", "Saved materials"}}}},
			{title: "SSA Roller", icon: newIcon(icons.ActionStars),
				cards: []sectionCard{{"Target amulet", []string{"Hive preset", "Required stats"}}, {"Roll status", []string{"Current amulet", "Roll count"}}}},
			{title: "Stump Snail", icon: newIcon(icons.ActionExplore),
				cards: []sectionCard{{"Field setup", []string{"Sprinkler detection", "Field position"}}, {"Token collection", []string{"Session status", "Collected tokens"}}}},
			{title: "Farming Analytics", icon: newIcon(icons.ActionAssessment),
				cards: []sectionCard{{"Session", []string{"Honey gained", "Peak honey / second", "Elapsed"}}, {"Buff history", []string{"Scorching Star", "Red Boost", "Focus", "Precision"}}}},
		},
	}
}

func (s *shell) selectSection(tabIndex, section int) {
	if s.selected == tabIndex && s.sectionSelection[tabIndex] == section {
		return
	}
	s.previous = s.selected
	s.previousSection = s.sectionSelection[s.selected]
	s.previousOffset = s.scroll.Position.Offset
	s.pageChanged = true
	s.selected = tabIndex
	s.sectionSelection[tabIndex] = section
	s.scroll.Position = layout.Position{}
}

func (s *shell) openFeature(tabIndex int, id string) {
	for i := range s.sections[tabIndex] {
		if s.sections[tabIndex][i].id == id {
			s.selectSection(tabIndex, i)
			return
		}
	}
	s.selectTab(tabIndex)
}

func (s *shell) updateSections(gtx layout.Context) {
	for i := range s.sections[s.selected] {
		section := &s.sections[s.selected][i]
		if section.click.Clicked(gtx) && i != s.sectionSelection[s.selected] {
			if section.id != "" {
				s.recordFeatureUse(section.id)
			}
			s.selectSection(s.selected, i)
		}
	}
}

// workspace сохраняет боковое меню неподвижным, а прокрутку применяет
// только к содержимому страницы справа.
func (s *shell) workspace(gtx layout.Context, tabIndex, section int, interactive bool, offsetY int) layout.Dimensions {
	content := func(gtx layout.Context) layout.Dimensions {
		page := func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 22, Bottom: 24, Left: 24, Right: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return s.pageFor(gtx, tabIndex, section, interactive)
			})
		}
		if interactive {
			return s.scroll.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
				return page(gtx)
			})
		}
		viewport := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
		defer viewport.Pop()
		gtx.Constraints.Min.Y = 0
		gtx.Constraints.Max.Y += max(0, offsetY)
		offset := op.Offset(image.Pt(0, -offsetY)).Push(gtx.Ops)
		defer offset.Pop()
		return page(gtx)
	}
	if len(s.sections[tabIndex]) == 0 {
		return content(gtx)
	}
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.sectionSidebar(gtx, tabIndex, section, interactive)
		}),
		layout.Flexed(1, content),
	)
}

func (s *shell) sectionSidebar(gtx layout.Context, tabIndex, selected int, interactive bool) layout.Dimensions {
	size := image.Pt(gtx.Dp(sectionSidebarWidth), gtx.Constraints.Max.Y)
	gtx.Constraints = layout.Exact(size)
	paint.FillShape(gtx.Ops, black.chrome, clip.Rect{Max: size}.Op())
	paint.FillShape(gtx.Ops, black.divider, clip.Rect{Min: image.Pt(size.X-1, 0), Max: size}.Op())
	return layout.Inset{Top: 22, Left: 12, Right: 12, Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return s.cardHeading(gtx, s.tabs[tabIndex].name)
				})
			}), gap(14),
		}
		for i := range s.sections[tabIndex] {
			item := &s.sections[tabIndex][i]
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.sectionButton(gtx, item, i == selected, interactive)
			}), gap(4))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (s *shell) sectionButton(gtx layout.Context, item *sectionLink, selected, interactive bool) layout.Dimensions {
	draw := func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.SelectedOp(selected).Add(gtx.Ops)
		size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(34))
		gtx.Constraints = layout.Exact(size)
		bg := black.chrome
		if selected {
			bg = black.raised
		} else if interactive {
			target := float32(0)
			if item.click.Hovered() || item.click.Pressed() {
				target = 1
			}
			bg = blendColor(black.chrome, black.hover, item.hover.set(gtx, target, s.motion.duration(s.motion.hover), s.motion.easing))
		}
		fillRounded(gtx, size, 6, bg)
		if selected {
			paint.FillShape(gtx.Ops, black.accent, clip.UniformRRect(image.Rect(0, gtx.Dp(7), gtx.Dp(3), size.Y-gtx.Dp(7)), gtx.Dp(2)).Op(gtx.Ops))
		}
		if interactive && gtx.Focused(&item.click) {
			focusOutline(gtx, size, 6, black.muted)
		}
		return layout.Inset{Left: 8, Right: 5}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return fixedIcon(gtx, item.icon, 17, black.text) }), gap(8),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.Y = 0
						return s.label(gtx, item.title, 13, font.SemiBold, black.text)
					})
				}),
			)
		})
	}
	if interactive {
		return item.click.Layout(gtx, draw)
	}
	return draw(gtx)
}

func (s *shell) sectionPreview(gtx layout.Context, section *sectionLink) layout.Dimensions {
	status := "Coming soon"
	if section.id != "" {
		status = "Available in WebUI"
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, section.title, 24, font.Bold, black.text)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return s.label(gtx, status, 12, font.Medium, black.muted)
				}),
			)
		}), gap(16),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Gap: gtx.Dp(12)}.Layout(gtx,
				layout.Flexed(0.58, func(gtx layout.Context) layout.Dimensions {
					return s.previewCard(gtx, section.cards[0])
				}),
				layout.Flexed(0.42, func(gtx layout.Context) layout.Dimensions {
					return s.previewCard(gtx, section.cards[1])
				}),
			)
		}),
	)
}

func (s *shell) previewCard(gtx layout.Context, card sectionCard) layout.Dimensions {
	return s.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.cardHeading(gtx, card.title)
		}), gap(10)}
		for _, row := range card.rows {
			children = append(children, layout.Rigid(s.rule), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 12, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return s.label(gtx, row, 13, font.Medium, black.text)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.label(gtx, "—", 13, font.Normal, black.muted)
						}),
					)
				})
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}
