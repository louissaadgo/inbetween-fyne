//go:build !darwin

package glfw

import (
	"time"

	"fyne.io/fyne/v2/internal"
	"fyne.io/fyne/v2/internal/build"
)

const desktopDefaultDoubleTapDelay = 300 * time.Millisecond

func (w *window) doSetFullScreen(full bool) {
	monitor := w.getMonitorForWindow()

	w.doApplyFullScreen(monitor, full)
}

func (w *window) doSetFullScreen2(full bool) {
	monitor := w.getSecondaryMonitor()

	w.doApplyFullScreen(monitor, full)
}

func (w *window) doApplyFullScreen(monitor *monitor, full bool) {
	if full {
		mode := monitor.GetVideoMode()
		if mode == nil { // monitor was disconnected
			return
		}
		if coverFullScreen { // (Windows: fullscreen_cover.go)
			w.cover(monitor)
			return
		}
		w.viewport.SetMonitor(monitor, 0, 0, mode.Width, mode.Height, mode.RefreshRate)
	} else {
		if w.width == 0 && w.height == 0 { // if we were fullscreen on creation...
			s := internal.MaxSizes(w.canvas.Size(), w.canvas.MinSize())
			w.width, w.height = w.screenSize(s)
		}
		if w.normalKept && w.normal.Width > 0 && w.normal.Height > 0 {
			// (where it goes back to when restored: maximized before, it
			// came back its maximized size, un-maximized, and restored
			// after an app maximized it again it stayed that size)
			if !build.IsWayland {
				w.xpos, w.ypos = w.normal.X, w.normal.Y
			}
			w.width, w.height = w.normal.Width, w.normal.Height
		}
		covered := w.covering
		w.uncover()
		w.viewport.SetMonitor(nil, w.xpos, w.ypos, w.width, w.height, 0)
		if covered {
			w.layoutAtGivenSize(w.width, w.height)
		}
	}
}
