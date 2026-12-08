//go:build !wasm && !test_web_driver && !no_glfw && !mobile

package glfw

import (
	"image/color"
	"testing"
	"time"

	"github.com/go-gl/glfw/v3.4/glfw"
	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/internal/scale"
)

// A window the system won't give the size Fyne asks for (a window manager
// keeping it maximized or tiled, Windows cutting it to its screen) is laid
// out at the size it has, for content bigger than it swapped in, a resize
// asked for and a new scale: Fyne laid it out at the size it asked for,
// drawn from the window's corner and the pointer read by it, so clicks
// landed on what was drawn above or below.
func TestWindow_LayoutTakesTheSizeTheSystemGives(t *testing.T) {
	w := createWindow("Test")
	small := canvas.NewRectangle(color.White)
	small.SetMinSize(fyne.NewSize(100, 100))
	w.SetContent(small)
	w.Resize(fyne.NewSize(200, 150))
	runOnMain(w.window.Show)

	var given [2]int
	runOnMain(func() { given[0], given[1] = w.viewport.GetSize() })
	was := windowSize
	windowSize = func(*glfw.Window) (int, int) { return given[0], given[1] } // (every size refused)
	t.Cleanup(func() { windowSize = was })
	laidOut := func() (px [2]int) {
		runOnMain(func() {
			c := w.window.canvas
			px = [2]int{scale.ToScreenCoordinate(c, c.Size().Width), scale.ToScreenCoordinate(c, c.Size().Height)}
		})
		return px
	}

	big := canvas.NewRectangle(color.Black)
	big.SetMinSize(fyne.NewSize(400, 300))
	w.SetContent(big)
	assert.Equal(t, given, laidOut(), "content bigger than the window swapped in")

	w.Resize(fyne.NewSize(500, 400))
	assert.Equal(t, given, laidOut(), "a resize asked for")

	var before float32
	runOnMain(func() { before = w.window.canvas.Scale() })
	t.Setenv("FYNE_SCALE", "2")
	runOnMain(func() { w.window.scaled(w.viewport, 2, 2) })
	runOnMain(func() {
		assert.InDelta(t, before*2, w.window.canvas.Scale(), 0.11, "the system telling of a new scale: the UI takes it")
	})
	assert.Equal(t, given, laidOut(), "the scale changed, the window's size not")
}

// A window the system made another size than asked, untold (Windows cuts
// a window bigger than its screen down as it is made, before Fyne hears of
// resizes), is laid out at that size as it shows, and as it shows again.
func TestWindow_ShownAtTheSizeTheSystemMadeIt(t *testing.T) {
	var w *safeWindow
	runOnMain(func() { w = &safeWindow{window: d.CreateWindow("Test").(*window)} }) // (made as it first shows)
	r := canvas.NewRectangle(color.White)
	r.SetMinSize(fyne.NewSize(50, 50))
	w.SetContent(r) // (the window made at its content's size)

	cut := [2]int{240, 160}
	was := windowSize
	windowSize = func(*glfw.Window) (int, int) { return cut[0], cut[1] }
	t.Cleanup(func() { windowSize = was })
	shown := func() (px [2]int) { // (the layout as Show leaves it, before a frame)
		runOnMain(func() {
			w.window.Show()
			c := w.window.canvas
			px = [2]int{scale.ToScreenCoordinate(c, c.Size().Width), scale.ToScreenCoordinate(c, c.Size().Height)}
		})
		return px
	}

	assert.Equal(t, cut, shown(), "shown")

	runOnMain(w.window.Hide)
	cut = [2]int{200, 120}
	assert.Equal(t, cut, shown(), "shown again")
}

// Content whose least size grows past the window (an app's panel dragged
// taller than the window has room for) is laid out at the window's size in
// the frame drawn, and stays so where the window can't grow: Fyne sized
// the canvas to the content, drew it from the window's bottom left and
// read the pointer from its top, so the top was cut off and every click
// landed that much above what it showed; full screen, where the window
// isn't asked to grow, it stayed so. A window that can grow still does.
func TestWindow_ContentGrownPastTheWindowIsLaidOutAtItsSize(t *testing.T) {
	w := createWindow("Test")
	r := canvas.NewRectangle(color.White)
	r.SetMinSize(fyne.NewSize(100, 100))
	w.SetContent(r)
	w.Resize(fyne.NewSize(200, 150))
	runOnMain(w.window.Show)
	repaintWindow(w)

	var given [2]int
	runOnMain(func() { given[0], given[1] = w.viewport.GetSize() })
	was := windowSize
	windowSize = func(*glfw.Window) (int, int) { return given[0], given[1] } // (the window can't grow: full screen, maximized, tiled)
	t.Cleanup(func() {
		windowSize = was
		runOnMain(func() { w.window.fullScreen = false })
	})
	laidOut := func() (px [2]int) {
		c := w.window.canvas
		return [2]int{scale.ToScreenCoordinate(c, c.Size().Width), scale.ToScreenCoordinate(c, c.Size().Height)}
	}
	grown := func(min fyne.Size) (drawn [2]int) { // (its least size grown, and the frame after)
		runOnMain(func() {
			r.SetMinSize(min)
			r.Refresh()
			w.RunWithContext(func() { d.repaintWindow(w.window) })
			drawn = laidOut()
		})
		return drawn
	}

	assert.Equal(t, given, grown(fyne.NewSize(400, 300)), "the frame drawn as the content outgrew the window")

	runOnMain(func() { w.window.fullScreen = true })
	assert.Equal(t, given, grown(fyne.NewSize(500, 400)), "full screen: the frame drawn")
	time.Sleep(150 * time.Millisecond) // (the loop's ticks)
	var after [2]int
	runOnMain(func() { after = laidOut() })
	assert.Equal(t, given, after, "full screen: frames after")

	runOnMain(func() {
		w.window.fullScreen = false
		windowSize = was // (the system gives the size asked)
		r.SetMinSize(fyne.NewSize(450, 350))
		r.Refresh()
	})
	var fits fyne.Size // (the content and the window's padding)
	runOnMain(func() { fits = w.window.canvas.MinSize() })
	waitForCanvasSize(t, w, fits, false)
}
