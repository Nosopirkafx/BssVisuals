//go:build windows

package winapi

import "unsafe"

var (
	ShowWindowAsync   = user32.NewProc("ShowWindowAsync")
	flashWindowEx     = user32.NewProc("FlashWindowEx")
	getWindowRect     = user32.NewProc("GetWindowRect")
	monitorFromWindow = user32.NewProc("MonitorFromWindow")
	getMonitorInfo    = user32.NewProc("GetMonitorInfoW")
)

const (
	flashStop       = 0
	flashTray       = 0x00000002
	flashUntilFocus = 0x0000000C
)

type flashWindowInfo struct {
	size    uint32
	hwnd    uintptr
	flags   uint32
	count   uint32
	timeout uint32
}

func FlashTaskbar(hwnd uintptr, enabled bool) {
	flags := uint32(flashStop)
	if enabled {
		flags = flashTray | flashUntilFocus
	}
	info := flashWindowInfo{hwnd: hwnd, flags: flags}
	info.size = uint32(unsafe.Sizeof(info))
	flashWindowEx.Call(uintptr(unsafe.Pointer(&info)))
}

type monitorInfo struct {
	size          uint32
	monitor, work RECT
	flags         uint32
}

// PlaceWindowPair располагает два окна рядом в рабочей области монитора,
// если они помещаются при текущем масштабе.
func PlaceWindowPair(first, second uintptr) {
	const monitorDefaultToNearest = 2
	const asyncWindowPos = 0x4000
	monitor, _, _ := monitorFromWindow.Call(first, monitorDefaultToNearest)
	info := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return
	}
	var a, b RECT
	if ok, _, _ := getWindowRect.Call(first, uintptr(unsafe.Pointer(&a))); ok == 0 {
		return
	}
	if ok, _, _ := getWindowRect.Call(second, uintptr(unsafe.Pointer(&b))); ok == 0 {
		return
	}
	const gap int32 = 12
	aw, ah, bw, bh := a.Right-a.Left, a.Bottom-a.Top, b.Right-b.Left, b.Bottom-b.Top
	width, height := info.work.Right-info.work.Left, info.work.Bottom-info.work.Top
	if aw+bw+gap > width || max(ah, bh) > height {
		return
	}
	x := info.work.Left + (width-aw-bw-gap)/2
	y := info.work.Top + (height-ah)/2
	flags := uintptr(SWP_NOSIZE | SWP_NOZORDER | SWP_NOACTIVATE | asyncWindowPos)
	SetWindowPos.Call(first, 0, uintptr(x), uintptr(y), 0, 0, flags)
	SetWindowPos.Call(second, 0, uintptr(x+aw+gap), uintptr(info.work.Top+(height-bh)/2), 0, 0, flags)
}
