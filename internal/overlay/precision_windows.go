//go:build windows

package overlay

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"bssvisuals/internal/appearance"
	"bssvisuals/internal/inventoryscan"
	"bssvisuals/internal/roblox"
	"bssvisuals/internal/winapi"
)

//go:embed precision_icon.png
var precisionIcon []byte

//go:embed red_boost_icon.png
var redBoostIcon []byte

//go:embed focus_icon.png
var focusIcon []byte

//go:embed stinger_icon.png
var stingerIcon []byte

//go:embed bear_black_icon.png
var bearBlackIcon []byte

//go:embed bear_brown_icon.png
var bearBrownIcon []byte

//go:embed bear_panda_icon.png
var bearPandaIcon []byte

//go:embed bear_polar_icon.png
var bearPolarIcon []byte

//go:embed bear_mother_icon.png
var bearMotherIcon []byte

//go:embed bear_science_icon.png
var bearScienceIcon []byte

const stingerIndex = 3

var buffAssets = [...][]byte{redBoostIcon, focusIcon, precisionIcon, stingerIcon, bearBlackIcon, bearBrownIcon, bearPandaIcon, bearPolarIcon, bearMotherIcon, bearScienceIcon}
var buffNames = [...]string{"Red Boost", "Focus", "Precision", "Stinger", "Black Bear", "Brown Bear", "Panda Bear", "Polar Bear", "Mother Bear", "Science Bear"}
var buffDurations = [...]int{redBoostDuration, focusDuration, 60, stingerDuration, bearMorphDuration, bearMorphDuration, bearMorphDuration, bearMorphDuration, bearMorphDuration, bearMorphDuration}

func BuffIcons() []string {
	icons := make([]string, len(buffAssets))
	for i, asset := range buffAssets {
		icons[i] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(asset)
	}
	return icons
}

