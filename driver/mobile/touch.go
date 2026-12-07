package mobile

import "fyne.io/fyne/v2"

// TouchEvent contains data relating to mobile touch events
type TouchEvent struct {
	fyne.PointEvent

	// ID represents the current ID of this touch, used to differentiate multiple fingers during a gesture.
	// The ID value may be re-used after that touch is released from the device (via TouchUp or TouchCancel).
	//
	// Since: 2.8
	ID int
}

// Touchable represents mobile touch events that can be sent to CanvasObjects
type Touchable interface {
	TouchDown(*TouchEvent)
	TouchUp(*TouchEvent)
	TouchCancel(*TouchEvent)
}

// Movable represents a mobile touch event dragging across the screen.
// Where multiple fingers are moving then will be reported as different events.
// The ID of the TouchEvent indicates which finger moved.
//
// Since: 2.8
type Movable interface {
	TouchMoved(*TouchEvent)
}

// SimulateTouch, on a phone or a tablet, hands the driver a touch as the
// system hands it one: phase 0 began, 1 moved, 2 ended; id tells fingers
// apart; pos is where in the window (as the system's touches are, before
// the driver moves them up for a finger's pad). The touch goes wherever a
// finger's would: the object under it, its taps, drags, focus and
// keyboard. Nil on a computer. Call it on the app's thread (fyne.Do).
//
// For an app's scripted checks on a device no one is at.
var SimulateTouch func(id, phase int, pos fyne.Position)
