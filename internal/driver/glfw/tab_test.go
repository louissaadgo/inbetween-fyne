//go:build !wasm && !test_web_driver && !no_glfw && !mobile

package glfw

import (
	"testing"

	"github.com/go-gl/glfw/v3.4/glfw"
	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// Tab with nothing focused focuses the first box, as by default; kept by
// the canvas (SetTabStartsFocus(false)) it is a typed key of the canvas's,
// its repeats too, and with a box focused it moves the focus on as ever.
func TestWindow_TabWithNothingFocusedKeptByTheCanvas(t *testing.T) {
	w := createWindow("Test")
	box1, box2 := &focusable{id: "1"}, &focusable{id: "2"}
	box1.SetMinSize(fyne.NewSize(20, 20))
	box2.SetMinSize(fyne.NewSize(20, 20))
	w.SetContent(container.NewHBox(box1, box2))
	repaintWindow(w)

	var typed []fyne.KeyName
	runOnMain(func() {
		c := w.window.canvas
		c.SetOnTypedKey(func(e *fyne.KeyEvent) { typed = append(typed, e.Name) })
		tab := func(a glfw.Action, m glfw.ModifierKey) { w.window.keyPressed(w.viewport, glfw.KeyTab, 0, a, m) }

		tab(glfw.Press, 0)
		assert.Equal(t, box1, c.Focused(), "by default: the first box focused")
		assert.Empty(t, typed)
		c.Unfocus()

		c.SetTabStartsFocus(false)
		tab(glfw.Press, 0)
		tab(glfw.Repeat, 0)
		tab(glfw.Press, glfw.ModShift)
		assert.Nil(t, c.Focused(), "kept: nothing focused")
		assert.Equal(t, []fyne.KeyName{fyne.KeyTab, fyne.KeyTab, fyne.KeyTab}, typed, "kept: the canvas's typed keys, its repeat and Shift+Tab too")

		c.Focus(box1)
		tab(glfw.Press, 0)
		assert.Equal(t, box2, c.Focused(), "a box focused: Tab moves the focus on")
		assert.Len(t, typed, 3)
	})
}
