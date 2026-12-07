//go:build ios

package mobile

import "fyne.io/fyne/v2"

// An iPad's touches are taken where UIKit says they are: an Apple Pencil's
// at its tip, a finger's where it means (UIKit has made up for the pad
// already). Moved 8 points up, what a touch began on was whatever was 8
// points above it: a Pencil's tap on the top of a panel went to what was
// over the panel, a finger on a thin handle to what was above the handle.
const tapYOffset = 0

func (*device) SystemScaleForWindow(_ fyne.Window) float32 {
	if currentDPI >= 450 {
		return 3
	} else if currentDPI >= 340 {
		return 2.5
	}
	return 2
}
