package mobile

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	fynecanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
)

// touchFocuses gives the keys to another object as a touch begins on it.
type touchFocuses struct {
	*fynecanvas.Rectangle
	c  fyne.Canvas
	to fyne.Focusable
}

func (t *touchFocuses) TouchDown(*mobile.TouchEvent)   { t.c.Focus(t.to) }
func (t *touchFocuses) TouchUp(*mobile.TouchEvent)     {}
func (t *touchFocuses) TouchCancel(*mobile.TouchEvent) {}

// A touch whose handler gives the keys to a field elsewhere leaves them
// there (Fyne took them back at once); a touch where nothing takes it
// still takes them.
func Test_canvas_FocusGivenAtATouchStays(t *testing.T) {
	c := newCanvas(fyne.CurrentDevice()).(*canvas)
	field := newFocusableEntry(c)
	tf := &touchFocuses{Rectangle: fynecanvas.NewRectangle(color.White), c: c, to: field}
	tf.SetMinSize(fyne.NewSize(30, 30))
	c.SetContent(container.NewVBox(tf, field))
	c.Resize(fyne.NewSize(100, 200))

	d.DoFromGoroutine(func() {
		c.tapDown(fyne.NewPos(10, 10), 0)
		assert.Equal(t, field, c.Focused(), "the touch gave the field the keys")
		assert.Equal(t, 0, field.unfocusedTimes)

		c.tapDown(fyne.NewPos(10, 190), 1)
		assert.Nil(t, c.Focused(), "a touch where nothing takes it takes them")
	}, true)
}
