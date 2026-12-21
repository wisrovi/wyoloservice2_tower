//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

type winPoint struct {
	X int32
	Y int32
}

// getLeftClickPos returns global screen pointer coordinates and left-button state without stealing focus.
func getLeftClickPos() (int, int, bool) {
	var pt winPoint
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if r == 0 {
		return 0, 0, false
	}
	st, _, _ := procGetAsyncKeyState.Call(0x01) // VK_LBUTTON
	return int(pt.X), int(pt.Y), (st & 0x8000) != 0
}
