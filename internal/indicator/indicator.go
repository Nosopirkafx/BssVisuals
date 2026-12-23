//go:build windows

package indicator

import (
	"math"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"bssvisuals/internal/appearance"
	"bssvisuals/internal/roblox"
	"bssvisuals/internal/winapi"
)

const (
	className   = "BSSVisualsIndicator"
	windowTitle = "BSS Visuals Indicator"

	// dotSize — диаметр точки в физических пикселях.
	dotSize = 10
	// margin — отступ от верхнего и правого края клиентской области игры.
	margin = 10
)

// Options задаёт цель индикатора.
type Options struct {
	// Target — окно Roblox. 0 означает демо-режим (первичный экран).
	Target uintptr
	// Duration — авто-закрытие для демо. 0 — работать до выхода процесса.
	Duration      time.Duration
	WindowUpdates <-chan struct{}
	Stop          <-chan struct{}
	Accent        func() string
}

var (
	classOnce sync.Once
	classAtom uintptr

	wndProc = syscall.NewCallback(func(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
		r, _, _ := winapi.DefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
		return r
	})
)

// Run создаёт маленькую жёлтую точку в правом верхнем углу игры и держит её,
// пока процесс жив. Вызывать из отдельной горутины.
func Run(opts Options) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !ensureClass() {
		return
	}

	screenDC, _, _ := winapi.GetDC.Call(0)
	if screenDC == 0 {
		return
	}
	defer winapi.ReleaseDC.Call(0, screenDC)

	memDC, _, _ := winapi.CreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return
	}
	defer winapi.DeleteDC.Call(memDC)

	bmp, oldBmp, bits := newDotSurface(memDC)
	if bmp == 0 {
		return
	}
	defer func() {
		winapi.SelectObject.Call(memDC, oldBmp)
		winapi.DeleteObject.Call(bmp)
	}()

	namePtr, _ := syscall.UTF16PtrFromString(className)
	titlePtr, _ := syscall.UTF16PtrFromString(windowTitle)
	hInstance, _, _ := winapi.GetModuleHandleW.Call(0)

	exStyle := uintptr(winapi.WS_EX_LAYERED | winapi.WS_EX_TRANSPARENT | winapi.WS_EX_TOPMOST |
		winapi.WS_EX_TOOLWINDOW | winapi.WS_EX_NOACTIVATE)

	hwnd, _, _ := winapi.CreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(namePtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		uintptr(winapi.WS_POPUP),
		0, 0, dotSize, dotSize,
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		return
	}
	defer winapi.DestroyWindow.Call(hwnd)

	ptSrc := winapi.POINT{}
	winSize := winapi.SIZE{CX: dotSize, CY: dotSize}
	blend := winapi.BLENDFUNCTION{
		BlendOp:             winapi.AC_SRC_OVER,
		SourceConstantAlpha: 255,
		AlphaFormat:         winapi.AC_SRC_ALPHA,
	}

	// Первичная отрисовка задаёт содержимое и размер слоя. Окно ещё скрыто.
	ptDst := winapi.POINT{}
	winapi.UpdateLayeredWindow.Call(
		hwnd,
		screenDC,
		uintptr(unsafe.Pointer(&ptDst)),
		uintptr(unsafe.Pointer(&winSize)),
		memDC,
		uintptr(unsafe.Pointer(&ptSrc)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		uintptr(winapi.ULW_ALPHA),
	)

	var timeout <-chan time.Time
	if opts.Duration > 0 {
		timer := time.NewTimer(opts.Duration)
		defer timer.Stop()
		timeout = timer.C
	}
	ticker := time.NewTicker(roblox.WindowCheckInterval)
	defer ticker.Stop()

	shown := false
	lastX, lastY := int32(0), int32(0)
	lastColor := appearance.AccentRGB("")

	for {
		if opts.Accent != nil {
			color := appearance.AccentRGB(opts.Accent())
			if color != lastColor {
				drawDot(bits, color)
				winapi.UpdateLayeredWindow.Call(hwnd, screenDC, 0,
					uintptr(unsafe.Pointer(&winSize)), memDC, uintptr(unsafe.Pointer(&ptSrc)),
					0, uintptr(unsafe.Pointer(&blend)), uintptr(winapi.ULW_ALPHA))
				lastColor = color
			}
		}
		x, y, visible := position(opts.Target)
		if visible {
			if x != lastX || y != lastY || !shown {
				winapi.SetWindowPos.Call(
					hwnd, winapi.HWND_TOPMOST,
					uintptr(x), uintptr(y), dotSize, dotSize,
					uintptr(winapi.SWP_NOACTIVATE|winapi.SWP_SHOWWINDOW),
				)
				lastX, lastY = x, y
			}
			if !shown {
				winapi.ShowWindow.Call(hwnd, winapi.SW_SHOWNOACTIVATE)
				shown = true
			}
		} else if shown {
			winapi.ShowWindow.Call(hwnd, winapi.SW_HIDE)
			shown = false
		}

		pump()
		select {
		case <-opts.Stop:
			return
		case <-timeout:
			return
		case <-opts.WindowUpdates:
		case <-ticker.C:
		}
	}
}

