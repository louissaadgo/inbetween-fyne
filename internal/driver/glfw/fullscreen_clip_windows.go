//go:build !test_web_driver

package glfw

import (
	"image"
	"syscall"
	"unsafe"

	"fyne.io/fyne/v2"

	"github.com/go-gl/glfw/v3.4/glfw"
)

var (
	procCreateRectRgn = syscall.NewLazyDLL("gdi32.dll").NewProc("CreateRectRgn")
	procDeleteObject  = syscall.NewLazyDLL("gdi32.dll").NewProc("DeleteObject")
	procSetWindowRgn  = syscall.NewLazyDLL("user32.dll").NewProc("SetWindowRgn")
)

// clipTo cuts the window v to r (in its own pixels) with a window region,
// or takes its region away (on false): a covering window that reaches
// past its screen onto another (fullscreen_cover.go).
func clipTo(v *glfw.Window, on bool, r image.Rectangle) {
	hwnd := uintptr(unsafe.Pointer(v.GetWin32Window()))
	var rgn uintptr
	if on {
		rgn, _, _ = procCreateRectRgn.Call(uintptr(int32(r.Min.X)), uintptr(int32(r.Min.Y)), uintptr(int32(r.Max.X)), uintptr(int32(r.Max.Y)))
		if rgn == 0 {
			fyne.LogError("Full screen: no region to cut the window to its screen", nil)
			return
		}
	}
	if ok, _, err := procSetWindowRgn.Call(hwnd, rgn, 1); ok == 0 {
		fyne.LogError("Full screen: the window's region not set", err)
		if rgn != 0 {
			procDeleteObject.Call(rgn) // (the system owns it only once set)
		}
	}
}
