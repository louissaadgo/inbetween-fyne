//go:build !darwin && !wasm && !test_web_driver

package glfw

import (
	"image"
	"runtime"

	"github.com/go-gl/glfw/v3.4/glfw"
)

// On Windows, full screen is a window without a frame that covers its
// screen and reaches 2 pixels past one of the screen's edges, not GLFW's
// full screen.
//
// GLFW's full screen there is a frameless window, always on top, exactly
// the size of its screen. The graphics driver takes a window like that
// for a game's exclusive full screen and shows its frames on the screen
// itself, past the desktop's compositor. Each time another window takes
// the focus (a click on a second screen), the driver hands the screen
// back to the compositor and takes it again when the window is clicked:
// the screen flashed black each time, and the compositor showed the
// frame from before the last one until the app drew again. A window a
// little bigger than its screen is never taken for that, and is drawn
// like any other window. Godot's full screen on Windows is made the same
// way.
//
// The 2 pixels go past the bottom edge, else the right, the top or the
// left: an edge with no other screen beyond it, so they show nowhere.
// The app is laid out at the window's size, and those 2 pixels of it are
// off the screen. With another screen beyond every edge, the window is
// cut to its screen (a window region, clipTo).
//
// Elsewhere GLFW's full screen is kept: X11 and Wayland ask the window
// manager for it.
var coverFullScreen = runtime.GOOS == "windows"

// coverPast is how far past its screen a covering window reaches.
const coverPast = 2

// coverRect is the rectangle of a window covering the screen s (the other
// screens' rectangles in others), coverPast pixels past the bottom edge,
// else the right, the top or the left, whichever has no other screen
// beyond it. With none free it goes past the bottom and clip is true: the
// window must be cut to s.
func coverRect(s image.Rectangle, others []image.Rectangle) (r image.Rectangle, clip bool) {
	ways := []struct{ grown, beyond image.Rectangle }{
		{image.Rect(s.Min.X, s.Min.Y, s.Max.X, s.Max.Y+coverPast), image.Rect(s.Min.X, s.Max.Y, s.Max.X, s.Max.Y+coverPast)},
		{image.Rect(s.Min.X, s.Min.Y, s.Max.X+coverPast, s.Max.Y), image.Rect(s.Max.X, s.Min.Y, s.Max.X+coverPast, s.Max.Y)},
		{image.Rect(s.Min.X, s.Min.Y-coverPast, s.Max.X, s.Max.Y), image.Rect(s.Min.X, s.Min.Y-coverPast, s.Max.X, s.Min.Y)},
		{image.Rect(s.Min.X-coverPast, s.Min.Y, s.Max.X, s.Max.Y), image.Rect(s.Min.X-coverPast, s.Min.Y, s.Min.X, s.Max.Y)},
	}
next:
	for _, way := range ways {
		for _, o := range others {
			if o.Overlaps(way.beyond) {
				continue next
			}
		}
		return way.grown, false
	}
	return ways[0].grown, true
}

// screenRect is the screen m's rectangle in pixels of the desktop; empty
// when it has no video mode (unplugged).
func screenRect(m *monitor) image.Rectangle {
	mode := m.GetVideoMode()
	if mode == nil {
		return image.Rectangle{}
	}
	x, y := m.GetPos()
	return image.Rect(x, y, x+mode.Width, y+mode.Height)
}

// cover makes the window cover the screen m (coverRect), frameless and
// always on top as GLFW's full screen is. A maximized window is restored
// first: Windows would put it back at its screen's work area. Again on a
// covering window, it covers m as the screens now are.
func (w *window) cover(m *monitor) {
	s := screenRect(m)
	if s.Empty() {
		return
	}
	var others []image.Rectangle
	for _, o := range glfw.GetMonitors() {
		if r := screenRect(o); !r.Empty() && r != s {
			others = append(others, r)
		}
	}
	r, clip := coverRect(s, others)

	v := w.viewport
	if v.GetAttrib(glfw.Maximized) == glfw.True {
		v.Restore()
	}
	if !w.covering {
		v.SetAttrib(glfw.Decorated, glfw.False)
		v.SetAttrib(glfw.Floating, glfw.True)
		w.covering = true
	}
	v.SetMonitor(nil, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0)
	if clip || w.coverClipped {
		clipTo(v, clip, s.Sub(r.Min))
		w.coverClipped = clip
	}
	w.layoutAtGivenSize(r.Dx(), r.Dy()) // (X11 tells of the size later)
}

// uncover gives a covering window its frame back and lets other windows
// over it again (its place and size are the caller's).
func (w *window) uncover() {
	if !w.covering {
		return
	}
	w.covering = false
	v := w.viewport
	if w.coverClipped {
		clipTo(v, false, image.Rectangle{})
		w.coverClipped = false
	}
	v.SetAttrib(glfw.Floating, glfwBool(w.onTop))
	v.SetAttrib(glfw.Decorated, glfwBool(w.decorate))
}

func glfwBool(b bool) int {
	if b {
		return glfw.True
	}
	return glfw.False
}
