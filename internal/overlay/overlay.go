//go:build windows

package overlay

import (
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"bssvisuals/internal/winapi"
)

const (
	className  = "BSSVisualsOverlay"
	windowName = "BSS Visuals"
)

var (
	classOnce sync.Once
	classAtom uintptr

	wndProc = syscall.NewCallback(func(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
		r, _, _ := winapi.DefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
		return r
	})
)

// ShowCentered показывает текст по центру указанной области экрана.
func ShowCentered(areaX, areaY, areaW, areaH int32, text string, duration time.Duration) bool {
	if areaW <= 0 || areaH <= 0 {
		return false
	}

	// Окно и его очередь сообщений привязаны к потоку ОС.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !ensureClass() {
		return false
	}

	screenDC, _, _ := winapi.GetDC.Call(0)
	if screenDC == 0 {
		return false
	}
	defer winapi.ReleaseDC.Call(0, screenDC)

	memDC, _, _ := winapi.CreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return false
	}
	defer winapi.DeleteDC.Call(memDC)

	fontHeight := areaH / 36
	if fontHeight < 24 {
		fontHeight = 24
	}
	if fontHeight > 40 {
		fontHeight = 40
	}

	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	hfont, _, _ := winapi.CreateFontW.Call(
		uintptr(int32(-fontHeight)), 0, 0, 0, uintptr(winapi.FW_SEMIBOLD), 0, 0, 0,
		uintptr(winapi.DEFAULT_CHARSET), uintptr(winapi.OUT_DEFAULT_PRECIS),
		uintptr(winapi.CLIP_DEFAULT_PRECIS), uintptr(winapi.ANTIALIASED_QUALITY),
		uintptr(winapi.DEFAULT_PITCH|winapi.FF_DONTCARE),
		uintptr(unsafe.Pointer(face)),
	)
	if hfont == 0 {
		return false
	}
	defer winapi.DeleteObject.Call(hfont)

	oldMemFont, _, _ := winapi.SelectObject.Call(memDC, hfont)
	defer winapi.SelectObject.Call(memDC, oldMemFont)

	textPtr, _ := syscall.UTF16PtrFromString(text)
	textLen := len(syscall.StringToUTF16(text)) - 1

	var size winapi.SIZE
	winapi.GetTextExtentPoint32W.Call(
		memDC,
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(textLen),
		uintptr(unsafe.Pointer(&size)),
	)
	if size.CX <= 0 || size.CY <= 0 {
		return false
	}

	pad := fontHeight / 2
	winW := size.CX + pad*2
	winH := size.CY + pad*2

	maskDC, maskBmp, oldMask, maskBits := newSurface(memDC, winW, winH)
	if maskBmp == 0 {
		return false
	}
	defer func() {
		winapi.SelectObject.Call(maskDC, oldMask)
		winapi.DeleteObject.Call(maskBmp)
		winapi.DeleteDC.Call(maskDC)
	}()

	outDC, outBmp, oldOut, outBits := newSurface(memDC, winW, winH)
	if outBmp == 0 {
		return false
	}
	defer func() {
		winapi.SelectObject.Call(outDC, oldOut)
		winapi.DeleteObject.Call(outBmp)
		winapi.DeleteDC.Call(outDC)
	}()

	oldMaskFont, _, _ := winapi.SelectObject.Call(maskDC, hfont)
	winapi.SetBkMode.Call(maskDC, winapi.TRANSPARENT)
	winapi.SetTextColor.Call(maskDC, 0x00FFFFFF)
	winapi.TextOutW.Call(
		maskDC,
		uintptr(pad),
		uintptr(pad),
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(textLen),
	)
	winapi.SelectObject.Call(maskDC, oldMaskFont)

	composite(maskBits, outBits, winW, winH)

	x := areaX + (areaW-winW)/2
	y := areaY + (areaH-winH)/2

	namePtr, _ := syscall.UTF16PtrFromString(className)
	titlePtr, _ := syscall.UTF16PtrFromString(windowName)
	hInstance, _, _ := winapi.GetModuleHandleW.Call(0)

	exStyle := uintptr(winapi.WS_EX_LAYERED | winapi.WS_EX_TRANSPARENT | winapi.WS_EX_TOPMOST |
		winapi.WS_EX_TOOLWINDOW | winapi.WS_EX_NOACTIVATE)

	hwnd, _, _ := winapi.CreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(namePtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		uintptr(winapi.WS_POPUP),
		uintptr(x), uintptr(y), uintptr(winW), uintptr(winH),
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		return false
	}
	defer winapi.DestroyWindow.Call(hwnd)

	ptDst := winapi.POINT{X: x, Y: y}
	ptSrc := winapi.POINT{}
	winSize := winapi.SIZE{CX: winW, CY: winH}
	blend := winapi.BLENDFUNCTION{
		BlendOp:             winapi.AC_SRC_OVER,
		SourceConstantAlpha: 255,
		AlphaFormat:         winapi.AC_SRC_ALPHA,
	}

	update := func() {
		winapi.UpdateLayeredWindow.Call(
			hwnd,
			screenDC,
			uintptr(unsafe.Pointer(&ptDst)),
			uintptr(unsafe.Pointer(&winSize)),
			outDC,
			uintptr(unsafe.Pointer(&ptSrc)),
			0,
			uintptr(unsafe.Pointer(&blend)),
			uintptr(winapi.ULW_ALPHA),
		)
	}

	update()
	winapi.ShowWindow.Call(hwnd, winapi.SW_SHOWNOACTIVATE)
	winapi.SetWindowPos.Call(
		hwnd, winapi.HWND_TOPMOST,
		uintptr(x), uintptr(y), uintptr(winW), uintptr(winH),
		uintptr(winapi.SWP_NOACTIVATE|winapi.SWP_SHOWWINDOW),
	)

	const fade = 500 * time.Millisecond
	hold := duration - fade
	if hold < 0 {
		hold = 0
	}

	deadline := time.Now().Add(hold)
	for time.Now().Before(deadline) {
		pump()
		time.Sleep(10 * time.Millisecond)
	}

	const steps = 20
	for i := 0; i <= steps; i++ {
		blend.SourceConstantAlpha = byte(255 - i*255/steps)
		update()
		pump()
		time.Sleep(fade / steps)
	}

	return true
}

