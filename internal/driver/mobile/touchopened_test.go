package mobile

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	fynecanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"
)

// touchSpot is content a touch begins on: it hears the touch's end.
type touchSpot struct {
	*fynecanvas.Rectangle
	ups int
}

func (t *touchSpot) TouchDown(*mobile.TouchEvent)   {}
func (t *touchSpot) TouchUp(*mobile.TouchEvent)     { t.ups++ }
func (t *touchSpot) TouchCancel(*mobile.TouchEvent) {}

// lift ends touch id at pos as the driver does, a while after it began.
func lift(c *canvas, pos fyne.Position, id int) {
	c.tapUp(pos, id, func(w fyne.Tappable, ev *fyne.PointEvent) { w.Tapped(ev) },
		func(w fyne.SecondaryTappable, ev *fyne.PointEvent) { w.TappedSecondary(ev) },
		func(w fyne.DoubleTappable, ev *fyne.PointEvent) { w.DoubleTapped(ev) },
		func(fyne.Draggable, *fyne.DragEvent) {})
}

// A pop-up opened while a touch is down (a menu a held finger opens, as
// iPadOS's do) is not tapped by that touch's lift: it stays open, for the
// next touch to choose in. Its lift was a tap beside it, and the menu went
// as the finger left the glass.
func Test_canvas_PopUpOpenedByAHeldTouchStays(t *testing.T) {
	c := newCanvas(fyne.CurrentDevice()).(*canvas)
	spot := &touchSpot{Rectangle: fynecanvas.NewRectangle(color.White)}
	c.SetContent(spot)
	c.Resize(fyne.NewSize(300, 300))

	var pop *widget.PopUp
	d.DoFromGoroutine(func() {
		c.tapDown(fyne.NewPos(20, 20), 0)
		pop = widget.NewPopUp(widget.NewLabel("Rename"), c)
		pop.ShowAtPosition(fyne.NewPos(150, 150)) // (the hold's menu)
	}, true)
	time.Sleep(tapSecondaryDelay + 20*time.Millisecond)
	d.DoFromGoroutine(func() {
		lift(c, fyne.NewPos(20, 20), 0)
		assert.True(t, pop.Visible(), "the lift of the touch that opened it closed the pop-up")

		// the next touch beside it closes it, as ever
		c.tapDown(fyne.NewPos(20, 20), 0)
		lift(c, fyne.NewPos(20, 20), 0)
		assert.False(t, pop.Visible(), "a tap beside the pop-up, after it opened, left it open")
	}, true)
}

// A pop-up open before the touch began is tapped by its lift as ever (a
// long touch beside it closes it too).
func Test_canvas_PopUpOpenBeforeATouchIsTapped(t *testing.T) {
	c := newCanvas(fyne.CurrentDevice()).(*canvas)
	spot := &touchSpot{Rectangle: fynecanvas.NewRectangle(color.White)}
	c.SetContent(spot)
	c.Resize(fyne.NewSize(300, 300))

	var pop *widget.PopUp
	d.DoFromGoroutine(func() {
		pop = widget.NewPopUp(widget.NewLabel("Rename"), c)
		pop.ShowAtPosition(fyne.NewPos(150, 150))
		c.tapDown(fyne.NewPos(20, 20), 0)
	}, true)
	time.Sleep(tapSecondaryDelay + 20*time.Millisecond)
	d.DoFromGoroutine(func() {
		lift(c, fyne.NewPos(20, 20), 0)
		assert.False(t, pop.Visible(), "a long touch beside an open pop-up left it open")
	}, true)
}
