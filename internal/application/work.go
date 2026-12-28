package application

import "sync/atomic"

// Work knows whether the tablet's own interface is being changed, when the window must
// not close (FR-113).
type Work struct{ changing atomic.Int32 }

// Changing marks the start of such a change and gives the call that marks its end.
func (w *Work) Changing() (ended func()) {
	w.changing.Add(1)
	return func() { w.changing.Add(-1) }
}

// MayClose tells whether the window may close now.
func (w *Work) MayClose() bool { return w.changing.Load() == 0 }
