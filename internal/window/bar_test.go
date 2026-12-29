package window

import (
	"sync"
	"testing"

	"inkfoundry/internal/application"
)

// steady watches the bar of every visit (FR-135): it never goes back; work that follows on other work
// carries on the same bar, on the same page.
type steady struct {
	sync.Mutex
	last Scene
}

func (b *steady) watch(t *testing.T, s Scene) {
	b.Lock()
	defer b.Unlock()
	before := b.last
	b.last = s
	if before.Progress == nil || s.Progress == nil {
		return
	}
	brokenOff := before.Progress.Measured && !s.Progress.Measured
	if s.Page != before.Page {
		if !brokenOff {
			t.Errorf("%s: a second bar follows the one of %s", s.Title, before.Title)
		}
		return
	}
	if brokenOff || s.Progress.Percent < before.Progress.Percent {
		t.Errorf("%s: the bar went from %+v to %+v", s.Title, *before.Progress, *s.Progress)
	}
}

// TestOpeningHasOneBar follows a visit from its first bar to the list of apps.
func TestOpeningHasOneBar(t *testing.T) {
	t.Parallel()
	v := returning(t).begin().see("Finding your tablet")
	page := v.now.Page
	said := map[string]bool{}
	v.until("the end of the bar", func(s Scene) bool {
		if s.Progress == nil {
			return true
		}
		same(t, "the page of "+s.Progress.Status, s.Page, page)
		same(t, "the title of "+s.Progress.Status, s.Title, "Finding your tablet")
		said[s.Progress.Status] = true
		return false
	})
	same(t, "it leads to", v.now.Title, "Choose your apps")
	same(t, "the tablet is read under the same bar", said["Reading the tablet"], true)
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
