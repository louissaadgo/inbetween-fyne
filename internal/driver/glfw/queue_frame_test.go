//go:build !no_glfw && !mobile && ((!gles && !arm && !arm64 && !android && !ios && !test_web_driver && !wasm) || (darwin && !ios && !wasm && !test_web_driver))

package glfw

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/internal/build"
)

// Work handed to the main goroutine (fyne.Do) doesn't wait behind frames.
// What is handed over while the loop takes a tick (a pen's samples:
// Windows Ink's come in the events the tick polls) is done before that
// tick's frame is drawn, and shows in it. And work handed over from other
// goroutines, a burst or a steady stream, is done by the next frame drawn
// however the loop's ticks line up with the screen's refresh: with the
// swap waiting for the refresh, a frame can end after the next tick is due,
// and the loop then picked at random between the tick and the work, about
// one piece of work a frame.

// queueWindow is a window whose frames end as a swap waiting for the
// screen's refresh would (lineUp: its frame hook is busy for a frame's
// work, then waits for the next refresh of a screen refreshing every
// period, the first at phase after a tick; the paint itself is a fraction
// of a millisecond here).
type queueWindow struct {
	w      *safeWindow
	period time.Duration
	tick   atomic.Int64 // ticks taken

	mu     sync.Mutex
	vsync  bool
	work   time.Duration
	phase  time.Duration
	epoch  time.Time // the screen's first refresh (zero: set at the next tick)
	onTick func(tick int)
}

func newQueueWindow(t *testing.T) *queueWindow {
	t.Helper()
	q := &queueWindow{period: d.pace.Tick(build.IsWayland)}
	q.w = createWindow("Queued work and frames")
	q.w.SetPadded(false)
	q.w.SetContent(container.NewStack(canvas.NewRectangle(color.Black)))
	q.w.Resize(fyne.NewSize(64, 64))
	runOnMain(q.w.window.Show)
	ensureCanvasSize(t, q.w, fyne.NewSize(64, 64))
	d.SetFrameHook(func(time.Time) {
		tick := int(q.tick.Add(1))
		q.mu.Lock()
		if q.vsync && q.epoch.IsZero() {
			q.epoch = time.Now().Add(q.phase)
		}
		on, vsync, work, epoch := q.onTick, q.vsync, q.work, q.epoch
		q.mu.Unlock()
		if on != nil {
			on(tick) // (what the events polled hand over)
		}
		if vsync {
			end := time.Now().Add(work)
			next := epoch.Add((end.Sub(epoch)/q.period + 1) * q.period)
			time.Sleep(time.Until(next))
		}
	})
	t.Cleanup(func() {
		d.SetFrameHook(nil)
		q.w.Close()
	})
	return q
}

// lineUp has the frames end at the screen's refreshes, the first phase
// after the next tick, a frame's work taking work.
func (q *queueWindow) lineUp(phase, work time.Duration) {
	q.mu.Lock()
	q.vsync, q.phase, q.work, q.epoch = true, phase, work, time.Time{}
	q.mu.Unlock()
	time.Sleep(10 * q.period) // (settled: the ticks and the refreshes as they now go)
}

// tickNow is the ticks taken so far.
func (q *queueWindow) tickNow() int { return int(q.tick.Load()) }

func TestQueuedDuringATickShowsInItsFrame(t *testing.T) {
	q := newQueueWindow(t)
	var armAt, ranAt, paintedAt int
	var probe *canvas.Raster
	probe = canvas.NewRaster(func(int, int) image.Image {
		if ranAt != 0 && paintedAt == 0 {
			paintedAt = q.tickNow()
		}
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	})
	runOnMain(func() {
		q.w.Content().(*fyne.Container).Add(probe)
	})
	time.Sleep(5 * q.period)
	done := make(chan struct{})
	q.mu.Lock()
	q.onTick = func(tick int) {
		switch {
		case armAt == 0:
			armAt = tick + 2
		case tick == armAt:
			// handed over in the tick, as a pen's samples taken in the
			// events polled are
			runOnMainWithWait(func() { ranAt = q.tickNow(); q.w.window.canvas.Refresh(probe) }, false)
		case paintedAt != 0 && tick == paintedAt+2:
			close(done)
		}
	}
	q.mu.Unlock()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("not done: handed over at tick %d, run at %d, painted at %d", armAt, ranAt, paintedAt)
	}
	if paintedAt != armAt {
		t.Errorf("work handed over at tick %d was done at tick %d and shows in the frame of tick %d: a frame late", armAt, ranAt, paintedAt)
	}
}

