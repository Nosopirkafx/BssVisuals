//go:build windows

package roblox

import (
	"strings"
	"syscall"
	"unsafe"

	"bssvisuals/internal/winapi"
)

// Rect — клиентская область окна в экранных координатах.
type Rect struct {
	X, Y, W, H int32
}

// Find ищет видимое окно Roblox по классу или заголовку.
func Find() uintptr {
	var found uintptr

	callback := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		if visible, _, _ := winapi.IsWindowVisible.Call(hwnd); visible == 0 {
			return 1
		}

		var class [64]uint16
		n, _, _ := winapi.GetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
		if n > 0 && strings.EqualFold(syscall.UTF16ToString(class[:n]), "Roblox") {
			found = hwnd
			return 0
		}

		var title [256]uint16
		n, _, _ = winapi.GetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
		if n > 0 && strings.Contains(strings.ToLower(syscall.UTF16ToString(title[:n])), "roblox") {
			found = hwnd
			return 0
		}

		return 1
	})

	winapi.EnumWindows.Call(callback, 0)
	return found
}

// Focus разворачивает окно и пытается вывести его на передний план.
func Focus(hwnd uintptr) bool {
	if iconic, _, _ := winapi.IsIconic.Call(hwnd); iconic != 0 {
		winapi.ShowWindow.Call(hwnd, winapi.SW_RESTORE)
	} else {
		winapi.ShowWindow.Call(hwnd, winapi.SW_SHOW)
	}

	winapi.BringWindowToTop.Call(hwnd)
	winapi.SetForegroundWindow.Call(hwnd)

	if fg, _, _ := winapi.GetForegroundWindow.Call(); fg == hwnd {
		return true
	}

	winapi.SwitchToThisWindow.Call(hwnd, 1)
	fg, _, _ := winapi.GetForegroundWindow.Call()
	return fg == hwnd
}

// ClientRect возвращает клиентскую область окна в экранных координатах.
func ClientRect(hwnd uintptr) (Rect, bool) {
	var rc winapi.RECT
	if ok, _, _ := winapi.GetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc))); ok == 0 {
		return Rect{}, false
	}

	pt := winapi.POINT{}
	winapi.ClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))

	return Rect{
		X: pt.X,
		Y: pt.Y,
		W: rc.Right - rc.Left,
		H: rc.Bottom - rc.Top,
	}, true
}

// PID возвращает идентификатор процесса, которому принадлежит окно.
func PID(hwnd uintptr) uint32 {
	var pid uint32
	winapi.GetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}
