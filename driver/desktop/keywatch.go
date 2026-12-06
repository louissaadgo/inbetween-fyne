package desktop

import "fyne.io/fyne/v2"

// KeyWatcher is a desktop canvas that tells of every key pressed or let go
// in its window, whatever has the keys. A Canvas's OnKeyDown and OnKeyUp
// hear the keys only while nothing is focused: a key pressed there and let
// go while a text field had the keys went up unheard, and an app keeping
// count of the keys held (Shift for a straight line, Space for a hand
// tool) went on holding it.
//
// Since: 2.8.2-inbetween.7 (Inbetween's fork of Fyne)
type KeyWatcher interface {
	// SetOnKeyWatch sets watch, called with each key pressed (down true) or
	// let go (down false) in the window, before the key goes on to what has
	// the keys (the focused object, else the canvas's hooks). A key held
	// down repeating is told once, as it goes down. The event is watch's
	// own: what it changes in it goes no further.
	SetOnKeyWatch(watch func(ev *fyne.KeyEvent, down bool))
}
