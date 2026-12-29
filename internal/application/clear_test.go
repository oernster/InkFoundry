package application_test

import (
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// TestClearingWhatAnAppSaved is FR-138: that goes and nothing else.
func TestClearingWhatAnAppSaved(t *testing.T) {
	t.Parallel()
	w := newWorld()
	const mb = 1_000_000
	takes := domain.Footprint{App: 17 * mb, Saved: 161 * mb, Own: 30_000}
	for _, a := range threeApps()[:2] {
		w.tablet.Give(a.ID, a.Version)
		w.tablet.Takes[a.ID] = takes
	}
	app, other := threeApps()[0], threeApps()[1]
	v := w.installer.Clear(t.Context(), w.link(t), app, &user{})
	same(t, "it worked", v.Good, true)
	same(t, "what it takes", w.tablet.Takes[app.ID], domain.Footprint{App: takes.App, Own: takes.Own})
	same(t, "the app", w.tablet.Version(app.ID), app.Version)
	same(t, "its notes", w.tablet.Notes[app.ID], "a note in "+app.ID)
	same(t, "another app", w.tablet.Takes[other.ID], takes)
	same(t, "a log alone is worth it", application.WorthClearing(mb-1), false)
	same(t, "a megabyte is worth it", application.WorthClearing(mb), true)
}

// TestClearingThatDoesNotWork: an app that stays open keeps what it saved, as when the tablet refuses.
func TestClearingThatDoesNotWork(t *testing.T) {
	t.Parallel()
	app := threeApps()[0]
	for name, spoil := range map[string]func(*world){
		"an open app": func(w *world) { w.tablet.OpenApps[app.ID] = true },
		"a refusal":   func(w *world) { w.tablet.Before["RemoveSaved"] = always(errBroken) },
	} {
		w := newWorld()
		w.tablet.Give(app.ID, app.Version)
		l := w.link(t)
		spoil(w)
		changes := len(w.tablet.Journal())
		v := w.installer.Clear(t.Context(), l, app, &user{answer: func(domain.App) application.Choice { return application.ChoiceStop }})
		same(t, name+": it worked", v.Good, false)
		same(t, name+": changes to the tablet", len(w.tablet.Journal())-changes, 0)
	}
}

// TestWhatClearingIsSaidToDo is FR-138: Wi-Fi is named only where it may be needed.
func TestWhatClearingIsSaidToDo(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		app         domain.App
		goes, after string
	}{
		{domain.App{Grows: true, FirstUse: 1}, "articles and pictures", "it needs Wi-Fi to show those things again"},
		{domain.App{FirstUse: 1}, "wrote for itself", "It needs no Wi-Fi for that"},
		{domain.App{}, "saved for itself", "If it had fetched that, it needs Wi-Fi"},
	} {
		words := application.SavedBy(c.app)
		if !strings.Contains(words.Goes, c.goes) || !strings.Contains(words.Stays, "your settings") || !strings.Contains(words.Afterwards, c.after) {
			t.Errorf("%+v is told %+v", c.app, words)
		}
	}
}
