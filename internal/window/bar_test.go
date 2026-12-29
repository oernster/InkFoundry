package window

import (
	"sync"
	"testing"

	"inkfoundry/internal/application"
)

// steady watches the bar of every visit (FR-135): on one page it never goes back, nor does it change
// from one that only moves to one that measures.
type steady struct {
	sync.Mutex
	page int
	last *Progress
}

func (b *steady) watch(t *testing.T, s Scene) {
	b.Lock()
	defer b.Unlock()
	before := b.last
	if s.Page != b.page {
		before = nil
	}
	b.page, b.last = s.Page, s.Progress
	if before == nil || s.Progress == nil {
		return
	}
	if s.Progress.Measured != before.Measured || s.Progress.Percent < before.Percent {
		t.Errorf("%s: the bar went from %+v to %+v", s.Title, *before, *s.Progress)
	}
}

// TestTheBarNeverGoesBack is a copy that begins again after a lost connection.
func TestTheBarNeverGoesBack(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	apps := published().Apps[:1]
	w := &watcher{session: v.session, ctx: t.Context(), apps: apps, stop: func() {}, far: map[string]far{}}
	w.show("")
	highest := 0
	for _, done := range []int64{0, 80, 10, 90} {
		w.Progress(application.Progress{App: apps[0], Copying: true, Done: done, Total: 100})
		highest = max(highest, w.progress(apps[0].ID, "").Percent)
	}
	if now := w.progress(apps[0].ID, ""); !now.Measured || now.Percent != highest || highest == 0 {
		t.Errorf("the bar ends at %+v, having been at %d", *now, highest)
	}
}
