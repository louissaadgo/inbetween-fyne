//go:build !wasm && !test_web_driver && !no_glfw && !mobile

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
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/internal/scale"
)

// (A window manager maximizes; there may be none where the tests run: a
// stand-in keeps whether each window is maximized, and when it was asked.)
type maximizer struct {
	maxed, iconified map[*glfw.Window]bool
	asked            []bool // the window shown, at each maximize asked
	wasA, wasI       func(v *glfw.Window) bool
	wasM, wasR       func(v *glfw.Window)
}

func standInMaximizer(t *testing.T) *maximizer {
	m := &maximizer{maxed: map[*glfw.Window]bool{}, iconified: map[*glfw.Window]bool{},
		wasA: isMaximized, wasI: isIconified, wasM: maximize, wasR: restore}
	maximize = func(v *glfw.Window) {
		m.asked = append(m.asked, v.GetAttrib(glfw.Visible) == glfw.True)
		m.maxed[v] = true
	}
	restore = func(v *glfw.Window) { m.maxed[v] = false }
	isMaximized = func(v *glfw.Window) bool { return m.maxed[v] }
	isIconified = func(v *glfw.Window) bool { return m.iconified[v] }
	t.Cleanup(func() { maximize, restore, isMaximized, isIconified = m.wasM, m.wasR, m.wasA, m.wasI })
	return m
}

func newPlacedWindow(t *testing.T, title string) *window {
	var w *window
	runOnMain(func() {
		w = d.CreateWindow(title).(*window)
		r := canvas.NewRectangle(color.White)
		r.SetMinSize(fyne.NewSize(100, 100))
		w.SetContent(r)
		w.Resize(fyne.NewSize(400, 300))
	})
	t.Cleanup(func() { runOnMain(w.Close) })
	return w
}

type placeState struct {
	rect    image.Rectangle
	laidOut [2]int
}

func placeNow(w *window) (st placeState) {
	runOnMain(func() {
		v := w.viewport
		x, y := v.GetPos()
		cw, ch := v.GetSize()
		st.rect = image.Rect(x, y, x+cw, y+ch)
		c := w.canvas
		st.laidOut = [2]int{scale.ToScreenCoordinate(c, c.Size().Width), scale.ToScreenCoordinate(c, c.Size().Height)}
	})
	return st
}

