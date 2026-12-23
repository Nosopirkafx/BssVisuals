package nativeui

import (
	"bssvisuals/internal/appearance"
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"sort"
	"sync"
	"time"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"golang.org/x/image/webp"
)

//go:embed discord-banner.webp
var discordBannerData []byte

var discordBannerImage = sync.OnceValue(func() paint.ImageOp {
	img, err := webp.Decode(bytes.NewReader(discordBannerData))
	if err != nil {
		return paint.ImageOp{}
	}
	return paint.NewImageOp(img)
})

// OverviewInfo передаёт в Gio только доступные данные текущего сеанса.
type OverviewInfo struct {
	Started          time.Time
	InventorySaved   func() time.Time
	ProfileName      func() string
	UsageCounts      func() map[string]uint64
	RecordFeatureUse func(string) error
	OpenDiscord      func() bool
	ReadRobloxSync   func() appearance.RobloxSyncState
	SetRobloxSync    func(bool) error
	Exit             func()
}

type overviewShortcut struct {
	id                 string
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
	syncState                             appearance.RobloxSyncState
	syncError                             string
	hudMotion                             tween
	hudSwitch, previousUpdate, nextUpdate widget.Clickable
	discordJoin                           widget.Clickable
	discordOpenFailed                     bool
	leftArrow                             *widget.Icon
	syncCheck, syncCross, syncClock       *widget.Icon
	banner                                widget.Image
	lastRefresh, inventorySaved           time.Time
	usage                                 map[string]uint64
	profileName                           string
}

func newOverviewState() overviewState {
	return overviewState{
		shortcuts: []overviewShortcut{
			{id: "visuals/watermark", title: "Watermark", description: "Appearance and content", tab: 1, icon: newIcon(icons.ImagePhoto)},
			{id: "visuals/buffs", title: "Buff Panel", description: "Tracked buffs and stacks", tab: 1, icon: newIcon(icons.ActionTrackChanges)},
			{id: "visuals/hud", title: "HUD Editor", description: "Position, size and opacity", tab: 1, icon: newIcon(icons.ActionSettingsOverscan)},
			{id: "tools/crafting", title: "Crafting Calculator", description: "Recipes and inventory", tab: 2, icon: newIcon(icons.ActionBuild)},
			{id: "visuals/general", title: "Visuals Misc", description: "Appearance settings", tab: 1, icon: newIcon(icons.ActionSettings)},
			{id: "config", title: "Profiles", description: "Saved configurations", tab: 3, icon: newIcon(icons.ActionAccountCircle)},
		},
		updates: []updateEntry{
			{title: "Native UI", description: "A new settings window with animated navigation and a live Debug Panel.", icon: newIcon(icons.ActionDashboard), color: rgb(0x465b86)},
			{title: "HUD customization", description: "Fine-tune the size, opacity and position of both overlays.", icon: newIcon(icons.ActionSettingsOverscan), color: rgb(0x38695c)},
			{title: "Crafting Calculator", description: "Scan your inventory and calculate missing crafting ingredients.", icon: newIcon(icons.ActionBuild), color: rgb(0x826540)},
		},
		leftArrow: newIcon(icons.NavigationChevronLeft),
		syncCheck: newIcon(icons.NavigationCheck), syncCross: newIcon(icons.NavigationClose), syncClock: newIcon(icons.ActionSchedule),
		banner:      widget.Image{Src: discordBannerImage(), Fit: widget.Cover, Position: layout.E},
		profileName: "Current.bssv",
	}
}

