//go:build windows

package console

import (
	"os"
	"syscall"
	"unsafe"
)

const enableVirtualTerminalProcessing uint32 = 0x0004

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode     = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode     = kernel32.NewProc("SetConsoleMode")
	procSetConsoleTitleW   = kernel32.NewProc("SetConsoleTitleW")
	procSetConsoleOutputCP = kernel32.NewProc("SetConsoleOutputCP")
)

func stdoutHandle() syscall.Handle {
	return syscall.Handle(os.Stdout.Fd())
}

// IsTTY сообщает, подключён ли stdout к консоли.
func IsTTY() bool {
	var mode uint32
	r, _, _ := procGetConsoleMode.Call(uintptr(stdoutHandle()), uintptr(unsafe.Pointer(&mode)))
	return r != 0
}

// EnableVT включает поддержку ANSI-последовательностей в текущей консоли.
func EnableVT() bool {
	h := stdoutHandle()

	var mode uint32
	if r, _, _ := procGetConsoleMode.Call(uintptr(h), uintptr(unsafe.Pointer(&mode))); r == 0 {
		return false
	}

	mode |= enableVirtualTerminalProcessing
	r, _, _ := procSetConsoleMode.Call(uintptr(h), uintptr(mode))
	return r != 0
}

// SetUTF8 переключает кодовую страницу вывода на UTF-8.
func SetUTF8() {
	procSetConsoleOutputCP.Call(65001)
}

// SetTitle задаёт заголовок окна консоли.
func SetTitle(title string) {
	ptr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	procSetConsoleTitleW.Call(uintptr(unsafe.Pointer(ptr)))
}