func ensureClass() bool {
	classOnce.Do(func() {
		namePtr, _ := syscall.UTF16PtrFromString(className)
		hInstance, _, _ := winapi.GetModuleHandleW.Call(0)
		wc := winapi.WNDCLASSEXW{
			CbSize:        uint32(unsafe.Sizeof(winapi.WNDCLASSEXW{})),
			LpfnWndProc:   wndProc,
			HInstance:     hInstance,
			LpszClassName: namePtr,
		}
		classAtom, _, _ = winapi.RegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
	return classAtom != 0
}

func pump() {
	var msg winapi.MSG
	for {
		r, _, _ := winapi.PeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, winapi.PM_REMOVE)
		if r == 0 {
			return
		}
		winapi.TranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		winapi.DispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

// newSurface создаёт 32-битную DIB-поверхность и выбирает её в новый DC.
func newSurface(refDC uintptr, w, h int32) (dc, bmp, old uintptr, bits unsafe.Pointer) {
	dc, _, _ = winapi.CreateCompatibleDC.Call(refDC)
	if dc == 0 {
		return
	}

	bmi := winapi.BITMAPINFO{}
	bmi.BmiHeader.BiSize = uint32(unsafe.Sizeof(winapi.BITMAPINFOHEADER{}))
	bmi.BmiHeader.BiWidth = w
	bmi.BmiHeader.BiHeight = -h // top-down
	bmi.BmiHeader.BiPlanes = 1
	bmi.BmiHeader.BiBitCount = 32
	bmi.BmiHeader.BiCompression = winapi.BI_RGB

	bmp, _, _ = winapi.CreateDIBSection.Call(
		dc,
		uintptr(unsafe.Pointer(&bmi)),
		uintptr(winapi.DIB_RGB_COLORS),
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if bmp == 0 {
		winapi.DeleteDC.Call(dc)
		return
	}

	old, _, _ = winapi.SelectObject.Call(dc, bmp)

	pixels := unsafe.Slice((*uint32)(bits), int(w*h))
	for i := range pixels {
		pixels[i] = 0
	}
	return
}

// composite превращает маску текста в премультиплицированную BGRA-картинку с тенью.
func composite(maskBits, outBits unsafe.Pointer, w, h int32) {
	mask := unsafe.Slice((*uint32)(maskBits), int(w*h))
	out := unsafe.Slice((*uint32)(outBits), int(w*h))

	const (
		honeyR = 0xFF
		honeyG = 0xC8
		honeyB = 0x2C
		shadow = int32(2)
	)

	for y := int32(0); y < h; y++ {
		for x := int32(0); x < w; x++ {
			i := y*w + x
			m := float64(mask[i]&0xFF) / 255

			var s float64
			sx, sy := x-shadow, y-shadow
			if sx >= 0 && sy >= 0 {
				s = float64(mask[sy*w+sx]&0xFF) / 255 * 0.55
			}

			a := m + s*(1-m)
			r := float64(honeyR) * m
			g := float64(honeyG) * m
			b := float64(honeyB) * m

			out[i] = uint32(a*255+0.5)<<24 |
				uint32(r+0.5)<<16 |
				uint32(g+0.5)<<8 |
				uint32(b+0.5)
		}
	}
}
