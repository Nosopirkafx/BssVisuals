//go:build windows

package hud

import (
	"image"
	"unsafe"

	"bssvisuals/internal/winapi"
)

// paintFrame передаёт композитору премультиплицированные BGRA-пиксели.
func paintFrame(hwnd uintptr, frame image.Image, opacity byte) bool {
	bounds := frame.Bounds()
	w, h := int32(bounds.Dx()), int32(bounds.Dy())
	dc, _, _ := winapi.CreateCompatibleDC.Call(0)
	if dc == 0 {
		return false
	}
	defer winapi.DeleteDC.Call(dc)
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
	for i := range pixels {
		r, g, b, a := frame.At(bounds.Min.X+i%int(w), bounds.Min.Y+i/int(w)).RGBA()
		pixels[i] = a>>8<<24 | r>>8<<16 | g>>8<<8 | b>>8
	}
	size := winapi.SIZE{CX: w, CY: h}
	src := winapi.POINT{}
	blend := winapi.BLENDFUNCTION{SourceConstantAlpha: opacity, AlphaFormat: winapi.AC_SRC_ALPHA}
	ok, _, _ := winapi.UpdateLayeredWindow.Call(hwnd, 0, 0, uintptr(unsafe.Pointer(&size)),
		dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), winapi.ULW_ALPHA)
	return ok != 0
}
