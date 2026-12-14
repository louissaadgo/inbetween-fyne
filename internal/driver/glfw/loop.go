package glfw

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/app"
	"fyne.io/fyne/v2/internal/async"
	"fyne.io/fyne/v2/internal/build"
	"fyne.io/fyne/v2/internal/cache"
	"fyne.io/fyne/v2/internal/driver/common"
	"fyne.io/fyne/v2/internal/painter"
	"fyne.io/fyne/v2/internal/scale"
)

type funcData struct {
	f    func()
	done chan struct{} // Zero allocation signalling channel
}

var running, drained atomic.Bool

// mainQueue is what is handed to the main goroutine to run (fyne.Do), in
// the order handed over. The loop runs it as it comes between ticks and,
// at each tick, what came meanwhile just before drawing, so that it shows
// in that frame: a pen's samples taken in the events the tick polled
// (Windows Ink's) were drawn a frame late. (Inbetween: it was a channel
// the loop picked at random against the tick. Once frames ended after the
// next tick was due, as a swap waiting for the screen's refresh makes
// them, about one function ran a frame, and work handed over waited
// hundreds of milliseconds behind frames.)
type mainQueue struct {
	mu     sync.Mutex
	fns    []funcData
	spare  []funcData // (the last run's, to fill next)
	closed bool       // (the loop has stopped: run where handed over)
	wake   chan struct{}
}

// queueBudget is how long the functions handed over can run at a tick
// before the frame is drawn (and as they come, before the loop looks at
// the tick again): the rest run after it.
const queueBudget = 4 * time.Millisecond

var mainQ = &mainQueue{wake: make(chan struct{}, 1)}

// put hands fd over; false once the loop has stopped.
func (q *mainQueue) put(fd funcData) bool {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return false
	}
	q.fns = append(q.fns, fd)
	q.mu.Unlock()
	select {
	case q.wake <- struct{}{}:
	default:
	}
	return true
}

// run runs what was handed over until now, for budget at most, what is
// left after that handed back to run before what came since (main
// goroutine). What the functions hand over runs next time.
func (q *mainQueue) run(budget time.Duration) {
	q.mu.Lock()
	fns := q.fns
	q.fns, q.spare = q.spare, nil
	q.mu.Unlock()
	start := time.Now()
	for i := range fns {
		fd := fns[i]
		fns[i] = funcData{}
		fd.f()
		if fd.done != nil {
			fd.done <- struct{}{}
		}
		if rest := fns[i+1:]; len(rest) > 0 && time.Since(start) > budget {
			q.mu.Lock()
			q.fns = append(append(make([]funcData, 0, len(rest)+len(q.fns)), rest...), q.fns...)
			q.mu.Unlock()
			clear(rest)
			select {
			case q.wake <- struct{}{}:
			default:
			}
			return
		}
	}
	q.mu.Lock()
	if q.spare == nil {
		q.spare = fns[:0]
	}
	q.mu.Unlock()
}

// close stops the queue as the loop stops: what is handed over from now on
// runs where it is handed over, and whoever waits for a function still
// queued stops waiting (it isn't run, as before).
func (q *mainQueue) close() {
	q.mu.Lock()
	q.closed = true
	fns := q.fns
	q.fns = nil
	q.mu.Unlock()
	for _, fd := range fns {
		if fd.done != nil {
			fd.done <- struct{}{}
		}
	}
}

// Arrange that main.main runs on main thread.
func init() {
	runtime.LockOSThread()
	async.SetMainGoroutine()
}

// force a function f to run on the main thread
func runOnMain(f func()) {
	runOnMainWithWait(f, true)
}

// force a function f to run on the main thread and specify if we should wait for it to return
func runOnMainWithWait(f func(), wait bool) {
	// If we are on main before app run just execute - otherwise add it to the main queue and wait.
	// We also need to run it as-is if the app is in the process of shutting down as the queue will be stopped.
	if (!running.Load() && async.IsMainGoroutine()) || drained.Load() {
		f()
		return
	}

	if wait {
		done := common.DonePool.Get()
		defer common.DonePool.Put(done)

		if !mainQ.put(funcData{f: f, done: done}) {
			f()
			return
		}
		<-done
	} else if !mainQ.put(funcData{f: f}) {
		f()
	}
}

func decideRepaint(visible, ready bool, checkDirtyAndClear func() bool) bool {
	return visible && ready && checkDirtyAndClear()
}

func (d *gLDriver) drawSingleFrame() {
	refreshed := false
	for _, win := range d.windowList() {
		w := win.(*window)
		if w.closing {
			continue
		}

		if decideRepaint(w.visible, w.frame.ready(), w.canvas.CheckDirtyAndClear) {
			w.RunWithContext(func() {
				if w.driver.repaintWindow(w) {
					refreshed = true
				}
			})
			w.updateAccessibility()
		} else {
			w.markCacheAlive()
		}
	}
	cache.Clean(refreshed)
}

func (w *window) markCacheAlive() {
	threshold := time.Now().Add(10*time.Second - cache.ValidDuration)
	if w.lastWalkedTime.Before(threshold) {
		w.canvas.WalkTrees(nil, func(node *common.RenderCacheNode, _ fyne.Position) {
			_ = cache.GetCanvasForObject(node.Obj())
			if wid, ok := node.Obj().(fyne.Widget); ok {
				_, _ = cache.CachedRenderer(wid)
			}
		})
		w.lastWalkedTime = time.Now()
	}
}

