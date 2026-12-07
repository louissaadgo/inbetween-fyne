package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// ShowEntryMenu set, a field's right click (a long touch) hands it the
// field's commands and where, and shows no pop-up menu of its own.
func TestEntry_ShowEntryMenu(t *testing.T) {
	e := NewEntry()
	e.SetText("text")
	w := test.NewWindow(e)
	defer w.Close()
	w.Resize(fyne.NewSize(200, 60))

	var got []string
	var at fyne.Position
	ShowEntryMenu = func(c fyne.Canvas, items []*fyne.MenuItem, pos fyne.Position) {
		for _, mi := range items {
			got = append(got, mi.Label)
		}
		at = pos
	}
	defer func() { ShowEntryMenu = nil }()

	test.TapSecondaryAt(e, fyne.NewPos(10, 10))
	assert.Equal(t, []string{"Cut", "Copy", "Paste", "Select all"}, got)
	assert.NotEqual(t, fyne.Position{}, at)
	assert.Nil(t, e.popUp, "the field showed its own menu too")
	assert.Nil(t, w.Canvas().Overlays().Top())
}
