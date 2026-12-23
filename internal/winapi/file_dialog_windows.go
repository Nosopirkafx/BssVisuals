//go:build windows

package winapi

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var commonDialog = syscall.NewLazyDLL("comdlg32.dll")

// OPENFILENAMEW для выбора одного локального изображения. Флаг NOCHANGEDIR
// сохраняет рабочий каталог приложения.
type openFileName struct {
	Size                         uint32
	Owner, Instance              uintptr
	Filter, CustomFilter         *uint16
	MaxCustomFilter, FilterIndex uint32
	File                         *uint16
	MaxFile                      uint32
	FileTitle                    *uint16
	MaxFileTitle                 uint32
	InitialDir, Title            *uint16
	Flags                        uint32
	FileOffset, FileExtension    uint16
	DefaultExtension             *uint16
	CustomData, Hook             uintptr
	Template                     *uint16
	Reserved                     uintptr
	ReservedValue, FlagsEx       uint32
}

func ChooseImageFile(owner uintptr) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	filter := append(syscall.StringToUTF16("Images (*.png;*.jpg;*.jpeg;*.webp;*.gif)"), syscall.StringToUTF16("*.png;*.jpg;*.jpeg;*.webp;*.gif")...)
	filter = append(filter, 0)
	file := make([]uint16, 32768)
	request := openFileName{Owner: owner, Filter: &filter[0], FilterIndex: 1, File: &file[0], MaxFile: uint32(len(file)),
		Flags: 0x80000 | 0x1000 | 0x800 | 0x8}
	request.Size = uint32(unsafe.Sizeof(request))
	result, _, _ := commonDialog.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&request)))
	if result != 0 {
		return syscall.UTF16ToString(file), nil
	}
	if code, _, _ := commonDialog.NewProc("CommDlgExtendedError").Call(); code != 0 {
		return "", fmt.Errorf("Could not open image picker (%x)", code)
	}
	return "", nil
}