func placeSettled(w *window, want placeState) placeState {
	var st placeState
	for range 100 { // (the system's moves and resizes are told through the events polled)
		if st = placeNow(w); st == want {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	return st
}

// A window placed before it is first shown opens there, maximized before
// it shows (never seen at its size first), and tells where it is.
func TestWindow_OpensWherePlaced(t *testing.T) {
	m := standInMaximizer(t)
	w := newPlacedWindow(t, "Placed")

	asked := desktop.Placement{X: 70, Y: 80, Width: 500, Height: 360, Placed: true, Maximized: true}
	var before bool
	runOnMain(func() {
		w.SetPlacement(asked)
		_, before = w.Placement()
		w.Show()
	})
	assert.False(t, before, "no placement before it is shown")

	want := placeState{image.Rect(70, 80, 570, 440), [2]int{500, 360}}
	assert.Equal(t, want, placeSettled(w, want), "opened where asked, laid out at its size")
	assert.Equal(t, []bool{false}, m.asked, "maximized once, before it showed")

	var p desktop.Placement
	var ok bool
	runOnMain(func() { p, ok = w.Placement() })
	require.True(t, ok)
	assert.Equal(t, asked, p)
}

// A place on no screen (its screen unplugged since) has the window
// centered on its screen, at the size asked; a size of 0 keeps the
// window's.
func TestWindow_PlacedOnNoScreenIsCentered(t *testing.T) {
	standInMaximizer(t)
	w := newPlacedWindow(t, "Off every screen")
	runOnMain(func() {
		w.SetPlacement(desktop.Placement{X: 100000, Y: 100000, Width: 500, Height: 360, Placed: true})
		w.Show()
	})

	var s image.Rectangle
	runOnMain(func() {
		mon := w.getMonitorForWindow()
		mode := mon.GetVideoMode()
		require.NotNil(t, mode)
		x, y := mon.GetPos()
		s = image.Rect(x, y, x+mode.Width, y+mode.Height)
	})
	at := image.Pt(s.Min.X+(s.Dx()-500)/2, s.Min.Y+(s.Dy()-360)/2)
	want := placeState{image.Rectangle{at, at.Add(image.Pt(500, 360))}, [2]int{500, 360}}
	assert.Equal(t, want, placeSettled(w, want), "centered on its screen")

	w2 := newPlacedWindow(t, "Its own size")
	runOnMain(func() {
		w2.SetPlacement(desktop.Placement{X: 40, Y: 50, Placed: true})
		w2.Show()
	})
	var sz [2]int
	runOnMain(func() {
		sw, sh := w2.screenSize(fyne.NewSize(400, 300))
		sz = [2]int{sw, sh}
	})
	want2 := placeState{image.Rect(40, 50, 40+sz[0], 50+sz[1]), sz}
	assert.Equal(t, want2, placeSettled(w2, want2), "its own size, where asked")
}

// A maximized window's placement is where it goes back to: the place and
// size it had before it was maximized, kept as it moved and was resized.
// Placed again once shown, it goes there.
func TestWindow_PlacementIsWhereItGoesBackTo(t *testing.T) {
	m := standInMaximizer(t)
	w := newPlacedWindow(t, "Restored")
	runOnMain(func() {
		w.SetPlacement(desktop.Placement{X: 30, Y: 40, Width: 420, Height: 310, Placed: true})
		w.Show()
	})
	want := placeState{image.Rect(30, 40, 450, 350), [2]int{420, 310}}
	require.Equal(t, want, placeSettled(w, want))

	runOnMain(func() { w.viewport.SetPos(90, 100); w.viewport.SetSize(480, 330) }) // (moved and resized by hand)
	want = placeState{image.Rect(90, 100, 570, 430), [2]int{480, 330}}
	require.Equal(t, want, placeSettled(w, want))

	placed := func() (p desktop.Placement) {
		var ok bool
		runOnMain(func() { p, ok = w.Placement() })
		require.True(t, ok)
		return p
	}
	assert.Equal(t, desktop.Placement{X: 90, Y: 100, Width: 480, Height: 330, Placed: true}, placed(), "where it is")

	runOnMain(func() { // (maximized: a window manager's move and resize)
		m.maxed[w.viewport] = true
		w.viewport.SetPos(0, 0)
		w.viewport.SetSize(900, 700)
	})
	placeSettled(w, placeState{image.Rect(0, 0, 900, 700), [2]int{900, 700}})
	assert.Equal(t, desktop.Placement{X: 90, Y: 100, Width: 480, Height: 330, Placed: true, Maximized: true}, placed(),
		"maximized: where it goes back to")

	runOnMain(func() { // (minimized: not maximized, nor where it was, while down)
		m.iconified[w.viewport] = true
		m.maxed[w.viewport] = false
		w.viewport.SetPos(5, 5)
		w.viewport.SetSize(160, 120)
	})
	placeSettled(w, placeState{image.Rect(5, 5, 165, 125), [2]int{160, 120}})
	assert.Equal(t, desktop.Placement{X: 90, Y: 100, Width: 480, Height: 330, Placed: true, Maximized: true}, placed(),
		"minimized: maximized as it comes back")
	runOnMain(func() { // (back, maximized)
		m.iconified[w.viewport] = false
		m.maxed[w.viewport] = true
		w.viewport.SetPos(0, 0)
		w.viewport.SetSize(900, 700)
	})
	placeSettled(w, placeState{image.Rect(0, 0, 900, 700), [2]int{900, 700}})

	runOnMain(func() { // (placed again once shown: restored first)
		w.SetPlacement(desktop.Placement{X: 20, Y: 25, Width: 440, Height: 320, Placed: true})
	})
	want = placeState{image.Rect(20, 25, 460, 345), [2]int{440, 320}}
	assert.Equal(t, want, placeSettled(w, want), "placed again")
	assert.Equal(t, desktop.Placement{X: 20, Y: 25, Width: 440, Height: 320, Placed: true}, placed())
}

// The content's least size changed, still within the window: the window
// isn't asked for the size it has (a window manager took that, asked of a
// maximized window, for the size it goes back to when restored). Grown
// past it, the window is asked to grow, as ever.
func TestWindow_NeverAskedTheSizeItHas(t *testing.T) {
	w := newPlacedWindow(t, "Asked")
	var r *canvas.Rectangle
	runOnMain(func() {
		r = w.canvas.Content().(*canvas.Rectangle)
		w.Show()
	})
	var sz [2]int
	runOnMain(func() {
		sw, sh := w.screenSize(fyne.NewSize(400, 300))
		sz = [2]int{sw, sh}
	})
	placeSettled(w, placeState{image.Rect(0, 0, sz[0], sz[1]), sz})

	var asks [][2]int
	was := askSize
	askSize = func(v *glfw.Window, width, height int) {
		asks = append(asks, [2]int{width, height})
		was(v, width, height)
	}
	t.Cleanup(func() { askSize = was })

	runOnMain(func() {
		r.SetMinSize(fyne.NewSize(150, 120))
		r.Refresh()
		w.RunWithContext(func() { d.repaintWindow(w) }) // (a frame: its least size looked at)
	})
	time.Sleep(200 * time.Millisecond) // (the loop's ticks)
	var n int
	runOnMain(func() { n = len(asks) })
	assert.Zero(t, n, "least size changed within the window: asked %v", asks)

	runOnMain(func() {
		r.SetMinSize(fyne.NewSize(600, 450))
		r.Refresh()
		w.RunWithContext(func() { d.repaintWindow(w) }) // (a frame: its least size looked at)
	})
	time.Sleep(200 * time.Millisecond)
	runOnMain(func() { n = len(asks) })
	assert.NotZero(t, n, "grown past the window: never asked to grow")
}
