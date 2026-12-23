package nativeui

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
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

// OverviewInfo передаёт в Gio только доступные данные текущего сеанса.
type OverviewInfo struct {
	Started        time.Time
	InventorySaved func() time.Time
}

type overviewShortcut struct {
	title, description string
	tab                int
	icon               *widget.Icon
	click              widget.Clickable
}

type updateEntry struct {
	title, description string
	icon               *widget.Icon
	color              color.NRGBA
}

type overviewState struct {
	info                                  OverviewInfo
	shortcuts                             []overviewShortcut
	updates                               []updateEntry
	updateIndex                           int
	hudPreview                            bool
	hudSwitch, previousUpdate, nextUpdate widget.Clickable
	leftArrow, community                  *widget.Icon
	lastRefresh, inventorySaved           time.Time
}

func newOverviewState() overviewState {
	return overviewState{
		shortcuts: []overviewShortcut{
			{title: "Watermark", description: "Appearance and content", tab: 1, icon: newIcon(icons.ImagePhoto)},
			{title: "Buff Panel", description: "Tracked buffs and stacks", tab: 1, icon: newIcon(icons.ActionTrackChanges)},
			{title: "HUD Editor", description: "Position, size and opacity", tab: 1, icon: newIcon(icons.ActionSettingsOverscan)},
			{title: "Crafting Calculator", description: "Recipes and inventory", tab: 2, icon: newIcon(icons.ActionBuild)},
		},
		updates: []updateEntry{
			{title: "Native UI", description: "A new settings window with animated navigation and a live Debug Panel.", icon: newIcon(icons.ActionDashboard), color: rgb(0x465b86)},
			{title: "HUD customization", description: "Fine-tune the size, opacity and position of both overlays.", icon: newIcon(icons.ActionSettingsOverscan), color: rgb(0x38695c)},
			{title: "Crafting Calculator", description: "Scan your inventory and calculate missing crafting ingredients.", icon: newIcon(icons.ActionBuild), color: rgb(0x826540)},
		},
		leftArrow: newIcon(icons.NavigationChevronLeft), community: newIcon(icons.CommunicationForum),
	}
}

func (s *shell) updateOverview(gtx layout.Context) {
	o := &s.overviewUI
	for i := range o.shortcuts {
		if o.shortcuts[i].click.Clicked(gtx) {
			s.selectTab(o.shortcuts[i].tab)
		}
	}
	if o.hudSwitch.Clicked(gtx) {
		o.hudPreview = !o.hudPreview
	}
	if o.previousUpdate.Clicked(gtx) {
		o.updateIndex = (o.updateIndex + len(o.updates) - 1) % len(o.updates)
	}
	if o.nextUpdate.Clicked(gtx) {
		o.updateIndex = (o.updateIndex + 1) % len(o.updates)
	}
}

func (s *shell) overview(gtx layout.Context, interactive bool) layout.Dimensions {
	o := &s.overviewUI
	if interactive && !gtx.Now.IsZero() {
		if o.lastRefresh.IsZero() || gtx.Now.Sub(o.lastRefresh) >= time.Second {
			o.lastRefresh = gtx.Now
			if o.info.InventorySaved != nil {
				o.inventorySaved = o.info.InventorySaved()
			}
		}
		gtx.Execute(op.InvalidateCmd{At: o.lastRefresh.Add(time.Second)})
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.hudControl(gtx, interactive) }), gap(12),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Gap: gtx.Dp(12)}.Layout(gtx,
				layout.Flexed(0.58, func(gtx layout.Context) layout.Dimensions { return s.quickAccess(gtx, interactive) }),
				layout.Flexed(0.42, s.currentSetup),
			)
		}), gap(12),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Gap: gtx.Dp(12)}.Layout(gtx,
				layout.Flexed(0.58, func(gtx layout.Context) layout.Dimensions { return s.updateLog(gtx, interactive) }),
				layout.Flexed(0.42, s.discordCard),
			)
		}),
	)
}

