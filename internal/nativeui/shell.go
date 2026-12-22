package nativeui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"golang.org/x/image/webp"
)

// Цветовые токены Black из DESIGN.md используются всеми компонентами окна.
var black = struct {
	background, chrome, surface, raised, hover, border, divider,
	text, muted, accent, onAccent color.NRGBA
}{
	background: rgb(0x101010), chrome: rgb(0x121212), surface: rgb(0x181818),
	raised: rgb(0x202020), hover: rgb(0x282828), border: rgb(0x333333), divider: rgb(0x2b2b2b),
	text: rgb(0xf3f3f3), muted: rgb(0xa6a6a6), accent: rgb(0xf0f0f0), onAccent: rgb(0x171717),
}

const (
	navTextSize    = unit.Sp(14)
	navIconSize    = unit.Dp(18)
	navPaddingY    = unit.Dp(10)
	headerHeight   = unit.Dp(66)
	nativeMinWidth = unit.Dp(900)
)

func rgb(value uint32) color.NRGBA {
	return color.NRGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 255}
}

type tab struct {
	name  string
	icon  *widget.Icon
	click widget.Clickable
}

type shell struct {
	theme     *material.Theme
	logo      widget.Image
	tabs      []tab
	selected  int
	minimize  widget.Clickable
	close     widget.Clickable
	shortcuts [3]widget.Clickable
	avatar    *widget.Icon
	minus     *widget.Icon
	cross     *widget.Icon
	arrow     *widget.Icon
	scroll    layout.List
	navWeight font.Weight
}

func newIcon(data []byte) *widget.Icon {
	icon, _ := widget.NewIcon(data)
	return icon
}

func newShell(logo []byte) *shell {
	theme := material.NewTheme()
	if faces, err := loadFontFaces(); err == nil {
		theme.Shaper = text.NewShaper(text.WithCollection(faces))
	} else {
		fmt.Printf("  [nativeui] font assets: %v\n", err)
	}
	theme.Palette = material.Palette{Bg: black.background, Fg: black.text, ContrastBg: black.accent, ContrastFg: black.onAccent}
	s := &shell{
		theme: theme,
		tabs: []tab{
			{name: "Overview", icon: newIcon(icons.ActionDashboard)},
			{name: "Visuals", icon: newIcon(icons.ActionVisibility)},
			{name: "Tools", icon: newIcon(icons.ActionBuild)},
			{name: "Settings", icon: newIcon(icons.ActionSettings)},
			{name: "Misc", icon: newIcon(icons.NavigationMoreHoriz)},
		},
		avatar: newIcon(icons.SocialPersonOutline), minus: newIcon(icons.ContentRemove),
		cross: newIcon(icons.NavigationClose), arrow: newIcon(icons.NavigationChevronRight),
		scroll: layout.List{Axis: layout.Vertical},
	}
	s.setFont(defaultFontChoice())
	if img, err := webp.Decode(bytes.NewReader(logo)); err == nil {
		s.logo = widget.Image{Src: paint.NewImageOp(img), Fit: widget.Contain, Position: layout.Center}
	}
	return s
}

func (s *shell) setFont(choice fontChoice) {
	s.theme.Face = choice.family
	s.navWeight = choice.navWeight
}

func (s *shell) selectTab(index int) {
	if s.selected != index {
		s.selected = index
		s.scroll.Position = layout.Position{}
	}
}

func (s *shell) update(gtx layout.Context) system.Action {
	for i := range s.tabs {
		if s.tabs[i].click.Clicked(gtx) {
			s.selectTab(i)
		}
	}
	for i := range s.shortcuts {
		if s.shortcuts[i].Clicked(gtx) {
			s.selectTab(i + 1)
		}
	}
	if s.minimize.Clicked(gtx) {
		return system.ActionMinimize
	}
	if s.close.Clicked(gtx) {
		return system.ActionClose
	}
	return 0
}

func (s *shell) layout(gtx layout.Context) layout.Dimensions {
	paint.Fill(gtx.Ops, black.background)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(s.header),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return s.scroll.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
				return layout.Inset{Top: 22, Bottom: 24, Left: 24, Right: 24}.Layout(gtx, s.page)
			})
		}),
	)
}

func (s *shell) label(gtx layout.Context, text string, size unit.Sp, weight font.Weight, fg color.NRGBA) layout.Dimensions {
	label := material.Label(s.theme, size, text)
	label.Font.Weight, label.Color = weight, fg
	return label.Layout(gtx)
}

func fixedIcon(gtx layout.Context, icon *widget.Icon, size unit.Dp, fg color.NRGBA) layout.Dimensions {
	px := gtx.Dp(size)
	gtx.Constraints = layout.Exact(image.Pt(px, px))
	if icon == nil {
		return layout.Dimensions{Size: gtx.Constraints.Min}
	}
	return icon.Layout(gtx, fg)
}

