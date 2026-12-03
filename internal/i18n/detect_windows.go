//go:build windows

package i18n

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32DLL             = windows.NewLazySystemDLL("kernel32.dll")
	procGetUserDefaultLocale = kernel32DLL.NewProc("GetUserDefaultLocaleName")
)

func detectSystemLocale() string {
	var buf [85]uint16
	r1, _, _ := procGetUserDefaultLocale.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if r1 == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:])
}
