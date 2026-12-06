//go:build !wasm && !test_web_driver && !no_glfw && !mobile

package glfw

import (
	"image/color"
	"testing"

	"github.com/go-gl/glfw/v3.4/glfw"
	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
)

// dragBox takes the keys and drags (a text field's selection).
type dragBox struct {
	focusable
}

func (f *dragBox) Dragged(*fyne.DragEvent)       {}
func (f *dragBox) DragEnd()                      {}
func (f *dragBox) MouseDown(*desktop.MouseEvent) {}
func (f *dragBox) MouseUp(*desktop.MouseEvent)   {}

// pressFocuses gives the keys to another object as it is pressed (a press
// that opens a field for typing).
type pressFocuses struct {
	*canvas.Rectangle
	to fyne.Focusable
}

func (p *pressFocuses) MouseDown(*desktop.MouseEvent) { d.CanvasForObject(p).Focus(p.to) }
func (p *pressFocuses) MouseUp(*desktop.MouseEvent)   {}

// A selection dragged out of the focused box and let go beside it leaves
// the box with the keys: Fyne took them at the release.
func TestWindow_ReleaseBesideTheFocusedBoxKeepsItsFocus(t *testing.T) {
	w := createWindow("Test")
	box := &dragBox{}
	box.SetMinSize(fyne.NewSize(40, 20))
	plain := canvas.NewRectangle(color.Black)
	plain.SetMinSize(fyne.NewSize(40, 40))
	w.SetContent(container.NewVBox(box, plain))
	repaintWindow(w)

	runOnMain(func() {
		c := w.window.canvas
		c.Focus(box)
		w.moveMouse(10, 10)
		w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
		w.moveMouse(15, 10)
		w.moveMouse(15, 45) // (over plain)
		w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
		assert.Equal(t, box, c.Focused(), "let go over another object: the box keeps the keys")
		assert.Equal(t, 0, box.unfocusedTimes)

		w.moveMouse(15, 45)
		w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
		assert.Nil(t, c.Focused(), "a press on another object takes them, as ever")
		w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
	})
}

// A press whose handler gives the keys to an object elsewhere leaves them
// there (Fyne took them back at once: they went where they were given and
// left), even to the object that had them already.
func TestWindow_FocusGivenAtAPressStays(t *testing.T) {
	w := createWindow("Test")
	box := &focusable{id: "box"}
	box.SetMinSize(fyne.NewSize(20, 20))
	p := &pressFocuses{Rectangle: canvas.NewRectangle(color.White), to: box}
	p.SetMinSize(fyne.NewSize(20, 20))
	w.SetContent(container.NewVBox(p, box))
	repaintWindow(w)

	runOnMain(func() {
		c := w.window.canvas
		for _, had := range []string{"none", "the box"} {
			w.moveMouse(10, 10)
			w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
			assert.Equal(t, box, c.Focused(), "the keys before: %s; the press gave them to the box", had)
			w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
			assert.Equal(t, box, c.Focused(), "the keys before: %s; still the box's after the release", had)
		}
		assert.Equal(t, 0, box.unfocusedTimes)
	})
}