func (s *shell) updateOverview(gtx layout.Context) {
	o := &s.overviewUI
	if o.info.ReadRobloxSync != nil {
		o.syncState = o.info.ReadRobloxSync()
		o.hudPreview = o.syncState.Enabled()
	}
	for i := range o.shortcuts {
		if o.shortcuts[i].click.Clicked(gtx) {
			s.recordFeatureUse(o.shortcuts[i].id)
			s.openFeature(o.shortcuts[i].tab, o.shortcuts[i].id)
		}
	}
	if o.hudSwitch.Clicked(gtx) {
		if o.info.SetRobloxSync == nil {
			o.hudPreview = !o.hudPreview
		} else if o.syncState.ToggleAvailable() {
			if err := o.info.SetRobloxSync(!o.hudPreview); err != nil {
				o.syncError = err.Error()
			} else {
				o.syncError = ""
			}
			o.syncState = o.info.ReadRobloxSync()
			o.hudPreview = o.syncState.Enabled()
		}
	}
	if o.previousUpdate.Clicked(gtx) {
		o.updateIndex = (o.updateIndex + len(o.updates) - 1) % len(o.updates)
	}
	if o.nextUpdate.Clicked(gtx) {
		o.updateIndex = (o.updateIndex + 1) % len(o.updates)
	}
	if o.discordJoin.Clicked(gtx) && o.info.OpenDiscord != nil {
		o.discordOpenFailed = !o.info.OpenDiscord()
	}
}

func (s *shell) recordFeatureUse(id string) {
	o := &s.overviewUI
	if o.info.RecordFeatureUse != nil {
		if err := o.info.RecordFeatureUse(id); err != nil {
			fmt.Printf("  [nativeui] feature usage: %v\n", err)
		}
		o.lastRefresh = time.Time{}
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
			if o.info.ProfileName != nil {
				o.profileName = o.info.ProfileName()
			}
			if o.info.UsageCounts != nil {
				o.usage = o.info.UsageCounts()
			}
		}
		gtx.Execute(op.InvalidateCmd{At: o.lastRefresh.Add(time.Second)})
		if o.info.ReadRobloxSync != nil {
			gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(250 * time.Millisecond)})
		}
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
				layout.Flexed(0.42, func(gtx layout.Context) layout.Dimensions { return s.discordCard(gtx, interactive) }),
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
	statusColor := rgb(0xd98282)
	statusIcon := o.syncCross
	canToggle := true
	description := "Connect BSS Visuals to Roblox"
	if !o.info.Started.IsZero() {
		connected = "Detected"
		statusColor = rgb(0x7edd99)
		statusIcon = o.syncCheck
		seconds := max(int64(0), int64(gtx.Now.Sub(o.info.Started)/time.Second))
		elapsed = fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	if o.info.ReadRobloxSync != nil {
		state := o.syncState
		canToggle = state.ToggleAvailable()
		switch state.Status {
		case appearance.SyncReady:
			connected = "Ready to Sync"
			statusColor = rgb(0xf0cd73)
			statusIcon = o.syncClock
		case appearance.SyncConnecting:
			connected = "Syncing…"
			statusColor = rgb(0xf0cd73)
			statusIcon = o.syncClock
		case appearance.SyncActive:
			connected = "Synced"
			statusColor = rgb(0x7edd99)
			statusIcon = o.syncCheck
		case appearance.SyncDisconnecting:
			connected = "Disconnecting…"
			statusColor = rgb(0xf0cd73)
			statusIcon = o.syncClock
		}
		if state.Started > 0 {
			seconds := max(int64(0), (gtx.Now.UnixMilli()-state.Started)/1000)
			elapsed = fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
		}
		if state.Message != "" {
			description = state.Message
		} else if o.syncError != "" {
			description = o.syncError
		}
	}
	drawToggle := func(gtx layout.Context) layout.Dimensions {
		semantic.Switch.Add(gtx.Ops)
		semantic.LabelOp("Roblox Sync").Add(gtx.Ops)
		semantic.SelectedOp(o.hudPreview).Add(gtx.Ops)
		size := image.Pt(gtx.Dp(44), gtx.Dp(24))
		target := float32(0)
		if o.hudPreview {
			target = 1
		}
		progress := o.hudMotion.set(gtx, target, s.motion.duration(120*time.Millisecond), s.motion.easing)
		track := blendColor(rgb(0x414141), rgb(0x4c926e), progress)
		if !canToggle {
			track = rgb(0x323232)
		}
		// Обводка и диаметр кружка одинаковы в обоих состояниях.
		fillRounded(gtx, size, 12, black.border)
		border := max(1, gtx.Dp(1))
		inner := image.Rect(border, border, size.X-border, size.Y-border)
		paint.FillShape(gtx.Ops, track, clip.UniformRRect(inner, gtx.Dp(11)).Op(gtx.Ops))
		knobSize := gtx.Dp(18)
		padding := (size.Y - knobSize) / 2
		x := padding + int(float32(size.X-knobSize-2*padding)*progress+0.5)
		circle := image.Rect(x, padding, x+knobSize, padding+knobSize)
		paint.FillShape(gtx.Ops, rgb(0xe8e8e8), clip.Ellipse(circle).Op(gtx.Ops))
		return layout.Dimensions{Size: size}
	}
	return s.overviewCard(gtx, 76, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Roblox Sync") }), gap(4),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, description, 12, font.Normal, black.muted)
					}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if interactive && canToggle {
					return o.hudSwitch.Layout(gtx, drawToggle)
				}
				return drawToggle(gtx)
			}), gap(20), layout.Rigid(s.headerDivider), gap(16),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(136)
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return fixedIcon(gtx, statusIcon, 15, statusColor) }), gap(5),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return s.label(gtx, connected, 13, font.SemiBold, statusColor)
							}))
					}), gap(3),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, "Roblox", 11, font.Normal, black.muted)
					}))
			}), gap(24),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(82)
				return s.overviewMetric(gtx, "Session", elapsed)
			}),
		)
	})
}

