//go:build windows

package winapi

import "unsafe"

var (
	ShowWindowAsync = user32.NewProc("ShowWindowAsync")
	flashWindowEx   = user32.NewProc("FlashWindowEx")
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
