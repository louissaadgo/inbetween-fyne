package desktop

// TabStarter is a desktop canvas whose Tab, pressed with nothing focused,
// can be the app's own key. By default it starts the focus there: the
// first object that takes the keys is focused (Shift+Tab: the last), so an
// app typing with nothing focused (its own text on a drawing) or using Tab
// as a shortcut had a field take the keys instead.
//
// Since: 2.8.2-inbetween.7 (Inbetween's fork of Fyne)
type TabStarter interface {
	// SetTabStartsFocus sets whether Tab (and Shift+Tab) pressed with
	// nothing focused focuses the first (last) object that takes the keys,
	// as by default, or is a key like any other (false): the canvas's
	// OnTypedKey hears it and each of its repeats. With an object focused,
	// Tab moves the focus on as ever (or is the object's, fyne.Tabbable).
	SetTabStartsFocus(starts bool)
}
