package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
)

// mobile.SimulateTouch hands the current window a touch as the system
// does: the object under it is tapped.
func Test_driver_SimulateTouch(t *testing.T) {
	dr := &driver{}
	w := dr.CreateWindow("main")
	w.SetPadded(false)
	l := &tappableLabel{}
	l.ExtendBaseWidget(l)
	w.SetContent(l)
	w.Show()
	w.Resize(fyne.NewSize(100, 100))
	c := w.Canvas().(*canvas)
	c.scale = 1
	at := fyne.NewPos(50, 50-tapYOffset) // (the driver moves a touch up for a finger's pad)
	dr.simulateTouch(0, 0, at)
	dr.simulateTouch(0, 2, at)
	assert.True(t, l.tap, "the simulated touch didn't tap what was under it")
}
