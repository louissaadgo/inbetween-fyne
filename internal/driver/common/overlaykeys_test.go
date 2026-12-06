package common

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// opensOnLoss is a field that shows an overlay of its own as it loses the
// keys (a pop-up's field whose loss opens another).
type opensOnLoss struct {
	widget.Entry
	stack *overlayStack
	opens fyne.CanvasObject
}

func (e *opensOnLoss) FocusLost() {
	e.Entry.FocusLost()
	if e.opens != nil {
		e.stack.Add(e.opens)
	}
}

// An overlay removed, its field told it lost the keys, may add another
// overlay there and then: each overlay keeps its own render cache.
func TestOverlayStack_FieldLosingTheKeysAddsAnOverlay(t *testing.T) {
	stack := &overlayStack{}
	stack.Canvas = test.NewTempWindow(t, widget.NewLabel("Empty")).Canvas()

	next := &fyne.Container{Layout: layout.NewCenterLayout()}
	f := &opensOnLoss{stack: stack, opens: next}
	f.ExtendBaseWidget(f)
	stack.Add(f)
	stack.TopFocusManager().Focus(f)

	stack.Remove(f)
	assert.Equal(t, []fyne.CanvasObject{next}, stack.List())
	if assert.Len(t, stack.renderCaches, 1) {
		assert.Equal(t, next, stack.renderCaches[0].root.obj)
	}
}
