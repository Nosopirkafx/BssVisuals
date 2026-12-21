//go:build windows

package overlay

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/png"
	"math/rand/v2"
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

// RunPrecision показывает таймер на отдельном прозрачном слое.
func RunPrecision(target uintptr, settings func() appearance.Watermark, warn func(), stop <-chan struct{}) {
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
	assets := [...][]byte{redBoostIcon, focusIcon, precisionIcon, stingerIcon, bearBlackIcon, bearBrownIcon, bearPandaIcon, bearPolarIcon, bearMotherIcon, bearScienceIcon}
	var icons [maxBuffRows]image.Image
	for i, asset := range assets {
		icon, err := png.Decode(bytes.NewReader(asset))
		if err != nil {
			return
		}
		icons[i] = icon
	}
	mask, maskBMP, maskOld, maskBits := newSurface(screen, boxW, boxH*maxBuffRows)
	if maskBMP == 0 {
		return
	}
	defer releaseSurface(mask, maskBMP, maskOld)
	layer, layerBMP, layerOld, layerBits := newSurface(screen, boxW, boxH*maxBuffRows)
	if layerBMP == 0 {
		return
	}
	defer releaseSurface(layer, layerBMP, layerOld)
	var scaled, scaledBMP, scaledOld uintptr
	var scaledBits unsafe.Pointer
	var scaledW, scaledH int32
	defer func() { releaseSurface(scaled, scaledBMP, scaledOld) }()

	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	font, _, _ := winapi.CreateFontW.Call(
		^uintptr(12), 0, 0, 0, winapi.FW_SEMIBOLD, 0, 0, 0,
		winapi.DEFAULT_CHARSET, winapi.OUT_DEFAULT_PRECIS, winapi.CLIP_DEFAULT_PRECIS,
		winapi.ANTIALIASED_QUALITY, 0, uintptr(unsafe.Pointer(face)),
	)
	if font == 0 {
		return
	}
	defer winapi.DeleteObject.Call(font)
	oldFont, _, _ := winapi.SelectObject.Call(mask, font)
	defer winapi.SelectObject.Call(mask, oldFont)
	winapi.SetBkMode.Call(mask, winapi.TRANSPARENT)
	winapi.SetTextColor.Call(mask, 0xffffff)

	class, _ := syscall.UTF16PtrFromString(className)
	title, _ := syscall.UTF16PtrFromString("BSS Visuals Precision")
	instance, _, _ := winapi.GetModuleHandleW.Call(0)
	window, _, _ := winapi.CreateWindowExW.Call(
		winapi.WS_EX_LAYERED|winapi.WS_EX_TRANSPARENT|winapi.WS_EX_TOPMOST|winapi.WS_EX_TOOLWINDOW|winapi.WS_EX_NOACTIVATE,
		uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), winapi.WS_POPUP,
		0, 0, boxW, boxH, 0, 0, instance, 0,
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
	var reminder precisionReminder
	var lastStyle bool
	var lastAccent uint32
	var lastScale, lastOpacity int
	var lastRows [maxBuffRows]bool
	var lastTimers, lastStacks [maxBuffRows]int
	var boostSamples [maxBuffRows]boostSample
	morphPlaceholder := rand.IntN(morphCount)
	var shown bool
	var lastPosition winapi.POINT
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		pump()
		observed := false
		state := settings()
		panel := state.EffectiveBuffPanel()
		selected := selectedBuffRows(panel)
		var readings [maxBuffRows]buffReading
		var stacks [maxBuffRows]int
		if !panel.Enabled || selected == ([maxBuffRows]bool{}) {
			reminder = precisionReminder{}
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
					observed = true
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
				timers[i] = boostSamples[i].update(readings[i].seconds, now)
				stacks[i] = panel.DisplayStack(boostSamples[i].updateStack(stacks[i], i < stingerIndex && panel.ShowStacks && timers[i] > 0, now))
			} else {
				boostSamples[i] = boostSample{}
			}
		}
		if !panel.Precision {
			reminder = precisionReminder{}
		} else if reminder.update(timers[2], observed, now) && warn != nil {
			warn()
		}
		included := visibleBuffRows(panel, timers, morphPlaceholder)
		rows := 0
		for _, visible := range included {
			if visible {
				rows++
			}
		}
		if !inGame || rows == 0 {
			if shown {
				winapi.ShowWindow.Call(window, winapi.SW_HIDE)
				shown = false
			}
			continue
		}

		style := state.BSSStyle
		accent := appearance.AccentRGB(state.Accent)
		scale := state.BuffScale
		if !appearance.ValidWatermarkScale(scale) {
			scale = 100
		}
		opacity := state.BuffOpacity
		drawW, drawH := scaledBuffSize(boxW, scale), scaledBuffSize(int32(boxH*rows), scale)
		changed := timers != lastTimers || stacks != lastStacks || style != lastStyle || included != lastRows || accent != lastAccent || scale != lastScale || opacity != lastOpacity
		x, y, fits := appearance.HUDPlacement(state.BuffPosition, rect.W, rect.H, drawW, drawH, rect.W/2, rect.H/2)
		if !fits {
			if shown {
				winapi.ShowWindow.Call(window, winapi.SW_HIDE)
				shown = false
			}
			continue
		}
		if scale != 100 && (scaledW != drawW || scaledH != scaledBuffSize(boxH*maxBuffRows, scale) || scaledBMP == 0) {
			releaseSurface(scaled, scaledBMP, scaledOld)
			scaledW, scaledH = drawW, scaledBuffSize(boxH*maxBuffRows, scale)
			scaled, scaledBMP, scaledOld, scaledBits = newSurface(screen, scaledW, scaledH)
			if scaledBMP == 0 {
				if shown {
					winapi.ShowWindow.Call(window, winapi.SW_HIDE)
					shown = false
				}
				continue
			}
		} else if scale == 100 && scaledBMP != 0 {
			releaseSurface(scaled, scaledBMP, scaledOld)
			scaledBMP = 0
		}
		position := winapi.POINT{X: rect.X + x, Y: rect.Y + y}
		if changed || !shown {
			clear(unsafe.Slice((*uint32)(maskBits), boxW*boxH*rows))
			names := [...]string{"Red Boost", "Focus", "Precision", "Stinger", "Black Bear", "Brown Bear", "Panda Bear", "Polar Bear", "Mother Bear", "Science Bear"}
			durations := [...]int{redBoostDuration, focusDuration, 60, stingerDuration, bearMorphDuration, bearMorphDuration, bearMorphDuration, bearMorphDuration, bearMorphDuration, bearMorphDuration}
			var rowIcons [maxBuffRows]image.Image
			var rowTimers, rowDurations [maxBuffRows]int
			var rowStackBounds [maxBuffRows]image.Rectangle
			row := 0
			for i, visible := range included {
				if !visible {
					continue
				}
				y := int32(row*boxH + 5)
				value := "Needed"
				name := names[i]
				if timers[i] > 0 {
					value = fmt.Sprintf("%ds", timers[i])
				} else if i >= firstMorphIndex {
					name = "Bear Morph"
				}
				valueX := int32(boxW - 10)
				if stacks[i] > 0 {
					const labelX = int32(26)
					prefix := name + " | "
					stackX := labelX + drawPrecisionText(mask, prefix, labelX, y, false)
					stackWidth := drawPrecisionText(mask, fmt.Sprintf("x%d", stacks[i]), stackX, y, false)
					rowStackBounds[row] = image.Rect(int(stackX), 4, int(stackX+stackWidth), 22)
					valueX = boxW - 8
				} else {
					drawPrecisionText(mask, name, 29, y, false)
				}
				drawPrecisionText(mask, value, valueX, y, true)
				rowIcons[row], rowTimers[row], rowDurations[row] = icons[i], timers[i], durations[i]
				row++
			}
			winapi.GdiFlush.Call()
			drawBoostPanel(maskBits, layerBits, boxW, boxH, rowIcons[:rows], rowTimers[:rows], rowDurations[:rows], rowStackBounds[:rows], style, accent)
			if scale != 100 {
				scalePanelPixels(unsafe.Slice((*uint32)(layerBits), boxW*boxH*rows), unsafe.Slice((*uint32)(scaledBits), int(drawW*drawH)), boxW, boxH*rows, int(drawW), int(drawH))
			}
		}
		if !shown || changed || position != lastPosition {
			size := winapi.SIZE{CX: drawW, CY: drawH}
			source := winapi.POINT{}
			blend := winapi.BLENDFUNCTION{BlendOp: winapi.AC_SRC_OVER, SourceConstantAlpha: appearance.OpacityAlpha(opacity), AlphaFormat: winapi.AC_SRC_ALPHA}
			surface := layer
			if scale != 100 {
				surface = scaled
			}
			winapi.UpdateLayeredWindow.Call(window, screen, uintptr(unsafe.Pointer(&position)),
				uintptr(unsafe.Pointer(&size)), surface, uintptr(unsafe.Pointer(&source)), 0,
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

func drawBoostPanel(maskBits, layerBits unsafe.Pointer, w, rowH int32, icons []image.Image, timers, durations []int, stackBounds []image.Rectangle, bssStyle bool, accent uint32) {
	h := rowH * int32(len(timers))
	mask := unsafe.Slice((*uint32)(maskBits), int(w*h))
	layer := unsafe.Slice((*uint32)(layerBits), int(w*h))
	panel, divider, track := uint32(0x171820), uint32(0x31333d), uint32(0x333541)
	name, inactive := uint32(0xf5f2fa), uint32(0xbab9c5)
	if bssStyle {
		panel, divider, track = 0xe9f3f5, 0xc3d4d7, 0xb9cbd0
		name, inactive = 0x233440, 0xe0e8e9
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
		fillWidth := int32(seconds) * (w - 20) / int32(durations[row])
		valueColor := accent
		if seconds == 0 {
			valueColor = inactive
		}
		icon := icons[row]
		bounds := icon.Bounds()
		timerLeft := w - 66
		if !stackBounds[row].Empty() {
			timerLeft = w - 38
		}
		for y := int32(0); y < rowH; y++ {
			py := int32(row)*rowH + y
			for x := int32(0); x < w; x++ {
				i := py*w + x
				dx, dy := max(0, 7-min(x, w-1-x)), max(0, 7-min(py, h-1-py))
				if dx*dx+dy*dy > 49 {
					layer[i] = 0
					continue
				}
				background, color := panel, name
				switch {
				case row > 0 && y == 0 && x >= 8 && x < w-8:
					background = divider
				case y >= rowH-6 && y < rowH-4 && x >= 10 && x < w-10:
					background = track
					if x-10 < fillWidth {
						background = progressColor
					}
				case (x >= timerLeft && x < w-6 && y >= 4 && y < 22) || image.Pt(int(x), int(y)).In(stackBounds[row]):
					color = valueColor
					if bssStyle {
						background = 0x526266
					}
				}
				coverage := mask[i] & 255
				if ix, iy := int(x)-8, int(y)-5; ix >= 0 && iy >= 0 && ix < bounds.Dx() && iy < bounds.Dy() {
					r, g, b, a := icon.At(bounds.Min.X+ix, bounds.Min.Y+iy).RGBA()
					if a > 0 {
						coverage = a >> 8
						color = (r*255/a)<<16 | (g*255/a)<<8 | b*255/a
					}
				}
				bgAlpha := 240 * (255 - coverage) / 255
				blend := func(shift uint) uint32 {
					return ((color>>shift&255)*coverage + (background>>shift&255)*bgAlpha) / 255
				}
				layer[i] = (coverage+bgAlpha)<<24 | blend(16)<<16 | blend(8)<<8 | blend(0)
			}
		}
	}
}
