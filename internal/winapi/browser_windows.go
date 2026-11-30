//go:build windows

package winapi

import (
	"syscall"
	"unsafe"
)

var shellExecuteW = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")

// OpenBrowser открывает адрес в браузере Windows по умолчанию.
func OpenBrowser(url string) bool {
	return shellOpen(url)
}

// OpenFolder открывает папку в Проводнике Windows.
func OpenFolder(path string) bool {
	return shellOpen(path)
}

func shellOpen(target string) bool {
	action, _ := syscall.UTF16PtrFromString("open")
	address, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return false
	}
	result, _, _ := shellExecuteW.Call(0, uintptr(unsafe.Pointer(action)),
		uintptr(unsafe.Pointer(address)), 0, 0, SW_SHOW)
	return result > 32
}
