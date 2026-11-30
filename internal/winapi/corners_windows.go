//go:build windows

package winapi

import (
	"syscall"
	"unsafe"
)

var dwmSetWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

// RoundSmallCorners запрашивает сглаженное скругление у оконного композитора.
func RoundSmallCorners(hwnd uintptr) bool {
	const (
		cornerPreference = 33 // DWMWA_WINDOW_CORNER_PREFERENCE
		borderColor      = 34 // DWMWA_BORDER_COLOR
	)
	roundSmall := uint32(3) // DWMWCP_ROUNDSMALL
	result, _, _ := dwmSetWindowAttribute.Call(hwnd, cornerPreference,
		uintptr(unsafe.Pointer(&roundSmall)), unsafe.Sizeof(roundSmall))
	if int32(result) < 0 {
		return false
	}
	noBorder := uint32(0xfffffffe) // DWMWA_COLOR_NONE
	dwmSetWindowAttribute.Call(hwnd, borderColor,
		uintptr(unsafe.Pointer(&noBorder)), unsafe.Sizeof(noBorder))
	return true
}