func (s *shell) overviewMetric(gtx layout.Context, label, value string) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.label(gtx, value, 15, font.SemiBold, black.text) }), gap(3),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.label(gtx, label, 11, font.Normal, black.muted) }),
	)
}

func (o *overviewState) frequentShortcuts() []*overviewShortcut {
	ranked := make([]*overviewShortcut, len(o.shortcuts))
	for i := range o.shortcuts {
		ranked[i] = &o.shortcuts[i]
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		return o.usage[ranked[i].id] > o.usage[ranked[j].id]
	})
	return ranked[:min(4, len(ranked))]
}

func (s *shell) quickAccess(gtx layout.Context, interactive bool) layout.Dimensions {
	return s.overviewCard(gtx, 208, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.cardHeading(gtx, "Frequently Used") }), gap(8)}
		for _, item := range s.overviewUI.frequentShortcuts() {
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
	rows := []struct{ label, value string }{{"Profile", s.overviewUI.profileName}, {"Hive color", "Not set"}, {"Inventory saved", saved}}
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
							gtx.Constraints.Max.X = gtx.Constraints.Max.X * 2 / 3
							label := material.Label(s.theme, 13, row.value)
							label.Font.Weight, label.Color, label.MaxLines = font.SemiBold, black.text, 1
							return label.Layout(gtx)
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

func (s *shell) discordCard(gtx layout.Context, interactive bool) layout.Dimensions {
	o := &s.overviewUI
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(146))
	gtx.Constraints = layout.Exact(size)
	bounds := clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(12)).Push(gtx.Ops)
	defer bounds.Pop()
	paint.Fill(gtx.Ops, rgb(0x24204b))
	if o.banner.Src.Size().X > 0 {
		o.banner.Layout(gtx)
	}
	layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = int(float32(gtx.Constraints.Max.X) * 0.66)
		gtx.Constraints.Min.X = 0
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, "BSS Visuals on Discord", 16, font.Bold, black.text)
			}), gap(6),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				description := "Share setups and follow development."
				if o.discordOpenFailed {
					description = "Could not open Discord. Try again."
				}
				return s.label(gtx, description, 12, font.Normal, rgb(0xe4e5ff))
			}), gap(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = 0
				draw := func(gtx layout.Context) layout.Dimensions {
					semantic.Button.Add(gtx.Ops)
					return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						bg := rgb(0xe3e5ff)
						if interactive && o.discordJoin.Hovered() {
							bg = rgb(0xd0d5ff)
						}
						fillRounded(gtx, gtx.Constraints.Min, 6, bg)
						return layout.Dimensions{Size: gtx.Constraints.Min}
					}, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 7, Bottom: 7, Left: 11, Right: 11}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return s.label(gtx, "Join Discord", 12, font.SemiBold, rgb(0x343867))
						})
					})
				}
				if interactive && o.info.OpenDiscord != nil {
					return o.discordJoin.Layout(gtx, draw)
				}
				semantic.EnabledOp(false).Add(gtx.Ops)
				return draw(gtx)
			}),
		)
	})
	return layout.Dimensions{Size: size}
}
