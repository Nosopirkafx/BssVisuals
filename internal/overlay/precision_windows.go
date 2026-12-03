//go:build windows

package overlay

import (
	"bytes"
	_ "embed"
	"fmt"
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

// RunPrecision показывает таймер на отдельном прозрачном слое.
func RunPrecision(target uintptr, enabled func() bool, bssStyle func() bool, warn func(), stop <-chan struct{}) {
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
	icon, err := png.Decode(bytes.NewReader(precisionIcon))
	if err != nil {
		return
	}
	iconBounds := icon.Bounds()
	mask, maskBMP, maskOld, maskBits := newSurface(screen, boxW, boxH)
	if maskBMP == 0 {
		return
	}
	defer releaseSurface(mask, maskBMP, maskOld)
	layer, layerBMP, layerOld, layerBits := newSurface(screen, boxW, boxH)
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
	var lastStyle bool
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
		if !enabled() {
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
				}
			}
		}

		if reminder.update(seconds, observed, time.Now()) && warn != nil {
			warn()
		}
		if seconds == 0 {
			if shown {
				winapi.ShowWindow.Call(window, winapi.SW_HIDE)
				shown = false
			}
			continue
		}
		position := winapi.POINT{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
		style := bssStyle()
		if seconds != lastSeconds || style != lastStyle {
			clear(unsafe.Slice((*uint32)(maskBits), boxW*boxH))
			drawPrecisionText(mask, "Precision", 27, 4, false)
			drawPrecisionText(mask, fmt.Sprintf("%ds", seconds), boxW-9, 4, true)
			winapi.GdiFlush.Call()
			drawPrecisionPanel(maskBits, layerBits, boxW, boxH, seconds, style)
			pixels := unsafe.Slice((*uint32)(layerBits), boxW*boxH)
			for y := 0; y < iconBounds.Dy(); y++ {
				for x := 0; x < iconBounds.Dx(); x++ {
					r, g, b, a := icon.At(x+iconBounds.Min.X, y+iconBounds.Min.Y).RGBA()
					if a == 65535 {
						pixels[(y+5)*boxW+x+8] = 0xff000000 | r>>8<<16 | g>>8<<8 | b>>8
					}
				}
			}
		}
		if !shown || seconds != lastSeconds || style != lastStyle || position != lastPosition {
			size := winapi.SIZE{CX: boxW, CY: boxH}
			source := winapi.POINT{}
			blend := winapi.BLENDFUNCTION{BlendOp: winapi.AC_SRC_OVER, SourceConstantAlpha: 255, AlphaFormat: winapi.AC_SRC_ALPHA}
			winapi.UpdateLayeredWindow.Call(window, screen, uintptr(unsafe.Pointer(&position)),
				uintptr(unsafe.Pointer(&size)), layer, uintptr(unsafe.Pointer(&source)), 0,
				uintptr(unsafe.Pointer(&blend)), winapi.ULW_ALPHA)
			lastSeconds, lastStyle, lastPosition = seconds, style, position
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
	if seconds <= precisionWarningSeconds {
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
			if y >= h-8 && y < h-5 && x >= 9 && x < w-9 {
				background = track
				if x-9 < progress {
					background = timerColor
				}
			}
			color := label
			if x >= w-34 {
				color = timerColor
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
