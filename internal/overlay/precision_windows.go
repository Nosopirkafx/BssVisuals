//go:build windows

package overlay

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/png"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"bssvisuals/internal/roblox"
	"bssvisuals/internal/winapi"
)

//go:embed precision_icon.png
var precisionIcon []byte

//go:embed red_boost_icon.png
var redBoostIcon []byte

//go:embed focus_icon.png
var focusIcon []byte

// RunPrecision показывает таймер на отдельном прозрачном слое.
func RunPrecision(target uintptr, enabled func() bool, boostMode func() bool, bssStyle func() bool, warn func(), stop <-chan struct{}) {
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

	const boxW, boxH = 144, 32
	assets := [...][]byte{redBoostIcon, focusIcon, precisionIcon}
	var icons [3]image.Image
	for i, asset := range assets {
		icon, err := png.Decode(bytes.NewReader(asset))
		if err != nil {
			return
		}
		icons[i] = icon
	}
	mask, maskBMP, maskOld, maskBits := newSurface(screen, boxW, boxH*3)
	if maskBMP == 0 {
		return
	}
	defer releaseSurface(mask, maskBMP, maskOld)
	layer, layerBMP, layerOld, layerBits := newSurface(screen, boxW, boxH*3)
	if layerBMP == 0 {
		return
	}
	defer releaseSurface(layer, layerBMP, layerOld)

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
	var lastSeconds int
	var lastStyle, lastMode bool
	var lastActive [2]bool
	var shown bool
	var lastPosition winapi.POINT
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		pump()
		seconds, observed := 0, false
		mode := boostMode()
		var active [2]bool
		if !enabled() && !mode {
			reminder = precisionReminder{}
			if shown {
				winapi.ShowWindow.Call(window, winapi.SW_HIDE)
				shown = false
			}
			continue
		}
		rect, ok := roblox.ClientRect(target)
		fg, _, _ := winapi.GetForegroundWindow.Call()
		root, _, _ := winapi.GetAncestor.Call(fg, winapi.GA_ROOT)
		if ok && rect.W > 0 && rect.H > 0 && alive(target) && (fg == target || root == target) {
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
					seconds = precisionSeconds(pixels, int(captureW), int(captureH))
					if mode {
						for i := range active {
							active[i] = hasBoostIcon(pixels, int(captureW), int(captureH), icons[i])
						}
					}
				}
			}
		}

		if reminder.update(seconds, observed, time.Now()) && warn != nil {
			warn()
		}
		if !observed || (seconds == 0 && !mode) {
			if shown {
				winapi.ShowWindow.Call(window, winapi.SW_HIDE)
				shown = false
			}
			continue
		}
		position := winapi.POINT{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
		style := bssStyle()
		changed := seconds != lastSeconds || style != lastStyle || mode != lastMode || active != lastActive
		rows := 1
		first := 2
		if mode {
			rows, first = 3, 0
		}
		if changed || !shown {
			clear(unsafe.Slice((*uint32)(maskBits), boxW*boxH*rows))
			names := [...]string{"Red Boost", "Focus", "Precision"}
			for row := 0; row < rows; row++ {
				i := row + first
				y := int32(row*boxH + 4)
				value := "Needed"
				if i == 2 && seconds > 0 {
					value = fmt.Sprintf("%ds", seconds)
				}
				if i < 2 && active[i] {
					value = "Active"
				}
				drawPrecisionText(mask, names[i], 27, y, false)
				drawPrecisionText(mask, value, boxW-9, y, true)
			}
			winapi.GdiFlush.Call()
			for row := 0; row < rows; row++ {
				i := row + first
				offset := uintptr(row * boxW * boxH * 4)
				progress := -1
				if i == 2 {
					progress = seconds
				}
				drawPrecisionPanel(unsafe.Add(maskBits, offset), unsafe.Add(layerBits, offset), boxW, boxH, progress, style)
				pixels := unsafe.Slice((*uint32)(unsafe.Add(layerBits, offset)), boxW*boxH)
				icon := icons[i]
				bounds := icon.Bounds()
				for y := 0; y < bounds.Dy(); y++ {
					for x := 0; x < bounds.Dx(); x++ {
						r, g, b, a := icon.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()
						if a == 65535 {
							pixels[(y+5)*boxW+x+8] = 0xff000000 | r>>8<<16 | g>>8<<8 | b>>8
						}
					}
				}
			}
		}
		if !shown || changed || position != lastPosition {
			size := winapi.SIZE{CX: boxW, CY: int32(boxH * rows)}
			source := winapi.POINT{}
			blend := winapi.BLENDFUNCTION{BlendOp: winapi.AC_SRC_OVER, SourceConstantAlpha: 255, AlphaFormat: winapi.AC_SRC_ALPHA}
			winapi.UpdateLayeredWindow.Call(window, screen, uintptr(unsafe.Pointer(&position)),
				uintptr(unsafe.Pointer(&size)), layer, uintptr(unsafe.Pointer(&source)), 0,
				uintptr(unsafe.Pointer(&blend)), winapi.ULW_ALPHA)
			lastSeconds, lastStyle, lastPosition = seconds, style, position
			lastMode, lastActive = mode, active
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

func drawPrecisionText(dc uintptr, text string, x, y int32, alignRight bool) {
	label := syscall.StringToUTF16(text)
	length := uintptr(len(label) - 1)
	if alignRight {
		var size winapi.SIZE
		winapi.GetTextExtentPoint32W.Call(dc, uintptr(unsafe.Pointer(&label[0])), length, uintptr(unsafe.Pointer(&size)))
		x -= size.CX
	}
	winapi.TextOutW.Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&label[0])), length)
}

