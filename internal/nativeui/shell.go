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
	"gioui.org/op"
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
	hover tween
}

type shell struct {
	theme                      *material.Theme
	logo                       widget.Image
	tabs                       []tab
	selected                   int
	minimize                   widget.Clickable
	close                      widget.Clickable
	overviewUI                 overviewState
	watermarkUI                watermarkEditor
	buffUI                     buffPanelEditor
	hudUI                      hudEditor
	miscUI                     generalEditor
	sections                   [5][]sectionLink
	sectionSelection           [5]int
	sectionSidebarPixels       int
	sectionIndicator           [5]tween
	avatar                     *widget.Icon
	minus                      *widget.Icon
	cross                      *widget.Icon
	arrow                      *widget.Icon
	scroll                     layout.List
	navWeight                  font.Weight
	motion                     motionChoice
	indicatorX, indicatorWidth tween
	previous                   int
	previousSection            int
	previousOffset             int
	pageFade                   tween
	pageChanged                bool
	startOpening               bool
	opening                    tween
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
		scroll:      layout.List{Axis: layout.Vertical},
		motion:      defaultMotionChoice(),
		overviewUI:  newOverviewState(),
		watermarkUI: newWatermarkEditor(),
		hudUI:       newHUDEditor(),
		miscUI:      newGeneralEditor(),
		sections:    newSections(),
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
	s.selectSection(index, s.sectionSelection[index])
}

func (s *shell) update(gtx layout.Context) system.Action {
	s.watermarkUI.pollImageImport()
	for i := range s.tabs {
		if s.tabs[i].click.Clicked(gtx) {
			s.selectTab(i)
		}
	}
	s.updateOverview(gtx)
	s.updateSections(gtx)
	if s.selected == 1 && s.sections[1][s.sectionSelection[1]].id == "visuals/watermark" {
		s.updateWatermark(gtx)
	} else {
		s.watermarkUI.finishDrag(gtx, false)
		s.watermarkUI.picker = false
		s.watermarkUI.saveText()
		s.watermarkUI.active = false
	}
	if s.selected == 1 && s.sections[1][s.sectionSelection[1]].id == "visuals/buffs" {
		s.updateBuffPanel(gtx)
	}
	if s.selected == 1 && s.sections[1][s.sectionSelection[1]].id == "visuals/hud" {
		s.updateHUDEditor(gtx)
	} else {
		s.finishHUDEditor(gtx)
	}
	if s.selected == 1 && s.sections[1][s.sectionSelection[1]].id == "visuals/general" {
		s.updateMiscPage(gtx)
	}
	if s.minimize.Clicked(gtx) {
		return system.ActionMinimize
	}
	if s.close.Clicked(gtx) {
		s.watermarkUI.saveText()
		return system.ActionClose
	}
	return 0
}

func (s *shell) layout(gtx layout.Context) layout.Dimensions {
	paint.Fill(gtx.Ops, black.background)
	if s.startOpening {
		s.startOpening = false
		s.opening.set(gtx, 0, 0, s.motion.easing)
	}
	progress := s.opening.set(gtx, 1, s.motion.duration(s.motion.page), s.motion.easing)
	if progress < 1 {
		viewport := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
		defer viewport.Pop()
		opacity := paint.PushOpacity(gtx.Ops, progress)
		defer opacity.Pop()
		offset := op.Offset(image.Pt(0, int(float32(gtx.Dp(8))*(1-progress)))).Push(gtx.Ops)
		defer offset.Pop()
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(s.header),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return s.animatedPage(gtx)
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
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			dims := s.brand(gtx)
			// Правая граница бокового меню совпадает с разделителем после логотипа.
			s.sectionSidebarPixels = gtx.Dp(16) + dims.Size.X + gtx.Dp(14) + 1
			return dims
		}), gap(14), layout.Rigid(s.headerDivider), gap(10)}
		children = append(children, layout.Rigid(s.navigation), gap(3))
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

func (s *shell) navContent(gtx layout.Context, index int, fg color.NRGBA) layout.Dimensions {
	tab := &s.tabs[index]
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
}

