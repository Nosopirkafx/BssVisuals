//go:build windows

package hud

import (
	"math"
	"syscall"
	"time"
	"unsafe"

	"bssvisuals/internal/roblox"
	"bssvisuals/internal/winapi"
)

const glowSpread = 11

type glowWindow struct {
	hwnd  uintptr
	rect  roblox.Rect
	color uint32

	shown   bool
	level   uint32
	opacity byte
}

func newLayerWindow(name string) uintptr {
	class, _ := syscall.UTF16PtrFromString("Static")
	title, _ := syscall.UTF16PtrFromString(name)
	hwnd, _, _ := winapi.CreateWindowExW.Call(
		winapi.WS_EX_LAYERED|winapi.WS_EX_TRANSPARENT|winapi.WS_EX_TOOLWINDOW|winapi.WS_EX_NOACTIVATE,
		uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), winapi.WS_POPUP, 0, 0, 1, 1, 0, 0, 0, 0)
	return hwnd
}

func (g *glowWindow) update(hud uintptr, rect roblox.Rect, visible bool, color uint32, opacity byte) {
	if g.hwnd == 0 {
		return
	}
	if !visible {
		if g.shown {
			winapi.ShowWindow.Call(g.hwnd, winapi.SW_HIDE)
			g.shown = false
		}
		return
	}

	// Квантуем слабую пульсацию, чтобы не перерисовывать одинаковые кадры.
	const period = 4 * time.Second
	phase := float64(time.Now().UnixNano()%int64(period)) / float64(period)
	level := 112 + 4*uint32(math.Round(1+math.Cos(2*math.Pi*phase)))
	if g.rect.W != rect.W || g.rect.H != rect.H || g.color != color || g.level != level || g.opacity != opacity {
		if !paintGlow(g.hwnd, rect.W, rect.H, color, level, opacity) {
			return
		}
	}
	if !g.shown || g.rect != rect {
		// Слой расположен непосредственно под HUD и движется вместе с ним.
		winapi.SetWindowPos.Call(g.hwnd, hud, uintptr(rect.X-glowSpread), uintptr(rect.Y-glowSpread),
			0, 0, winapi.SWP_NOSIZE|winapi.SWP_NOACTIVATE|winapi.SWP_SHOWWINDOW)
	}
	g.rect, g.color, g.level, g.opacity, g.shown = rect, color, level, opacity, true
}

func paintGlow(hwnd uintptr, width, height int32, color, level uint32, opacity byte) bool {
	dc, _, _ := winapi.CreateCompatibleDC.Call(0)
	if dc == 0 {
		return false
	}
	defer winapi.DeleteDC.Call(dc)

	w, h := width+2*glowSpread, height+2*glowSpread
	info := winapi.BITMAPINFO{BmiHeader: winapi.BITMAPINFOHEADER{
		BiSize:  uint32(unsafe.Sizeof(winapi.BITMAPINFOHEADER{})),
		BiWidth: w, BiHeight: -h, BiPlanes: 1, BiBitCount: 32, BiCompression: winapi.BI_RGB,
	}}
	var bits *uint32
	bmp, _, _ := winapi.CreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&info)), winapi.DIB_RGB_COLORS,
		uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		return false
	}
	defer winapi.DeleteObject.Call(bmp)
	old, _, _ := winapi.SelectObject.Call(dc, bmp)
	defer winapi.SelectObject.Call(dc, old)

	pixels := unsafe.Slice(bits, int(w*h))
	halfW, halfH := float64(width)/2, float64(height)/2
	radius := 8.0
	for y := int32(0); y < h; y++ {
		for x := int32(0); x < w; x++ {
			// Расстояние от внешнего скруглённого края. Внутри плашки слой прозрачен.
			dx := math.Abs(float64(x)+0.5-float64(w)/2) - halfW + radius
			dy := math.Abs(float64(y)+0.5-float64(h)/2) - halfH + radius
			d := math.Hypot(max(0, dx), max(0, dy)) + min(0, max(dx, dy)) - radius
			if d < 0 || d >= glowSpread {
				pixels[y*w+x] = 0
				continue
			}
			fade := 1 - d/glowSpread
			alpha := uint32(float64(level) * fade * fade)
			pixels[y*w+x] = alpha<<24 | ((color>>16)&255)*alpha/255<<16 |
				((color>>8)&255)*alpha/255<<8 | (color&255)*alpha/255
		}
	}

	size := winapi.SIZE{CX: w, CY: h}
	src := winapi.POINT{}
	blend := winapi.BLENDFUNCTION{SourceConstantAlpha: opacity, AlphaFormat: winapi.AC_SRC_ALPHA}
	ok, _, _ := winapi.UpdateLayeredWindow.Call(hwnd, 0, 0, uintptr(unsafe.Pointer(&size)),
		dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), winapi.ULW_ALPHA)
	return ok != 0
}