func drawPrecisionPanel(maskBits, layerBits unsafe.Pointer, w, h int32, seconds int, bssStyle bool) {
	mask := unsafe.Slice((*uint32)(maskBits), int(w*h))
	layer := unsafe.Slice((*uint32)(layerBits), int(w*h))
	progress := int32(seconds) * (w - 18) / 60
	panel, track, label := uint32(0x121117), uint32(0x383541), uint32(0xf5f2fa)
	timerColor := uint32(0xe4caff)
	if bssStyle {
		panel, track, label, timerColor = 0xe6f4fb, 0x9db3bd, 0x233844, 0x24592b
	}
	if seconds > 0 && seconds <= precisionWarningSeconds {
		timerColor = 0xffc867
		if bssStyle {
			timerColor = 0x814900
		}
	}
	for y := int32(0); y < h; y++ {
		for x := int32(0); x < w; x++ {
			i := y*w + x
			dx, dy := max(0, 7-min(x, w-1-x)), max(0, 7-min(y, h-1-y))
			if dx*dx+dy*dy > 49 {
				layer[i] = 0
				continue
			}
			background := panel
			if seconds >= 0 && y >= h-8 && y < h-5 && x >= 9 && x < w-9 {
				background = track
				if x-9 < progress {
					background = timerColor
				}
			}
			color := label
			if x >= w-47 {
				color = timerColor
			}
			if bssStyle && x >= w-52 && x < w-5 && y >= 3 && y < 22 {
				background, color = 0x5d686b, 0xffffff
			}
			coverage := mask[i] & 255
			bgAlpha := 230 * (255 - coverage) / 255
			blend := func(shift uint) uint32 {
				return ((color>>shift&255)*coverage + (background>>shift&255)*bgAlpha) / 255
			}
			layer[i] = (coverage+bgAlpha)<<24 | blend(16)<<16 | blend(8)<<8 | blend(0)
		}
	}
}

// hasBoostIcon сопоставляет несколько точек значка в полосе баффов.
// Нижний правый угол пропущен, поскольку там отображается стек.
func hasBoostIcon(pixels []uint32, width, height int, icon image.Image) bool {
	points := [...]struct{ x, y int }{{2, 2}, {7, 2}, {11, 2}, {2, 5}, {6, 5}, {10, 5}, {2, 8}, {5, 8}, {8, 8}, {2, 11}, {5, 11}}
	var colors [len(points)]uint32
	for i, p := range points {
		r, g, b, _ := icon.At(p.x, p.y).RGBA()
		colors[i] = r>>8<<16 | g>>8<<8 | b>>8
	}
	for size := 22; size <= 66; size += 2 {
		for y := 20; y+size <= height; y += 2 {
			for x := 0; x+size <= width; x += 2 {
				matches := 0
				for i, p := range points {
					got := pixels[(y+p.y*size/14)*width+x+p.x*size/14]
					want := colors[i]
					d := abs(int(got>>16&255)-int(want>>16&255)) +
						abs(int(got>>8&255)-int(want>>8&255)) + abs(int(got&255)-int(want&255))
					if d < 90 {
						matches++
					}
					if i+1-matches > 2 {
						break
					}
				}
				if matches >= len(points)-2 {
					return true
				}
			}
		}
	}
	return false
}
