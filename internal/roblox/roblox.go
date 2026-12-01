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

// Find ищет видимое окно, принадлежащее процессу Roblox.
func Find() uintptr {
	pids := playerPIDs()
	if len(pids) == 0 {
		return 0
	}

	fg, _, _ := winapi.GetForegroundWindow.Call()
	fgRoot, _, _ := winapi.GetAncestor.Call(fg, winapi.GA_ROOT)
	var found uintptr
	var bestRank int
	var bestArea int64

	callback := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		if _, ok := pids[PID(hwnd)]; !ok {
			return 1
		}
		if visible, _, _ := winapi.IsWindowVisible.Call(hwnd); visible == 0 {
			return 1
		}

		rect, ok := ClientRect(hwnd)
		if !ok || rect.W <= 0 || rect.H <= 0 {
			return 1
		}

		var class [64]uint16
		n, _, _ := winapi.GetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
		rank := 0
		if n > 0 && strings.EqualFold(syscall.UTF16ToString(class[:n]), "Roblox") {
			rank = 2
		} else {
			var title [256]uint16
			n, _, _ = winapi.GetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
			if n == 0 || !strings.EqualFold(syscall.UTF16ToString(title[:n]), "Roblox") {
				return 1
			}
			rank = 1
		}
		if hwnd == fg || hwnd == fgRoot {
			rank += 2
		}
		area := int64(rect.W) * int64(rect.H)
		if rank > bestRank || (rank == bestRank && area > bestArea) {
			found, bestRank, bestArea = hwnd, rank, area
		}
		return 1
	})

	winapi.EnumWindows.Call(callback, 0)
	return found
}

func playerPIDs() map[uint32]struct{} {
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(snapshot)

	pids := make(map[uint32]struct{})
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err := syscall.Process32First(snapshot, &entry); err == nil; err = syscall.Process32Next(snapshot, &entry) {
		switch strings.ToLower(syscall.UTF16ToString(entry.ExeFile[:])) {
		case "robloxplayerbeta.exe", "windows10universal.exe":
			pids[entry.ProcessID] = struct{}{}
		}
	}
	return pids
}

// Focus пытается вернуть фокус без изменения режима окна.
func Focus(hwnd uintptr) bool {
	winapi.SetForegroundWindow.Call(hwnd)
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
	if ok, _, _ := winapi.ClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt))); ok == 0 {
		return Rect{}, false
	}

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