// waits are how long each of n pieces of work handed over every gap
// (all at once: 0) waited to be done, and the ticks from the first handed
// over to the last done.
func (q *queueWindow) waits(t *testing.T, n int, gap time.Duration) ([]time.Duration, int) {
	t.Helper()
	got := make([]time.Duration, n)
	var last atomic.Int64
	var wg sync.WaitGroup
	wg.Add(n)
	from := q.tickNow()
	for i := range n {
		at := time.Now()
		runOnMainWithWait(func() {
			got[i] = time.Since(at)
			last.Store(int64(q.tickNow()))
			wg.Done()
		}, false)
		if gap > 0 {
			time.Sleep(gap)
		}
	}
	ok := make(chan struct{})
	go func() { wg.Wait(); close(ok) }()
	select {
	case <-ok:
	case <-time.After(10 * time.Second):
		t.Fatal("the work handed over wasn't done in 10 s")
	}
	return got, int(last.Load()) - from
}

func TestQueuedWorkDoneByTheNextFrame(t *testing.T) {
	q := newQueueWindow(t)
	const work = 6 * time.Millisecond // (a frame's work on the main goroutine: events, the paint)
	report := ""
	for phase := time.Millisecond; phase < q.period; phase += 2 * time.Millisecond {
		q.lineUp(phase, work)
		_, burst := q.waits(t, 60, 0)
		ws, _ := q.waits(t, 100, 5*time.Millisecond) // (a pen's samples, 200 a second)
		slices.Sort(ws)
		med, worst := ws[len(ws)/2], ws[len(ws)-1]
		report += fmt.Sprintf("\n  refresh %4.1f ms after the tick: 60 handed over at once done over %2d frames; at 200/s waited %5.1f ms (median) %6.1f ms (worst)",
			float64(phase)/1e6, burst, float64(med)/1e6, float64(worst)/1e6)
		if burst > 2 || worst > 2*q.period+work {
			t.Errorf("refresh %v after the tick: 60 pieces of work handed over at once took %d frames, at 200/s the worst waited %v (a frame is %v)", phase, burst, worst.Round(time.Millisecond/10), q.period)
		}
	}
	t.Logf("a tick every %v, a frame's work %v:%s", q.period, work, report)
}

// Work handed over runs in the order it was handed over, when there is
// more of it than a frame's turn has room for (the rest after the frame,
// before what came since) and from several goroutines at once.
func TestQueuedWorkRunsInOrder(t *testing.T) {
	q := newQueueWindow(t)
	q.lineUp(3*time.Millisecond, 6*time.Millisecond)
	const n = 300
	var got []int
	var wg sync.WaitGroup
	wg.Add(n)
	for i := range n {
		runOnMainWithWait(func() {
			got = append(got, i)
			time.Sleep(100 * time.Microsecond) // (30 ms in all: several turns of queueBudget)
			wg.Done()
		}, false)
		if i%30 == 29 {
			time.Sleep(5 * time.Millisecond) // (more handed over while what came first runs, in turns)
		}
	}
	wg.Wait()
	var at []int
	runOnMain(func() { at = slices.Clone(got) })
	for i, v := range at {
		if v != i {
			t.Fatalf("the %dth piece of work run was the %dth handed over", i, v)
		}
	}
}