// position возвращает экранные координаты точки и признак видимости.
func position(target uintptr) (x, y int32, visible bool) {
	if target == 0 {
		sw, _, _ := winapi.GetSystemMetrics.Call(winapi.SM_CXSCREEN)
		return int32(sw) - dotSize - margin, margin, true
	}

	if !alive(target) || !isForeground(target) {
		return 0, 0, false
	}

	r, ok := roblox.ClientRect(target)
	if !ok || r.W <= 0 || r.H <= 0 {
		return 0, 0, false
	}

	return r.X + r.W - dotSize - margin, r.Y + margin, true
}

func alive(hwnd uintptr) bool {
	if v, _, _ := winapi.IsWindow.Call(hwnd); v == 0 {
		return false
	}
	if v, _, _ := winapi.IsWindowVisible.Call(hwnd); v == 0 {
		return false
	}
	if v, _, _ := winapi.IsIconic.Call(hwnd); v != 0 {
		return false
	}
	return true
}

// isForeground проверяет, что Roblox или его дочернее окно сейчас активны.
func isForeground(hwnd uintptr) bool {
	fg, _, _ := winapi.GetForegroundWindow.Call()
	if fg == hwnd {
		return true
	}
	if fg == 0 {
		return false
	}
	root, _, _ := winapi.GetAncestor.Call(fg, winapi.GA_ROOT)
	return root == hwnd
}

// newDotSurface создаёт 32-битную DIB-поверхность с уже нарисованной точкой.
func newDotSurface(dc uintptr) (bmp, old uintptr, bits unsafe.Pointer) {
	bmi := winapi.BITMAPINFO{}
	bmi.BmiHeader.BiSize = uint32(unsafe.Sizeof(winapi.BITMAPINFOHEADER{}))
	bmi.BmiHeader.BiWidth = dotSize
	bmi.BmiHeader.BiHeight = -dotSize // top-down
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
		return 0, 0, nil
	}

	old, _, _ = winapi.SelectObject.Call(dc, bmp)
	drawDot(bits, appearance.AccentRGB(""))
	return
}

// drawDot рисует жёлтый круг с чёрной обводкой в премультиплицированном BGRA.
func drawDot(bits unsafe.Pointer, color uint32) {
	if bits == nil {
		return
	}

	red := float64((color >> 16) & 0xff)
	green := float64((color >> 8) & 0xff)
	blue := float64(color & 0xff)

	pixels := unsafe.Slice((*uint32)(bits), dotSize*dotSize)
	center := (float64(dotSize) - 1) / 2
	outerR := float64(dotSize) / 2
	innerR := outerR - 1.6

	for y := 0; y < dotSize; y++ {
		for x := 0; x < dotSize; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			d := math.Hypot(dx, dy)

			a := clamp(outerR-d+0.5, 0, 1)
			if a <= 0 {
				pixels[y*dotSize+x] = 0
				continue
			}

			inner := clamp(innerR-d+0.5, 0, 1)

			r := red * inner
			g := green * inner
			b := blue * inner

			pixels[y*dotSize+x] = uint32(a*255+0.5)<<24 |
				uint32(r*a+0.5)<<16 |
				uint32(g*a+0.5)<<8 |
				uint32(b*a+0.5)
		}
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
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