func (s *shell) cardHeading(gtx layout.Context, name string) layout.Dimensions {
	return s.label(gtx, name, 16, font.SemiBold, black.text)
}

func (s *shell) overviewCard(gtx layout.Context, height unit.Dp, content layout.Widget) layout.Dimensions {
	// panel добавляет сверху и снизу по 16 dp.
	gtx.Constraints.Min.Y = min(gtx.Dp(height-32), gtx.Constraints.Max.Y)
	return s.panel(gtx, content)
}

func (s *shell) hudControl(gtx layout.Context, interactive bool) layout.Dimensions {
	o := &s.overviewUI
	connected, elapsed := "Not detected", "—"
	if !o.info.Started.IsZero() {
		connected = "Detected"
		seconds := max(int64(0), int64(gtx.Now.Sub(o.info.Started)/time.Second))
		elapsed = fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	drawToggle := func(gtx layout.Context) layout.Dimensions {
		semantic.Switch.Add(gtx.Ops)
		semantic.LabelOp("HUD preview").Add(gtx.Ops)
		semantic.SelectedOp(o.hudPreview).Add(gtx.Ops)
		size := image.Pt(gtx.Dp(44), gtx.Dp(24))
		track, knob := black.border, black.muted
		x := gtx.Dp(3)
		if o.hudPreview {
			track, knob = rgb(0x78b99a), black.onAccent
			x = size.X - gtx.Dp(21)
		}
		fillRounded(gtx, size, 12, track)
		circle := image.Rect(x, gtx.Dp(3), x+gtx.Dp(18), gtx.Dp(21))
		paint.FillShape(gtx.Ops, knob, clip.Ellipse(circle).Op(gtx.Ops))
		return layout.Dimensions{Size: size}
	}
	return s.overviewCard(gtx, 76, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "HUD Control") }), gap(4),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, "Activation control · preview", 12, font.Normal, black.muted)
					}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if interactive {
					return o.hudSwitch.Layout(gtx, drawToggle)
				}
				return drawToggle(gtx)
			}), gap(20), layout.Rigid(s.headerDivider), gap(16),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.overviewMetric(gtx, "Roblox", connected) }), gap(24),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.overviewMetric(gtx, "Session", elapsed) }),
		)
	})
}

func (s *shell) overviewMetric(gtx layout.Context, label, value string) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.label(gtx, value, 15, font.SemiBold, black.text) }), gap(3),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.label(gtx, label, 11, font.Normal, black.muted) }),
	)
}