// RunPrecision показывает таймер на отдельном прозрачном слое.
func RunPrecision(target uintptr, settings func() appearance.Watermark, stop <-chan struct{}, publish func([]appearance.BuffRow) bool) {
	if publish != nil {
		defer publish(nil)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !ensureClass() {
		return
	}

	screen, _, _ := winapi.GetDC.Call(0)
	if screen == 0 {
		return
	}
	defer winapi.ReleaseDC.Call(0, screen)

	const boxW, boxH = appearance.BuffPanelWidth, appearance.BuffRowHeight
	var icons [maxBuffRows]image.Image
	for i, asset := range buffAssets {
		icon, err := png.Decode(bytes.NewReader(asset))
		if err != nil {
			return
		}
		icons[i] = icon
	}
	var mask, maskBMP, maskOld, layer, layerBMP, layerOld, font, oldFont uintptr
	var maskBits, layerBits unsafe.Pointer
	var renderScale int
	var scaledIcons [maxBuffRows]image.Image
	releasePanel := func() {
		if font != 0 {
			winapi.SelectObject.Call(mask, oldFont)
			winapi.DeleteObject.Call(font)
			font = 0
		}
		releaseSurface(mask, maskBMP, maskOld)
		releaseSurface(layer, layerBMP, layerOld)
		maskBMP, layerBMP = 0, 0
	}
	defer releasePanel()
	face, _ := syscall.UTF16PtrFromString("Segoe UI")

	class, _ := syscall.UTF16PtrFromString(className)
	title, _ := syscall.UTF16PtrFromString("BSS Visuals Precision")
	instance, _, _ := winapi.GetModuleHandleW.Call(0)
	window, _, _ := winapi.CreateWindowExW.Call(
		winapi.WS_EX_LAYERED|winapi.WS_EX_TRANSPARENT|winapi.WS_EX_TOPMOST|winapi.WS_EX_TOOLWINDOW|winapi.WS_EX_NOACTIVATE,
		uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), winapi.WS_POPUP,
		0, 0, uintptr(scaledBuffSize(boxW, 100)), uintptr(scaledBuffSize(boxH, 100)), 0, 0, instance, 0,
	)
	if window == 0 {
		return
	}
	defer winapi.DestroyWindow.Call(window)

	var capture, captureBMP, captureOld uintptr
	var captureBits unsafe.Pointer
	var captureW, captureH int32
	defer func() { releaseSurface(capture, captureBMP, captureOld) }()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	var lastStyle bool
	var lastAccent uint32
	var lastScale, lastOpacity int
	var lastRows [maxBuffRows]bool
	var lastTimers, lastStacks [maxBuffRows]int
	var boostSamples [maxBuffRows]boostSample
	var shown bool
	var lastPosition winapi.POINT
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		pump()
		state := settings()
		panel := state.BuffPanel
		selected := selectedBuffRows(panel)
		var readings [maxBuffRows]buffReading
		var stacks [maxBuffRows]int
		if !panel.Enabled || selected == ([maxBuffRows]bool{}) {
			if publish != nil {
				publish(nil)
			}
			boostSamples = [maxBuffRows]boostSample{}
			if shown {
				winapi.ShowWindow.Call(window, winapi.SW_HIDE)
				shown = false
			}
			continue
		}
		rect, ok := roblox.ClientRect(target)
		fg, _, _ := winapi.GetForegroundWindow.Call()
		root, _, _ := winapi.GetAncestor.Call(fg, winapi.GA_ROOT)
		inGame := ok && rect.W > 0 && rect.H > 0 && alive(target) && (fg == target || root == target)
		if inGame {
			stripHeight := min(rect.H, max(150, rect.H/7))
			if captureW != rect.W || captureH != stripHeight {
				releaseSurface(capture, captureBMP, captureOld)
				capture, captureBMP, captureOld, captureBits = newSurface(screen, rect.W, stripHeight)
				captureW, captureH = rect.W, stripHeight
			}
			if captureBMP != 0 {
				copied, _, _ := winapi.BitBlt.Call(capture, 0, 0, uintptr(captureW), uintptr(captureH),
					screen, uintptr(rect.X), uintptr(rect.Y), winapi.SRCCOPY)
				if copied != 0 {
					winapi.GdiFlush.Call()
					pixels := unsafe.Slice((*uint32)(captureBits), int(captureW*captureH))
					if panel.Precision {
						readings[2] = detectPrecision(pixels, int(captureW), int(captureH))
					}
					if panel.RedBoost {
						readings[0] = detectBoost(pixels, int(captureW), int(captureH), redBoost)
					}
					if panel.Focus {
						readings[1] = detectBoost(pixels, int(captureW), int(captureH), focusBoost)
					}
					if panel.Stinger {
						readings[stingerIndex] = detectStinger(pixels, int(captureW), int(captureH))
					}
					if panel.BearMorph {
						morphs := detectBearMorphs(pixels, int(captureW), int(captureH))
						copy(readings[firstMorphIndex:], morphs[:])
					}
					if panel.ShowStacks {
						for i, reading := range readings {
							if i < stingerIndex && reading.seconds > 0 {
								stacks[i] = inventoryscan.ReadBuffStack(pixels, int(captureW), reading.tile)
							}
						}
					}
				}
			}
		}

		now := time.Now()
		var timers [maxBuffRows]int
		for i := range timers {
			if inGame && selected[i] {
				if i >= firstMorphIndex {
					timers[i] = boostSamples[i].updateMorph(readings[i].seconds, now)
				} else {
					timers[i] = boostSamples[i].update(readings[i].seconds, now)
				}
				stacks[i] = panel.DisplayStack(boostSamples[i].updateStack(stacks[i], i < stingerIndex && panel.ShowStacks && timers[i] > 0, now))
			} else {
				boostSamples[i] = boostSample{}
			}
		}
		included := visibleBuffRows(panel, timers)
		rows := 0
		for _, visible := range included {
			if visible {
				rows++
			}
		}
		if !inGame || rows == 0 {
			if publish != nil {
				publish(nil)
			}
			if shown {
				winapi.ShowWindow.Call(window, winapi.SW_HIDE)
				shown = false
			}
			continue
		}

		if publish != nil {
			active := make([]appearance.BuffRow, 0, rows)
			for i, visible := range included {
				if visible {
					active = append(active, appearance.BuffRow{Icon: i, Name: buffNames[i], Seconds: timers[i], Duration: buffDurations[i], Stack: stacks[i]})
				}
			}
			if publish(active) {
				if shown {
					winapi.ShowWindow.Call(window, winapi.SW_HIDE)
					shown = false
				}
				continue
			}
		}

		style := state.BSSStyle
		accent := appearance.AccentRGB(state.Accent)
		scale := state.BuffScale
		if !appearance.ValidWatermarkScale(scale) {
			scale = 100
		}
		opacity := state.BuffOpacity
		drawW, rowH := scaledBuffSize(boxW, scale), scaledBuffSize(boxH, scale)
		drawH := rowH * int32(rows)
		changed := timers != lastTimers || stacks != lastStacks || style != lastStyle || included != lastRows || accent != lastAccent || scale != lastScale || opacity != lastOpacity
		x, y, fits := appearance.HUDPlacement(state.BuffPosition, rect.W, rect.H, drawW, drawH, rect.W/2, rect.H/2)
		if !fits {
			if shown {
				winapi.ShowWindow.Call(window, winapi.SW_HIDE)
				shown = false
			}
			continue
		}
		if scale != renderScale {
			releasePanel()
			mask, maskBMP, maskOld, maskBits = newSurface(screen, drawW, rowH*maxBuffRows)
			layer, layerBMP, layerOld, layerBits = newSurface(screen, drawW, rowH*maxBuffRows)
			if maskBMP == 0 || layerBMP == 0 {
				fmt.Println("  [overlay] buff panel surface unavailable")
				return
			}
			font, _, _ = winapi.CreateFontW.Call(
				^uintptr(scaledBuffSize(12, scale)), 0, 0, 0, winapi.FW_SEMIBOLD, 0, 0, 0,
				winapi.DEFAULT_CHARSET, winapi.OUT_DEFAULT_PRECIS, winapi.CLIP_DEFAULT_PRECIS,
				winapi.ANTIALIASED_QUALITY, 0, uintptr(unsafe.Pointer(face)),
			)
			if font == 0 {
				fmt.Println("  [overlay] buff panel font unavailable")
				return
			}
			oldFont, _, _ = winapi.SelectObject.Call(mask, font)
			winapi.SetBkMode.Call(mask, winapi.TRANSPARENT)
			winapi.SetTextColor.Call(mask, 0xffffff)
			for i, icon := range icons {
				scaledIcons[i] = resizeBuffIcon(icon, int(scaledBuffSize(14, scale)))
			}
			renderScale = scale
			changed = true
		}
		position := winapi.POINT{X: rect.X + x, Y: rect.Y + y}
		if changed || !shown {
			clear(unsafe.Slice((*uint32)(maskBits), int(drawW*drawH)))
			var rowIcons [maxBuffRows]image.Image
			var rowTimers, rowDurations [maxBuffRows]int
			var rowStackBounds [maxBuffRows]image.Rectangle
			row := 0
			for i, visible := range included {
				if !visible {
					continue
				}
				y := int32(row)*rowH + scaledBuffSize(5, scale)
				value := fmt.Sprintf("%ds", timers[i])
				name := buffNames[i]
				valueX := drawW - scaledBuffSize(10, scale)
				if stacks[i] > 0 {
					labelX := scaledBuffSize(26, scale)
					prefix := name + " | "
					stackX := labelX + drawPrecisionText(mask, prefix, labelX, y, false)
					stackWidth := drawPrecisionText(mask, fmt.Sprintf("x%d", stacks[i]), stackX, y, false)
					rowStackBounds[row] = image.Rect(int(stackX), int(scaledBuffSize(4, scale)), int(stackX+stackWidth), int(scaledBuffSize(22, scale)))
					valueX = drawW - scaledBuffSize(8, scale)
				} else {
					drawPrecisionText(mask, name, scaledBuffSize(26, scale), y, false)
				}
				drawPrecisionText(mask, value, valueX, y, true)
				rowIcons[row], rowTimers[row], rowDurations[row] = scaledIcons[i], timers[i], buffDurations[i]
				row++
			}
			winapi.GdiFlush.Call()
			drawBoostPanel(maskBits, layerBits, drawW, rowH, rowIcons[:rows], rowTimers[:rows], rowDurations[:rows], rowStackBounds[:rows], style, accent, scale)
		}
		if !shown || changed || position != lastPosition {
			size := winapi.SIZE{CX: drawW, CY: drawH}
			source := winapi.POINT{}
			blend := winapi.BLENDFUNCTION{BlendOp: winapi.AC_SRC_OVER, SourceConstantAlpha: appearance.OpacityAlpha(opacity), AlphaFormat: winapi.AC_SRC_ALPHA}
			winapi.UpdateLayeredWindow.Call(window, screen, uintptr(unsafe.Pointer(&position)),
				uintptr(unsafe.Pointer(&size)), layer, uintptr(unsafe.Pointer(&source)), 0,
				uintptr(unsafe.Pointer(&blend)), winapi.ULW_ALPHA)
			lastStyle, lastPosition = style, position
			lastAccent, lastScale, lastOpacity = accent, scale, opacity
			lastRows, lastTimers, lastStacks = included, timers, stacks
		}
		if !shown {
			winapi.ShowWindow.Call(window, winapi.SW_SHOWNOACTIVATE)
			shown = true
		}
	}
}