func gap(size unit.Dp) layout.FlexChild {
	return layout.Rigid(layout.Spacer{Width: size, Height: size}.Layout)
}

func fillRounded(gtx layout.Context, size image.Point, radius unit.Dp, fg color.NRGBA) {
	paint.FillShape(gtx.Ops, fg, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(radius)).Op(gtx.Ops))
}

func focusOutline(gtx layout.Context, size image.Point, radius unit.Dp, fg color.NRGBA) {
	r := clip.UniformRRect(image.Rect(2, 2, size.X-2, size.Y-2), gtx.Dp(radius)-2)
	paint.FillShape(gtx.Ops, fg, clip.Stroke{Path: r.Path(gtx.Ops), Width: 1}.Op())
}

func (s *shell) header(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(headerHeight))
	gtx.Constraints = layout.Exact(size)
	paint.FillShape(gtx.Ops, black.chrome, clip.Rect{Max: size}.Op())
	paint.FillShape(gtx.Ops, black.divider, clip.Rect{Min: image.Pt(0, size.Y-1), Max: size}.Op())
	return layout.Inset{Left: 16, Right: 10, Top: 7, Bottom: 7}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.Y = 0
		children := []layout.FlexChild{layout.Rigid(s.brand), gap(14), layout.Rigid(s.headerDivider), gap(10)}
		for i := range s.tabs {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.navItem(gtx, i)
			}), gap(3))
		}
		children = append(children,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return moveArea(gtx, gtx.Constraints.Min.X, gtx.Dp(headerHeight-14))
			}),
			gap(6), layout.Rigid(s.profile), gap(12), layout.Rigid(s.headerDivider), gap(6),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.windowButton(gtx, &s.minimize, s.minus, "Minimize")
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.windowButton(gtx, &s.close, s.cross, "Close")
			}),
		)
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
	})
}

func moveArea(gtx layout.Context, width, height int) layout.Dimensions {
	size := gtx.Constraints.Constrain(image.Pt(width, height))
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	system.ActionInputOp(system.ActionMove).Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

func (s *shell) brand(gtx layout.Context) layout.Dimensions {
	var decorations widget.Decorations
	return decorations.LayoutMove(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				px := gtx.Dp(32)
				gtx.Constraints = layout.Exact(image.Pt(px, px))
				if s.logo.Src.Size().X == 0 {
					return layout.Dimensions{Size: gtx.Constraints.Min}
				}
				return s.logo.Layout(gtx)
			}), gap(9),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return s.label(gtx, "BSS Visuals", 19, font.Bold, black.text)
			}),
		)
	})
}

func (s *shell) headerDivider(gtx layout.Context) layout.Dimensions {
	size := image.Pt(1, gtx.Dp(30))
	paint.FillShape(gtx.Ops, black.border, clip.Rect{Max: size}.Op())
	return layout.Dimensions{Size: size}
}

func (s *shell) navItem(gtx layout.Context, index int) layout.Dimensions {
	tab := &s.tabs[index]
	fg, bg := black.text, black.chrome
	if tab.click.Hovered() || tab.click.Pressed() {
		bg = black.hover
	}
	if index == s.selected {
		fg, bg = black.onAccent, black.accent
	}
	return tab.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			fillRounded(gtx, gtx.Constraints.Min, 7, bg)
			if gtx.Focused(&tab.click) {
				focusOutline(gtx, gtx.Constraints.Min, 7, fg)
			}
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: navPaddingY, Bottom: navPaddingY, Left: 11, Right: 11}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return fixedIcon(gtx, tab.icon, navIconSize, fg)
					}), gap(6),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.label(gtx, tab.name, navTextSize, s.navWeight, fg)
					}),
				)
			})
		})
	})
}

func (s *shell) profile(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			px := gtx.Dp(30)
			gtx.Constraints = layout.Exact(image.Pt(px, px))
			fillRounded(gtx, gtx.Constraints.Min, 15, black.raised)
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return fixedIcon(gtx, s.avatar, 19, black.muted)
			})
		}), gap(7),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.label(gtx, "Offline", 12, font.Medium, black.muted)
		}),
	)
}

func (s *shell) windowButton(gtx layout.Context, click *widget.Clickable, icon *widget.Icon, name string) layout.Dimensions {
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.LabelOp(name).Add(gtx.Ops)
		gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(34), gtx.Dp(34)))
		if click.Hovered() || click.Pressed() {
			fillRounded(gtx, gtx.Constraints.Min, 6, black.hover)
		}
		if gtx.Focused(click) {
			focusOutline(gtx, gtx.Constraints.Min, 6, black.muted)
		}
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fixedIcon(gtx, icon, 16, black.text)
		})
	})
}
