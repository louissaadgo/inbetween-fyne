package desktop

// Placement is where a desktop window is on the screens and how it shows.
//
// Since: 2.8.2-inbetween.14 (Inbetween's fork of Fyne)
type Placement struct {
	// X and Y are the top left of the window's content, Width and Height
	// its size, in the window system's screen coordinates (a pixel on
	// Windows and X11, a point on macOS), as the window is when it is
	// neither maximized nor full screen: a maximized window goes back
	// there when restored.
	X, Y, Width, Height int

	// Placed says X and Y are given. On Wayland an app can't place its
	// windows: there they never are.
	Placed bool

	// Maximized says the window fills its screen's work area (zoomed on
	// macOS).
	Maximized bool
}

// PlacedWindow is a desktop window that tells where it is and can be put
// there again: an app keeps its main window's placement as it quits and
// opens it there the next time, as it was left.
//
// Since: 2.8.2-inbetween.14 (Inbetween's fork of Fyne)
type PlacedWindow interface {
	// Placement is where the window is (ok is false before it is first
	// shown and once it is closed). In full screen it is where the
	// window was before, not maximized.
	Placement() (p Placement, ok bool)

	// SetPlacement asks for the window at p. Asked before the window is
	// first shown, it opens there: maximized when p is, already maximized
	// as it shows, never shown first at its size and maximized after. A
	// Width or Height of 0 keeps the window's size; a place not Placed
	// keeps the window's place, and a place on no screen (one unplugged
	// since it was kept) has the window centered on its screen.
	SetPlacement(p Placement)
}