func releaseSurface(dc, bitmap, previous uintptr) {
	if bitmap != 0 {
		winapi.SelectObject.Call(dc, previous)
		winapi.DeleteObject.Call(bitmap)
		winapi.DeleteDC.Call(dc)
	}
}

func drawPrecisionText(dc uintptr, text string, x, y int32, alignRight bool) int32 {
	label := syscall.StringToUTF16(text)
	length := uintptr(len(label) - 1)
	var size winapi.SIZE
	winapi.GetTextExtentPoint32W.Call(dc, uintptr(unsafe.Pointer(&label[0])), length, uintptr(unsafe.Pointer(&size)))
	if alignRight {
		x -= size.CX
	}
	winapi.TextOutW.Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&label[0])), length)
	return size.CX
}

func drawBoostPanel(maskBits, layerBits unsafe.Pointer, w, rowH int32, icons []image.Image, timers, durations []int, stackBounds []image.Rectangle, bssStyle bool, accent uint32, scale int) {
	h := rowH * int32(len(timers))
	mask := unsafe.Slice((*uint32)(maskBits), int(w*h))
	layer := unsafe.Slice((*uint32)(layerBits), int(w*h))
	panel, divider, track := uint32(0x171820), uint32(0x31333d), uint32(0x333541)
	name := uint32(0xf5f2fa)
	s := func(n int32) int32 { return scaledBuffSize(n, scale) }
	radius, margin, iconX, iconY := s(7), s(10), s(8), s(5)
	if bssStyle {
		panel, divider, track = 0xe9f3f5, 0xc3d4d7, 0xb9cbd0
		name = 0x233440
	}
	for row, seconds := range timers {
		progressColor := uint32(0xe4caff)
		switch durations[row] {
		case redBoostDuration:
			progressColor = 0xff8e85
			if bssStyle {
				progressColor = 0xaf4b44
			}
		case focusDuration:
			progressColor = 0x9fe5a9
			if bssStyle {
				progressColor = 0x4c805a
			}
		case stingerDuration:
			progressColor = 0xff8e85
			if bssStyle {
				progressColor = 0xaf4b44
			}
		default:
			if bssStyle {
				progressColor = 0x8065a9
			}
		}
		fillWidth := int32(seconds) * (w - 2*margin) / int32(durations[row])
		icon := icons[row]
		bounds := icon.Bounds()
		timerLeft := w - s(66)
		if !stackBounds[row].Empty() {
			timerLeft = w - s(38)
		}
		for y := int32(0); y < rowH; y++ {
			py := int32(row)*rowH + y
			for x := int32(0); x < w; x++ {
				i := py*w + x
				shapeCoverage := roundedPanelCoverage(x, py, w, h, radius)
				if shapeCoverage == 0 {
					layer[i] = 0
					continue
				}
				background, color := panel, name
				switch {
				case row > 0 && y < s(1) && x >= iconX && x < w-iconX:
					background = divider
				case y >= rowH-s(6) && y < rowH-s(4) && x >= margin && x < w-margin:
					background = track
					if x-margin < fillWidth {
						background = progressColor
					}
				case (x >= timerLeft && x < w-s(6) && y >= s(4) && y < s(22)) || image.Pt(int(x), int(y)).In(stackBounds[row]):
					color = accent
					if bssStyle {
						background = 0x526266
					}
				}
				coverage := mask[i] & 255
				if ix, iy := int(x-iconX), int(y-iconY); ix >= 0 && iy >= 0 && ix < bounds.Dx() && iy < bounds.Dy() {
					r, g, b, a := icon.At(bounds.Min.X+ix, bounds.Min.Y+iy).RGBA()
					if a > 0 {
						coverage = a >> 8
						color = (r*255/a)<<16 | (g*255/a)<<8 | b*255/a
					}
				}
				bgAlpha := 240 * (255 - coverage) / 255
				blend := func(shift uint) uint32 {
					return ((color>>shift&255)*coverage + (background>>shift&255)*bgAlpha) * shapeCoverage / (255 * 255)
				}
				layer[i] = ((coverage+bgAlpha)*shapeCoverage/255)<<24 | blend(16)<<16 | blend(8)<<8 | blend(0)
			}
		}
	}
}
