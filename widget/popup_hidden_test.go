package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// OnHidden is told each time a shown pop-up goes: a tap beside it, or
// hidden by the app; not for one hidden that wasn't showing.
func TestPopUp_OnHidden(t *testing.T) {
	win := test.NewTempWindow(t, NewLabel(""))
	c := win.Canvas()
	win.Resize(fyne.NewSize(120, 30))
	pop := NewPopUp(NewLabel("Hi"), c)
	hidden := 0
	pop.OnHidden = func() { hidden++ }

	pop.Hide()
	assert.Equal(t, 0, hidden, "hidden before it showed: nothing to tell")

	pop.Show()
	test.Tap(pop)
	assert.Equal(t, 0, hidden, "a tap on it: still shown")
	test.TapCanvas(c, fyne.NewPos(100, 20))
	assert.Equal(t, 1, hidden, "a tap beside it hid it")
	pop.Hide()
	assert.Equal(t, 1, hidden, "hidden again: once only")

	pop.ShowAtPosition(fyne.NewPos(2, 2))
	pop.Hide()
	assert.Equal(t, 2, hidden, "shown again and hidden by the app")
}

// The text field with the keys in a pop-up is told it lost them as the
// pop-up goes (a tap beside it, or hidden): it went on thinking it had
// them, its typing never ended.
func TestPopUp_FieldWithTheKeysLosesThemAsItGoes(t *testing.T) {
	win := test.NewTempWindow(t, NewLabel(""))
	c := win.Canvas()
	win.Resize(fyne.NewSize(200, 100))
	for _, how := range []string{"a tap beside it", "Hide"} {
		e := NewEntry()
		pop := NewPopUp(e, c)
		pop.ShowAtPosition(fyne.NewPos(2, 2))
		c.Focus(e)
		assert.True(t, e.focused, "%s: focused first", how)
		if how == "Hide" {
			pop.Hide()
		} else {
			test.TapCanvas(c, fyne.NewPos(190, 90))
		}
		assert.False(t, e.focused, "%s: the field was told it lost the keys", how)
		assert.Nil(t, c.Focused(), how)
	}
}
