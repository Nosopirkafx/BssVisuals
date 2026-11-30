//go:build windows

package overlay

import (
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"bssvisuals/internal/roblox"
	"bssvisuals/internal/winapi"
)

// RunPrecision показывает таймер на отдельном прозрачном слое.
func RunPrecision(target uintptr, enabled func() bool, stop <-chan struct{}) {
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

	const boxW, boxH = 240, 54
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
		^uintptr(31), 0, 0, 0, winapi.FW_SEMIBOLD, 0, 0, 0,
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
	var lastSeconds int
	var shown bool
	var lastPosition winapi.POINT
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		pump()
		seconds := 0
		if !enabled() {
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
					winapi.GdiFlush.Call()
					pixels := unsafe.Slice((*uint32)(captureBits), int(captureW*captureH))
					seconds = precisionSeconds(pixels, int(captureW), int(captureH))
				}
			}
		}

		if seconds == 0 {
			if shown {
				winapi.ShowWindow.Call(window, winapi.SW_HIDE)
				shown = false
			}
			continue
		}
		position := winapi.POINT{X: rect.X + (rect.W-boxW)/2, Y: rect.Y + (rect.H-boxH)/2}
		if seconds != lastSeconds {
			clear(unsafe.Slice((*uint32)(maskBits), boxW*boxH))
			label := syscall.StringToUTF16(fmt.Sprintf("Precision · %ds", seconds))
			var size winapi.SIZE
			winapi.GetTextExtentPoint32W.Call(mask, uintptr(unsafe.Pointer(&label[0])), uintptr(len(label)-1), uintptr(unsafe.Pointer(&size)))
			winapi.TextOutW.Call(mask, uintptr((boxW-size.CX)/2), uintptr((boxH-size.CY)/2),
				uintptr(unsafe.Pointer(&label[0])), uintptr(len(label)-1))
			winapi.GdiFlush.Call()
			composite(maskBits, layerBits, boxW, boxH)
		}
		if !shown || seconds != lastSeconds || position != lastPosition {
			size := winapi.SIZE{CX: boxW, CY: boxH}
			source := winapi.POINT{}
			blend := winapi.BLENDFUNCTION{BlendOp: winapi.AC_SRC_OVER, SourceConstantAlpha: 255, AlphaFormat: winapi.AC_SRC_ALPHA}
			winapi.UpdateLayeredWindow.Call(window, screen, uintptr(unsafe.Pointer(&position)),
				uintptr(unsafe.Pointer(&size)), layer, uintptr(unsafe.Pointer(&source)), 0,
				uintptr(unsafe.Pointer(&blend)), winapi.ULW_ALPHA)
			lastSeconds, lastPosition = seconds, position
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