func (s *shell) quickAccess(gtx layout.Context, interactive bool) layout.Dimensions {
	return s.overviewCard(gtx, 208, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Quick Access") }), gap(8)}
		for i := range s.overviewUI.shortcuts {
			item := &s.overviewUI.shortcuts[i]
			children = append(children, layout.Rigid(s.rule), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				row := func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 7, Bottom: 7}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return fixedIcon(gtx, item.icon, 20, black.muted) }), gap(10),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return s.label(gtx, item.title, 13, font.SemiBold, black.text)
							}), gap(8),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return s.label(gtx, item.description, 11, font.Normal, black.muted)
							}), gap(7),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return fixedIcon(gtx, s.arrow, 17, black.muted) }),
						)
					})
				}
				if !interactive {
					return row(gtx)
				}
				return item.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					semantic.Button.Add(gtx.Ops)
					return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						if item.click.Hovered() || item.click.Pressed() {
							fillRounded(gtx, gtx.Constraints.Min, 5, black.hover)
						}
						return layout.Dimensions{Size: gtx.Constraints.Min}
					}, row)
				})
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (s *shell) currentSetup(gtx layout.Context) layout.Dimensions {
	saved := "Not saved"
	if !s.overviewUI.inventorySaved.IsZero() {
		saved = s.overviewUI.inventorySaved.Local().Format("02 Jan, 15:04")
	}
	rows := []struct{ label, value string }{{"Profile", "Current settings"}, {"Hive color", "Not set"}, {"Inventory saved", saved}}
	return s.overviewCard(gtx, 208, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Current Setup") }), gap(8)}
		for _, row := range rows {
			children = append(children, layout.Rigid(s.rule), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 12, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return s.label(gtx, row.label, 12, font.Normal, black.muted)
						}),
						gap(8), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.label(gtx, row.value, 13, font.SemiBold, black.text)
						}),
					)
				})
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (s *shell) updateLog(gtx layout.Context, interactive bool) layout.Dimensions {
	o := &s.overviewUI
	entry := o.updates[o.updateIndex]
	arrow := func(gtx layout.Context, click *widget.Clickable, icon *widget.Icon, name string) layout.Dimensions {
		draw := func(gtx layout.Context) layout.Dimensions {
			semantic.LabelOp(name).Add(gtx.Ops)
			size := image.Pt(gtx.Dp(25), gtx.Dp(25))
			gtx.Constraints = layout.Exact(size)
			fillRounded(gtx, size, 5, black.border)
			fillRounded(gtx, image.Pt(size.X-1, size.Y-1), 5, black.raised)
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return fixedIcon(gtx, icon, 16, black.text) })
		}
		if interactive {
			return click.Layout(gtx, draw)
		}
		return draw(gtx)
	}
	return s.overviewCard(gtx, 146, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Update Log") }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return arrow(gtx, &o.previousUpdate, o.leftArrow, "Previous update")
					}), gap(8),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, fmt.Sprintf("%d / %d", o.updateIndex+1, len(o.updates)), 12, font.Medium, black.muted)
					}), gap(8),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return arrow(gtx, &o.nextUpdate, s.arrow, "Next update") }),
				)
			}), gap(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(gtx.Dp(104), gtx.Dp(76))
						gtx.Constraints = layout.Exact(size)
						fillRounded(gtx, size, 8, entry.color)
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return fixedIcon(gtx, entry.icon, 48, black.text) })
					}), gap(14),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return s.label(gtx, entry.title, 16, font.SemiBold, black.text)
							}), gap(5),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return s.label(gtx, entry.description, 12, font.Normal, black.muted)
							}),
						)
					}),
				)
			}),
		)
	})
}

func (s *shell) discordCard(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(146))
	gtx.Constraints = layout.Exact(size)
	bounds := clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(12)).Push(gtx.Ops)
	defer bounds.Pop()
	paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: rgb(0x292d73), Stop2: f32.Pt(float32(size.X), float32(size.Y)), Color2: rgb(0x555bb4)}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	// Декоративные круги и значок диалога образуют собственный баннер сообщества.
	for i := 0; i < 3; i++ {
		radius := gtx.Dp(unit.Dp(34 + i*19))
		center := image.Pt(size.X-gtx.Dp(55), size.Y/2)
		r := image.Rectangle{Min: center.Sub(image.Pt(radius, radius)), Max: center.Add(image.Pt(radius, radius))}
		paint.FillShape(gtx.Ops, color.NRGBA{R: 175, G: 182, B: 255, A: 16}, clip.Ellipse(r).Op(gtx.Ops))
	}
	return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, "BSS Visuals on Discord", 16, font.Bold, black.text)
					}), gap(6),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, "Share setups and follow development.", 12, font.Normal, rgb(0xe4e5ff))
					}), gap(10),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						semantic.EnabledOp(false).Add(gtx.Ops)
						gtx.Constraints.Min.X = 0
						return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							fillRounded(gtx, gtx.Constraints.Min, 6, rgb(0xe3e5ff))
							return layout.Dimensions{Size: gtx.Constraints.Min}
						}, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: 7, Bottom: 7, Left: 11, Right: 11}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return s.label(gtx, "Join Discord · Soon", 12, font.SemiBold, rgb(0x343867))
							})
						})
					}),
				)
			}), gap(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fixedIcon(gtx, s.overviewUI.community, 58, rgb(0xe3e5ff))
			}),
		)
	})
}