func (d *gLDriver) applyThemeToWindow(w fyne.Window) {
	if win, ok := w.(*window); ok {
		win.setDarkMode()
	}
}

func (d *gLDriver) runGL() {
	if !running.CompareAndSwap(false, true) {
		return // Run was called twice.
	}

	d.init()
	if d.trayStart != nil {
		d.trayStart()
	}

	fyne.CurrentApp().Settings().AddListener(func(set fyne.Settings) {
		painter.ClearFontCache()
		cache.ResetThemeCaches()
		app.ApplySettingsWithCallback(set, fyne.CurrentApp(), func(w fyne.Window) {
			d.applyThemeToWindow(w)
			c, ok := w.Canvas().(*glCanvas)
			if !ok {
				return
			}
			c.applyThemeOutOfTreeObjects()
			c.reloadScale()
		})
	})

	if f := fyne.CurrentApp().Lifecycle().(*app.Lifecycle).OnStarted(); f != nil {
		f()
	}

	d.pace.SetHz(d.fastestRefresh())
	tickEvery := d.pace.Tick(build.IsWayland)
	eventTick := time.NewTicker(tickEvery)
	for {
		select {
		case <-d.done:
			eventTick.Stop()
			d.Terminate()
			l := fyne.CurrentApp().Lifecycle().(*app.Lifecycle)
			if f := l.OnStopped(); f != nil {
				l.QueueEvent(f)
			}

			// as we are shutting down make sure we drain the pending queue and close it out.
			drained.Store(true)
			mainQ.close()
			return
		case <-mainQ.wake:
			mainQ.run(queueBudget)
		case <-eventTick.C:
			d.pollEvents()
			for i := 0; i < len(d.windows); i++ {
				w := d.windows[i].(*window)
				w.ensurePositionProcessed()

				if w.viewport == nil {
					continue
				}

				if w.viewport.ShouldClose() {
					d.destroyWindow(w, i)
					i-- // Trailing windows are moved forward one step.
					continue
				}

				expand := w.shouldExpand
				fullScreen := w.fullScreen

				if expand && !fullScreen {
					w.fitContent()
					shouldExpand := w.shouldExpand
					w.shouldExpand = false
					view := w.viewport

					if shouldExpand && runtime.GOOS != "js" {
						// (only a size the window hasn't: the content's least
						// size changed, still within it, asked a maximized
						// window for its own size, which a window manager took
						// for the size it goes back to when restored)
						if cw, ch := windowSize(view); cw != w.shouldWidth || ch != w.shouldHeight {
							askSize(view, w.shouldWidth, w.shouldHeight)
						}
						w.layoutAtGivenSize(w.shouldWidth, w.shouldHeight)
					}
				}
			}

			d.animation.TickAnimations()
			d.pace.Hook(time.Now())
			mainQ.run(queueBudget) // (what the events polled and the hook handed over, and what came since the last: in this frame)
			d.drawSingleFrame()
			// (a screen plugged in, or another's rate: the pace again, now and then)
			if time.Since(d.pace.Refreshed) > 2*time.Second {
				d.pace.Refreshed = time.Now()
				d.pace.SetHz(d.fastestRefresh())
				if every := d.pace.Tick(build.IsWayland); every != tickEvery {
					tickEvery = every
					eventTick.Reset(every)
				}
			}
		}
	}
}

func (d *gLDriver) destroyWindow(w *window, index int) {
	w.visible = false
	w.viewport.Destroy()
	w.destroy(d)

	if index < len(d.windows)-1 {
		copy(d.windows[index:], d.windows[index+1:])
	}
	d.windows[len(d.windows)-1] = nil
	d.windows = d.windows[:len(d.windows)-1]

	if len(d.windows) == 0 {
		d.Quit()
	}
}

func (d *gLDriver) repaintWindow(w *window) bool {
	canvas := w.canvas
	freed := false
	before := canvas.Size()
	if canvas.EnsureMinSize() {
		w.shouldExpand = true
		w.keepCanvasAt(before) // (never bigger than the window: drawn from its bottom, clicks landed above)
	}
	freed = canvas.FreeDirtyTextures() > 0

	updateGLContext(w)
	canvas.paint(canvas.Size())

	view := w.viewport
	visible := w.visible

	if view != nil && visible {
		w.frame.requestFrame()
		view.SwapBuffers()
		w.driver.pace.Swapped(time.Now())
	}

	// mark that we have walked the window and don't
	// need to walk it again to mark caches alive
	w.lastWalkedTime = time.Now()
	return freed
}

// refreshWindow requests that the specified window be redrawn
func refreshWindow(w *window) {
	w.canvas.SetDirty()
}

func updateGLContext(w *window) {
	canvas := w.canvas
	size := canvas.Size()

	// w.width and w.height are not correct if we are maximised, so figure from canvas
	winWidth := float32(scale.ToScreenCoordinate(canvas, size.Width)) * canvas.texScale
	winHeight := float32(scale.ToScreenCoordinate(canvas, size.Height)) * canvas.texScale

	canvas.Painter().SetFrameBufferScale(canvas.texScale)
	canvas.Painter().SetOutputSize(int(winWidth), int(winHeight))
}
