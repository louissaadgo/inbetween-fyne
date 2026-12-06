//go:build !wasm && !test_web_driver && !no_glfw && !mobile

package glfw

import (
	"testing"

	"github.com/go-gl/glfw/v3.4/glfw"
	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
)

// keyBox is a box that takes the keys, its key-ups noted.
type keyBox struct {
	focusable
	downs, ups []fyne.KeyName
}

func (k *keyBox) KeyDown(e *fyne.KeyEvent) { k.downs = append(k.downs, e.Name) }
func (k *keyBox) KeyUp(e *fyne.KeyEvent)   { k.ups = append(k.ups, e.Name) }

type watched struct {
	name fyne.KeyName
	down bool
}

// A key pressed with nothing focused and let go while a box has the keys
// goes up in the box, and the window's OnKeyUp doesn't hear it, as ever:
// the watcher hears both, each once, a held key's repeats not at all.
func TestWindow_KeyWatchHearsEveryKeyWhereverItGoes(t *testing.T) {
	w := createWindow("Test")
	box := &keyBox{}
	box.SetMinSize(fyne.NewSize(20, 20))
	w.SetContent(container.NewHBox(box))
	repaintWindow(w)

	var seen []watched
	var downs, ups []fyne.KeyName
	runOnMain(func() {
		c := w.window.canvas
		c.SetOnKeyDown(func(e *fyne.KeyEvent) { downs = append(downs, e.Name) })
		c.SetOnKeyUp(func(e *fyne.KeyEvent) { ups = append(ups, e.Name) })
		c.SetOnKeyWatch(func(e *fyne.KeyEvent, down bool) {
			seen = append(seen, watched{e.Name, down})
			e.Name = "changed" // (the watcher's own event)
		})

		w.window.keyPressed(w.viewport, glfw.KeyLeftShift, 0, glfw.Press, 0)
		w.window.keyPressed(w.viewport, glfw.KeyLeftShift, 0, glfw.Repeat, glfw.ModShift)
		c.Focus(box)
		w.window.keyPressed(w.viewport, glfw.KeyA, 0, glfw.Press, glfw.ModShift)
		w.window.keyPressed(w.viewport, glfw.KeyLeftShift, 0, glfw.Release, glfw.ModShift)
		w.window.keyPressed(w.viewport, glfw.KeyA, 0, glfw.Release, 0)
	})

	assert.Equal(t, []watched{
		{desktop.KeyShiftLeft, true}, {fyne.KeyA, true}, {desktop.KeyShiftLeft, false}, {fyne.KeyA, false},
	}, seen, "the watcher: every key down and up, the repeat not")
	assert.Equal(t, []fyne.KeyName{desktop.KeyShiftLeft}, downs, "the window's OnKeyDown: Shift, nothing focused then")
	assert.Empty(t, ups, "the window's OnKeyUp: nothing, the box had the keys")
	assert.Equal(t, []fyne.KeyName{fyne.KeyA}, box.downs, "the box's key downs")
	assert.Equal(t, []fyne.KeyName{desktop.KeyShiftLeft, fyne.KeyA}, box.ups, "the box's key-ups, unchanged by the watcher")
}
