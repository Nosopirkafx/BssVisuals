package nativeui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

func (s *shell) page(gtx layout.Context) layout.Dimensions {
	return s.pageFor(gtx, s.selected, s.sectionSelection[s.selected], true)
}

func (s *shell) pageFor(gtx layout.Context, index, section int, interactive bool) layout.Dimensions {
	if len(s.sections[index]) > 0 {
		if s.sections[index][section].id == "visuals/watermark" {
			return s.watermarkPage(gtx, interactive)
		}
		if s.sections[index][section].id == "visuals/buffs" {
			return s.buffPanelPage(gtx, interactive)
		}
		if s.sections[index][section].id == "visuals/hud" {
			return s.hudEditorPage(gtx, interactive)
		}
		if s.sections[index][section].id == "visuals/general" {
			return s.miscPage(gtx, interactive)
		}
		return s.sectionPreview(gtx, &s.sections[index][section])
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.label(gtx, s.tabs[index].name, 24, font.Bold, black.text)
		}), gap(16),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			switch index {
			case 0:
				return s.overview(gtx, interactive)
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

func (s *shell) rule(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, 1)
	paint.FillShape(gtx.Ops, black.divider, clip.Rect{Max: size}.Op())
	return layout.Dimensions{Size: size}
}