// Плашка рисуется между фоном наведения и текстом навигации.
// Тёмный текст ограничен её текущими границами во время движения.
func (s *shell) navigation(gtx layout.Context) layout.Dimensions {
	type item struct {
		rect   image.Rectangle
		normal op.CallOp
	}
	items := make([]item, len(s.tabs))
	var size image.Point
	for i := range s.tabs {
		record := op.Record(gtx.Ops)
		dims := s.navContent(gtx, i, black.text)
		call := record.Stop()
		if i > 0 {
			size.X += gtx.Dp(3)
		}
		items[i] = item{rect: image.Rectangle{Min: image.Pt(size.X, 0), Max: image.Pt(size.X+dims.Size.X, dims.Size.Y)}, normal: call}
		size.X += dims.Size.X
		size.Y = max(size.Y, dims.Size.Y)
	}
	for i, item := range items {
		tab := &s.tabs[i]
		target := float32(0)
		if tab.click.Hovered() || tab.click.Pressed() {
			target = 1
		}
		progress := tab.hover.set(gtx, target, s.motion.duration(s.motion.hover), s.motion.easing)
		if progress > 0 {
			paint.FillShape(gtx.Ops, blendColor(black.chrome, black.hover, progress), clip.UniformRRect(item.rect, gtx.Dp(7)).Op(gtx.Ops))
		}
	}
	target := items[s.selected].rect
	x := s.indicatorX.set(gtx, float32(target.Min.X), s.motion.duration(s.motion.indicator), s.motion.easing)
	width := s.indicatorWidth.set(gtx, float32(target.Dx()), s.motion.duration(s.motion.indicator), s.motion.easing)
	pill := image.Rect(int(x+0.5), 0, int(x+width+0.5), target.Dy())
	paint.FillShape(gtx.Ops, black.accent, clip.UniformRRect(pill, gtx.Dp(7)).Op(gtx.Ops))
	for i, item := range items {
		tab := &s.tabs[i]
		offset := op.Offset(item.rect.Min).Push(gtx.Ops)
		tab.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			item.normal.Add(gtx.Ops)
			if gtx.Focused(&tab.click) {
				focusOutline(gtx, item.rect.Size(), 7, black.muted)
			}
			return layout.Dimensions{Size: item.rect.Size()}
		})
		offset.Pop()
	}
	pillClip := clip.UniformRRect(pill, gtx.Dp(7)).Push(gtx.Ops)
	for i, item := range items {
		if item.rect.Overlaps(pill) {
			offset := op.Offset(item.rect.Min).Push(gtx.Ops)
			s.navContent(gtx, i, black.onAccent)
			offset.Pop()
		}
	}
	pillClip.Pop()
	return layout.Dimensions{Size: size}
}

func (s *shell) animatedPage(gtx layout.Context) layout.Dimensions {
	if s.pageChanged {
		s.pageFade = tween{initialized: true}
		s.pageChanged = false
	}
	progress := s.pageFade.set(gtx, 1, s.motion.duration(s.motion.page), s.motion.easing)
	viewport := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
	defer viewport.Pop()
	if progress < 1 && s.previous == s.selected && len(s.sections[s.selected]) > 0 {
		return s.workspaceLayout(gtx, s.selected, s.sectionSelection[s.selected], true, func(gtx layout.Context) layout.Dimensions {
			s.workspaceContent(gtx.Disabled(), s.previous, s.previousSection, false, s.previousOffset)
			layer := paint.PushOpacity(gtx.Ops, progress)
			defer layer.Pop()
			paint.FillShape(gtx.Ops, black.background, clip.Rect{Max: gtx.Constraints.Max}.Op())
			return s.workspaceContent(gtx, s.selected, s.sectionSelection[s.selected], true, 0)
		})
	}
	if progress < 1 {
		old := gtx.Disabled()
		s.workspace(old, s.previous, s.previousSection, false, s.previousOffset)
		layer := paint.PushOpacity(gtx.Ops, progress)
		defer layer.Pop()
		paint.FillShape(gtx.Ops, black.background, clip.Rect{Max: gtx.Constraints.Max}.Op())
	}
	return s.workspace(gtx, s.selected, s.sectionSelection[s.selected], true, 0)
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
