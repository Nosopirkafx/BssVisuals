//go:build windows

package winapi

import (
	_ "embed"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// Конвертировано из встроенного стикера Photon Bee для значка Windows.
//
//go:embed tray_photon.png
var trayPhoton []byte

var (
	shellNotifyIcon        = syscall.NewLazyDLL("shell32.dll").NewProc("Shell_NotifyIconW")
	createIconFromResource = user32.NewProc("CreateIconFromResourceEx")
	destroyIcon            = user32.NewProc("DestroyIcon")
	registerWindowMessage  = user32.NewProc("RegisterWindowMessageW")
	createPopupMenu        = user32.NewProc("CreatePopupMenu")
	appendMenu             = user32.NewProc("AppendMenuW")
	destroyMenu            = user32.NewProc("DestroyMenu")
	trackPopupMenu         = user32.NewProc("TrackPopupMenu")
	endMenu                = user32.NewProc("EndMenu")
	getCursorPos           = user32.NewProc("GetCursorPos")
	postMessage            = user32.NewProc("PostMessageW")
	postQuitMessage        = user32.NewProc("PostQuitMessage")
	unregisterClass        = user32.NewProc("UnregisterClassW")
)

const (
	trayMessage    = 0x8001 // WM_APP + 1
	trayIconID     = 1
	trayExitID     = 1
	nimAdd         = 0
	nimDelete      = 2
	nifMessage     = 1
	nifIcon        = 2
	nifTip         = 4
	wmClose        = 0x0010
	wmContextMenu  = 0x007b
	wmRButtonUp    = 0x0205
	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100
)

type notifyIconData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	TimeoutOrVersion    uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

type trayStart struct {
	window uintptr
	err    error
}

// StartTray добавляет значок в область уведомлений и возвращает сигнал выхода
// и функцию снятия значка. Цикл сообщений работает на собственном OS-потоке.
func StartTray() (<-chan struct{}, func(), error) {
	ready := make(chan trayStart)
	exit := make(chan struct{}, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		runTray(ready, exit)
	}()
	start := <-ready
	if start.err != nil {
		<-done
		return nil, nil, start.err
	}
	return exit, func() {
		postMessage.Call(start.window, wmClose, 0, 0)
		<-done
	}, nil
}

func runTray(ready chan<- trayStart, exit chan<- struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	icon, _, _ := createIconFromResource.Call(uintptr(unsafe.Pointer(&trayPhoton[0])),
		uintptr(len(trayPhoton)), 1, 0x00030000, 32, 32, 0)
	if icon == 0 {
		ready <- trayStart{err: fmt.Errorf("could not load the tray icon")}
		return
	}
	defer destroyIcon.Call(icon)

	restartName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	taskbarCreated, _, _ := registerWindowMessage.Call(uintptr(unsafe.Pointer(restartName)))
	class, _ := syscall.UTF16PtrFromString("BSSVisualsTray")
	instance, _, _ := GetModuleHandleW.Call(0)

	data := notifyIconData{ID: trayIconID, Flags: nifMessage | nifIcon | nifTip, Callback: trayMessage, Icon: icon}
	data.Size = uint32(unsafe.Sizeof(data))
	copy(data.Tip[:], syscall.StringToUTF16("BSS Visuals"))

	callback := syscall.NewCallback(func(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
		switch {
		case msg == trayMessage && (lparam == wmRButtonUp || lparam == wmContextMenu):
			if trayMenu(hwnd) == trayExitID {
				select {
				case exit <- struct{}{}:
				default:
				}
			}
			return 0
		case msg == wmClose:
			endMenu.Call()
			postQuitMessage.Call(0)
			return 0
		case taskbarCreated != 0 && uintptr(msg) == taskbarCreated:
			shellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&data)))
			return 0
		}
		result, _, _ := DefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
		return result
	})
	wc := WNDCLASSEXW{CbSize: uint32(unsafe.Sizeof(WNDCLASSEXW{})), LpfnWndProc: callback, HInstance: instance, LpszClassName: class}
	atom, _, _ := RegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		ready <- trayStart{err: fmt.Errorf("could not register the tray window")}
		return
	}
	defer unregisterClass.Call(uintptr(unsafe.Pointer(class)), instance)

	// Скрытое верхнеуровневое окно получает TaskbarCreated при перезапуске Explorer.
	window, _, _ := CreateWindowExW.Call(WS_EX_TOOLWINDOW, uintptr(unsafe.Pointer(class)),
		0, WS_POPUP, 0, 0, 0, 0, 0, 0, instance, 0)
	if window == 0 {
		ready <- trayStart{err: fmt.Errorf("could not create the tray window")}
		return
	}
	defer DestroyWindow.Call(window)

	data.Window = window
	ok, _, _ := shellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&data)))
	if ok == 0 {
		ready <- trayStart{err: fmt.Errorf("could not add the tray icon")}
		return
	}
	defer func() { shellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&data))) }()
	ready <- trayStart{window: window}

	var msg MSG
	for {
		result, _, _ := GetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) <= 0 {
			return
		}
		TranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		DispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func trayMenu(window uintptr) uintptr {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return 0
	}
	defer destroyMenu.Call(menu)

	label, _ := syscall.UTF16PtrFromString("Exit BSS Visuals")
	ok, _, _ := appendMenu.Call(menu, 0, trayExitID, uintptr(unsafe.Pointer(label)))
	if ok == 0 {
		return 0
	}
	var cursor POINT
	getCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	SetForegroundWindow.Call(window)
	command, _, _ := trackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd,
		uintptr(cursor.X), uintptr(cursor.Y), 0, window, 0)
	// Сообщение завершает обработку меню после щелчка вне него.
	postMessage.Call(window, 0, 0, 0)
	return command
}
