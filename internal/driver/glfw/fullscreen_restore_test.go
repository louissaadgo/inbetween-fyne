//go:build !darwin && !wasm && !test_web_driver && !no_glfw && !mobile

package glfw

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fyne.io/fyne/v2/driver/desktop"
)

// A window maximized, then full screen, then out of it, goes back to where
// it goes back to when restored (its place and size before it was
// maximized), not to its maximized place and size un-maximized: an app
// maximizes it again, and restored it was the size of its screen, and
// kept so. On Windows (a window covering its screen) as elsewhere (GLFW's
// full screen).
func TestWindow_OutOfFullScreenWhereItGoesBack(t *testing.T) {
	for _, cover := range []bool{false, true} {
		name := "GLFW's full screen"
		if cover {
			name = "covering its screen (Windows)"
		}
		t.Run(name, func(t *testing.T) {
			was := coverFullScreen
			coverFullScreen = cover
			t.Cleanup(func() { coverFullScreen = was })
			m := standInMaximizer(t)
			w := newPlacedWindow(t, "Full screen")
			runOnMain(func() {
				w.SetPlacement(desktop.Placement{X: 30, Y: 40, Width: 420, Height: 310, Placed: true})
				w.Show()
			})
			normal := placeState{image.Rect(30, 40, 450, 350), [2]int{420, 310}}
			require.Equal(t, normal, placeSettled(w, normal))

			runOnMain(func() { // (maximized: a window manager's move and resize)
				m.maxed[w.viewport] = true
				w.viewport.SetPos(0, 0)
				w.viewport.SetSize(900, 700)
			})
			require.Equal(t, image.Rect(0, 0, 900, 700), placeSettled(w, placeState{image.Rect(0, 0, 900, 700), [2]int{900, 700}}).rect)

			runOnMain(func() {
				w.SetFullScreen(true)
				m.maxed[w.viewport] = false // (full screen isn't maximized)
			})
			var s image.Rectangle
			runOnMain(func() {
				mon := w.getMonitorForWindow()
				mode := mon.GetVideoMode()
				x, y := mon.GetPos()
				s = image.Rect(x, y, x+mode.Width, y+mode.Height)
			})
			full := placeSettled(w, placeState{rect: s})
			require.True(t, full.rect.Dx() >= s.Dx() && full.rect.Dy() >= s.Dy(), "full screen: %v (its screen %v)", full.rect, s)

			runOnMain(func() { w.SetFullScreen(false) })
			assert.Equal(t, normal, placeSettled(w, normal), "out of full screen")
			var p desktop.Placement
			runOnMain(func() { p, _ = w.Placement() })
			assert.Equal(t, desktop.Placement{X: 30, Y: 40, Width: 420, Height: 310, Placed: true}, p)
		})
	}
}
