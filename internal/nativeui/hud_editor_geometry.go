package nativeui

import (
	"math"

	"bssvisuals/internal/appearance"
	"gioui.org/widget"
)

const (
	hudOverlayWatermark = "watermarkPosition"
	hudOverlayBuff      = "buffPosition"

	hudCenterSnap              = 14
	hudDefaultWatermarkWidth   = 172
	hudDefaultWatermarkHeight  = 38
	hudScaleMin                = 75
	hudScaleMax                = 150
	hudOpacityMin              = 0
	hudOpacityMax              = 100
	hudBuffPreviewRowCount     = 5
	hudBuffPreviewPrecisionRow = 2
)

type hudPoint struct {
	X, Y int32
}

type hudOverlaySize struct {
	W, H int32
}

type hudBuffRow struct {
	label  string
	stacks int
	icon   int
}

var hudBuffRows = [hudBuffPreviewRowCount]hudBuffRow{
	{label: "Red Boost", stacks: 5, icon: 0},
	{label: "Focus", stacks: 10, icon: 1},
	{label: "Precision", stacks: 7, icon: 2},
	{label: "Stinger", icon: 3},
	{label: "Bear Morph", icon: 5},
}

func hudVisibleBuffRows(selection [appearance.BuffCount]bool) []hudBuffRow {
	configured := false
	for _, enabled := range selection {
		if enabled {
			configured = true
			break
		}
	}
	rows := make([]hudBuffRow, 0, len(hudBuffRows))
	for i, row := range hudBuffRows {
		if configured {
			if selection[i] {
				rows = append(rows, row)
			}
			continue
		}
		// Без выбранных баффов WebUI показывает одну строку Precision как пример.
		if i == hudBuffPreviewPrecisionRow {
			rows = append(rows, row)
		}
	}
	return rows
}

func hudBuffScaleFactor(scale int) float64 {
	return float64(scale) * float64(appearance.BuffPanelBaseScale) / 10000
}

func hudBuffOverlaySize(selection [appearance.BuffCount]bool, scale int) hudOverlaySize {
	factor := hudBuffScaleFactor(scale)
	rows := max(1, len(hudVisibleBuffRows(selection)))
	return hudOverlaySize{
		W: int32(math.Round(float64(appearance.BuffPanelWidth) * factor)),
		H: int32(math.Round(float64(appearance.BuffRowHeight)*factor)) * int32(rows),
	}
}

func hudAllowedPosition(x, y int32, size hudOverlaySize) bool {
	if size.W <= 0 || size.H <= 0 {
		return false
	}
	if x < 0 || y < 0 || x+size.W > appearance.HUDWidth || y+size.H > appearance.HUDHeight {
		return false
	}
	for _, z := range appearance.HUDZones {
		if x < z.Right && x+size.W > z.Left && y < z.Bottom && y+size.H > z.Top {
			return false
		}
	}
	return true
}

func hudClampPosition(value, limit int32) int32 {
	if limit < 0 {
		limit = 0
	}
	return max(0, min(limit, value))
}

// resolvedHUDPosition повторяет выбор позиции редактора WebUI: позиция из
// профиля или стандартная, затем ближайшая свободная точка вне красных зон.
func resolvedHUDPosition(key string, state appearance.Watermark, size hudOverlaySize) hudPoint {
	width, height := int32(appearance.HUDWidth), int32(appearance.HUDHeight)
	var proposal appearance.HUDPosition
	if key == hudOverlayBuff {
		if state.BuffPosition.Custom {
			proposal = state.BuffPosition
		} else {
			proposal = appearance.HUDPosition{X: width / 2, Y: height / 2}
		}
	} else if state.WatermarkPosition.Custom {
		proposal = state.WatermarkPosition
	} else {
		proposal = appearance.HUDPosition{
			X:       (width - size.W) / 2,
			Y:       state.Top,
			CenterX: true,
		}
		if state.Bottom {
			proposal.Y = height - 150 - size.H
		}
	}
	if proposal.CenterX {
		proposal.X = (width - size.W) / 2
	}
	x := hudClampPosition(proposal.X, width-size.W)
	y := hudClampPosition(proposal.Y, height-size.H)
	xs := []int32{x}
	ys := []int32{y}
	for _, z := range appearance.HUDZones {
		xs = append(xs, z.Left-size.W, z.Right)
		ys = append(ys, z.Top-size.H, z.Bottom)
	}
	best := hudPoint{X: x, Y: y}
	bestDistance := int64(-1)
	bestCentered := false
	for _, py := range ys {
		for _, px := range xs {
			if !hudAllowedPosition(px, py, size) {
				continue
			}
			dx, dy := int64(px-x), int64(py-y)
			distance := dx*dx + dy*dy
			centered := proposal.CenterX && px == x
			if bestDistance < 0 || centered && !bestCentered ||
				centered == bestCentered && distance < bestDistance {
				best = hudPoint{X: px, Y: py}
				bestDistance = distance
				bestCentered = centered
			}
		}
	}
	return best
}

func hudDraggedPoint(origin hudPoint, deltaX, deltaY, sceneWidth, sceneHeight float32, size hudOverlaySize) hudPoint {
	x := int32(math.Floor(float64(origin.X) + float64(deltaX)*float64(appearance.HUDWidth)/float64(sceneWidth) + 0.5))
	y := int32(math.Floor(float64(origin.Y) + float64(deltaY)*float64(appearance.HUDHeight)/float64(sceneHeight) + 0.5))
	centerX := (int32(appearance.HUDWidth) - size.W) / 2
	centerY := (int32(appearance.HUDHeight) - size.H) / 2
	if absInt32(x-centerX) <= hudCenterSnap {
		x = centerX
	}
	if absInt32(y-centerY) <= hudCenterSnap {
		y = centerY
	}
	return hudPoint{X: x, Y: y}
}

func hudSliderValue(value float32, lo, hi int) int {
	if hi <= lo {
		return lo
	}
	if value < 0 {
		value = 0
	} else if value > 1 {
		value = 1
	}
	return lo + int(math.Round(float64(value)*float64(hi-lo)))
}

func hudSliderSet(value *widget.Float, target, lo, hi int) {
	if hi <= lo {
		value.Value = 0
		return
	}
	target = max(lo, min(hi, target))
	value.Value = float32(target-lo) / float32(hi-lo)
}
