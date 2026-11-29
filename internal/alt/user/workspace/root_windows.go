package workspace

import (
	"syscall"
	"unsafe"
)

var getFileAttributes = syscall.NewLazyDLL("kernel32.dll").NewProc("GetFileAttributesW")

func hasReparsePoint(path string) bool {
	pointer, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return true
	}
	attributes, _, _ := getFileAttributes.Call(uintptr(unsafe.Pointer(pointer)))
	return attributes != uintptr(0xFFFFFFFF) && attributes&0x400 != 0
}
