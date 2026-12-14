//go:build !wasm && !test_web_driver

package glfw

import (
	"image"

	"github.com/go-gl/glfw/v3.4/glfw"

	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/internal/async"
	"fyne.io/fyne/v2/internal/build"
)

// A window's placement (desktop.PlacedWindow): where it is when it is
// neither maximized, full screen nor minimized, kept as it moves and is
// resized, and whether it is maximized; one asked for before the window is
// shown is where it opens.
//
// GLFW maximizes a window not shown yet as it will show: on Windows it is
// sized to its screen's work area and marked maximized, on X11 and Wayland
// the window manager is told it is maximized as it maps it, on macOS it is
// zoomed. Its own place and size stay what it goes back to when restored.
// A window maximized once shown was seen at its own size first, then grew.

var _ desktop.PlacedWindow = (*window)(nil)

// maximize maximizes v (tests see it asked).
var maximize = func(v *glfw.Window) { v.Maximize() }

// restore takes v out of maximized (tests stand in for a window manager).
var restore = func(v *glfw.Window) { v.Restore() }

// isMaximized reports whether v is maximized (tests stand in for a window
// manager).
var isMaximized = func(v *glfw.Window) bool { return v.GetAttrib(glfw.Maximized) == glfw.True }

// isIconified reports whether v is minimized (tests stand in for a window
// manager).
var isIconified = func(v *glfw.Window) bool { return v.GetAttrib(glfw.Iconified) == glfw.True }

// Placement implements desktop.PlacedWindow.
func (w *window) Placement() (p desktop.Placement, ok bool) {
	async.EnsureMain(func() {
		v := w.view()
		if v == nil || !w.normalKept {
			return
		}
		p = w.normal
		p.Placed = !build.IsWayland
		maxed := isMaximized(v)
		if isIconified(v) {
			maxed = w.maxKept // (minimized it isn't maximized: it was, when it is again as it comes back)
		}
		p.Maximized = !w.fullScreen && maxed
		ok = true
	})
	return p, ok
}

// SetPlacement implements desktop.PlacedWindow.
func (w *window) SetPlacement(p desktop.Placement) {
	async.EnsureMain(func() {
		if w.view() == nil {
			w.askedPlace = &p // (placed as it is made, before it shows: placeBeforeShow)
			return
		}
		w.place(p)
	})
}

// placeBeforeShow puts the window, made and about to show for the first
// time, where SetPlacement asked before it was made.
func (w *window) placeBeforeShow() {
	if p := w.askedPlace; p != nil {
		w.askedPlace = nil
		w.place(*p)
	}
}

// place puts the window at p (SetPlacement).
func (w *window) place(p desktop.Placement) {
	v := w.view()
	if w.visible && isMaximized(v) {
		restore(v) // (moved and sized as itself, then maximized again if asked)
	}
	placed := p.Placed && !build.IsWayland
	center := false
	if placed && !onAScreen(image.Rect(p.X, p.Y, p.X+max(p.Width, 1), p.Y+max(p.Height, 1))) {
		placed, center = false, true // (its screen unplugged since)
	}
	if placed {
		v.SetPos(p.X, p.Y) // (first: a screen of another scale rescales the window as it gets there)
		w.xpos, w.ypos = p.X, p.Y
	}
	if p.Width > 0 && p.Height > 0 {
		v.SetSize(p.Width, p.Height)
		w.width, w.height = p.Width, p.Height
		w.shouldWidth, w.shouldHeight = p.Width, p.Height
		w.requestedWidth, w.requestedHeight = p.Width, p.Height
	}
	if center {
		w.doCenterOnScreen()
	}

	// (kept as asked: a window manager tells of the place and size it
	// gives later, as the window maps)
	n := desktop.Placement{X: p.X, Y: p.Y, Width: p.Width, Height: p.Height}
	if !placed && !build.IsWayland {
		n.X, n.Y = v.GetPos()
	}
	if p.Width <= 0 || p.Height <= 0 {
		n.Width, n.Height = windowSize(v)
	}
	w.normal, w.normalKept = n, true

	w.maxKept = p.Maximized
	if p.Maximized {
		maximize(v)
	}
}

// keepNormal keeps where the window is and its size, when it is neither
// maximized, full screen nor minimized: what Placement tells, and where a
// maximized window goes back to. Whether it is maximized is kept too, for
// a window minimized since.
func (w *window) keepNormal() {
	v := w.view()
	if v == nil || w.fullScreen || w.covering || isIconified(v) {
		return
	}
	if w.maxKept = isMaximized(v); w.maxKept {
		return
	}
	if !build.IsWayland { // (a Wayland window doesn't know where it is)
		w.normal.X, w.normal.Y = v.GetPos()
	}
	w.normal.Width, w.normal.Height = windowSize(v)
	w.normalKept = true
}

// onAScreen reports whether the middle of r (screen coordinates) is on one
// of the screens.
func onAScreen(r image.Rectangle) bool {
	mid := image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
	for _, m := range glfw.GetMonitors() {
		mode := m.GetVideoMode()
		if mode == nil {
			continue // (unplugged)
		}
		x, y := m.GetPos()
		if mid.In(image.Rect(x, y, x+mode.Width, y+mode.Height)) {
			return true
		}
	}
	return false
}
