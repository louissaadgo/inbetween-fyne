//go:build !darwin && !wasm && !test_web_driver && !no_glfw && !mobile

package glfw

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/go-gl/glfw/v3.4/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/internal/scale"
)

// Windows' full screen is a window 2 pixels bigger than its screen, past an
// edge no other screen is beyond (fullscreen_cover.go).
func TestCoverRect(t *testing.T) {
	s := image.Rect(0, 0, 1920, 1080)
	for _, c := range []struct {
		name   string
		others []image.Rectangle
		want   image.Rectangle
		clip   bool
	}{
		{"one screen: past the bottom", nil, image.Rect(0, 0, 1920, 1082), false},
		{"a screen to the right", []image.Rectangle{image.Rect(1920, 0, 3840, 1080)}, image.Rect(0, 0, 1920, 1082), false},
		{"a smaller one under part of it", []image.Rectangle{image.Rect(1000, 1080, 2280, 1800)}, image.Rect(0, 0, 1922, 1080), false},
		{"below and right", []image.Rectangle{image.Rect(0, 1080, 1920, 2160), image.Rect(1920, 0, 3840, 1080)}, image.Rect(0, -2, 1920, 1080), false},
		{"below, right and above", []image.Rectangle{image.Rect(0, 1080, 1920, 2160), image.Rect(1920, -500, 3840, 700), image.Rect(-300, -1080, 1620, 0)}, image.Rect(-2, 0, 1920, 1080), false},
		{"one on every side: cut to it", []image.Rectangle{image.Rect(0, 1080, 1920, 2160), image.Rect(1920, 0, 3840, 1080), image.Rect(0, -1080, 1920, 0), image.Rect(-1920, 0, 0, 1080)}, image.Rect(0, 0, 1920, 1082), true},
		{"touching at a corner only", []image.Rectangle{image.Rect(1920, 1080, 3840, 2160)}, image.Rect(0, 0, 1920, 1082), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, clip := coverRect(s, c.others)
			assert.Equal(t, c.want, r)
			assert.Equal(t, c.clip, clip)
			assert.True(t, s.In(r) && r != s, "covers the screen and is bigger than it")
			for _, o := range c.others {
				if !clip {
					assert.False(t, r.Overlaps(o), "reaches onto another screen: %v", o)
				}
			}
		})
	}
}

// Full screen made as on Windows (on X11 here): the window covers its
// screen and 2 pixels past it, frameless and on top, the app laid out at
// its size; out of it, the window is back as it was. Moved by the system
// as its scale changes, it covers its screen again.
func TestWindow_FullScreenCoversItsScreen(t *testing.T) {
	was := coverFullScreen
	coverFullScreen = true
	t.Cleanup(func() { coverFullScreen = was })

	w := createWindowWithResizeCallback("Cover")
	r := canvas.NewRectangle(color.White)
	r.SetMinSize(fyne.NewSize(100, 100))
	w.SetContent(r)
	w.Resize(fyne.NewSize(400, 300))
	runOnMain(w.window.Show)
	repaintWindow(w)

	var before image.Rectangle
	var want image.Rectangle
	runOnMain(func() {
		v := w.window.viewport
		x, y := v.GetPos()
		cw, ch := v.GetSize()
		before = image.Rect(x, y, x+cw, y+ch)
		s := screenRect(w.window.getMonitorForWindow())
		var others []image.Rectangle
		for _, m := range glfw.GetMonitors() {
			if o := screenRect(m); o != s {
				others = append(others, o)
			}
		}
		want, _ = coverRect(s, others)
	})
	require.False(t, want.Empty())

	type state struct {
		rect                image.Rectangle
		decorated, floating int
		covering            bool
		laidOut             [2]int
	}
	now := func() (st state) {
		runOnMain(func() {
			v := w.window.viewport
			x, y := v.GetPos()
			cw, ch := v.GetSize()
			st.rect = image.Rect(x, y, x+cw, y+ch)
			st.decorated = v.GetAttrib(glfw.Decorated)
			st.floating = v.GetAttrib(glfw.Floating)
			st.covering = w.window.covering
			c := w.window.canvas
			st.laidOut = [2]int{scale.ToScreenCoordinate(c, c.Size().Width), scale.ToScreenCoordinate(c, c.Size().Height)}
		})
		return st
	}
	settled := func(want state) state {
		var st state
		for range 100 { // (the system's resize is told through the events polled)
			if st = now(); st == want {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		return st
	}

	runOnMain(func() { w.window.SetFullScreen(true) }) // (GLFW on the main thread)
	full := state{want, glfw.False, glfw.True, true, [2]int{want.Dx(), want.Dy()}}
	assert.Equal(t, full, settled(full), "full screen")

	runOnMain(func() { w.window.SetFullScreen(false) }) // (GLFW on the main thread)
	out := state{before, glfw.True, glfw.False, false, [2]int{before.Dx(), before.Dy()}}
	assert.Equal(t, out, settled(out), "out of full screen")

	runOnMain(func() { w.window.SetFullScreen(true) }) // (GLFW on the main thread)
	assert.Equal(t, full, settled(full), "full screen again")
	runOnMain(func() {
		w.window.viewport.SetMonitor(nil, 50, 60, 700, 500, 0) // (Windows sizes a window for its new scale)
		w.window.RescaleContext()
	})
	assert.Equal(t, full, settled(full), "full screen, its scale changed")
	runOnMain(func() { w.window.SetFullScreen(false) }) // (GLFW on the main thread)
}
