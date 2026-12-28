package application_test

import (
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

func (w *world) waiting(t *testing.T, l *application.Link) int {
	t.Helper()
	waiting, err := application.NeedPlace(t.Context(), l, []domain.App{app("inkgem", "1.3.1"), board()})
	fails(t, "asking which apps need a place", err, nil)
	return len(waiting)
}

func TestAPlaceIsWritten(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	same(t, "apps waiting for a place", w.waiting(t, l), 1)
	places := standin.Places{"Springfield": {standin.Place("Springfield, Missouri", "the place", nil)}}
	found, err := application.FindPlace(t.Context(), places, "Springfield")
	fails(t, "looking it up", err, nil)
	settings, err := found[0].Settings(t.Context())
	fails(t, "making its settings", err, nil)
	v := w.installer.Install(t.Context(), l, []domain.App{board()}, application.Settings{"inkboard": settings}, &user{})
	same(t, "it worked", v.Good, true)
	same(t, "the settings", w.tablet.Settings["inkboard"], "the place")
	same(t, "apps waiting now", w.waiting(t, l), 0)
	for _, line := range w.log.Lines {
		if line == "the place" {
			t.Error("the log holds the place")
		}
	}
}

func TestSeveralAndNone(t *testing.T) {
	t.Parallel()
	places := standin.Places{"Springfield": {{Label: "Missouri"}, {Label: "Illinois"}}}
	found, err := application.FindPlace(t.Context(), places, "Springfield")
	fails(t, "several", err, nil)
	same(t, "places to pick from", len(found), 2)
	_, err = application.FindPlace(t.Context(), places, "Nowhere")
	fails(t, "none", err, application.ErrNoPlace)
}

func TestSkipping(t *testing.T) {
	t.Parallel()
	w := newWorld()
	v := w.install(t, w.link(t), &user{}, board(), app("inkgem", "1.3.1"))
	same(t, "the app is left out", w.tablet.Version("inkboard"), "")
	same(t, "it was not fetched", len(w.downloads.Fetched), 1)
	same(t, "the words", result(t, v, "The inkboard").Words, "waiting for a place; choose it again to give one")
	same(t, "the other", w.tablet.Version("inkgem"), "1.3.1")
}

func TestSettingsStay(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Settings["inkboard"] = "mine"
	l := w.link(t)
	same(t, "apps waiting for a place", w.waiting(t, l), 0)
	v := w.installer.Install(t.Context(), l, []domain.App{board()}, application.Settings{"inkboard": []byte("another")}, &user{})
	same(t, "it worked", v.Good, true)
	same(t, "the settings", w.tablet.Settings["inkboard"], "mine")
}

func TestSettingsThatBreak(t *testing.T) {
	t.Parallel()
	settings := application.Settings{"inkboard": []byte("the place")}
	for _, method := range []string{"HasSettings", "WriteSettings"} {
		w := newWorld()
		l := w.link(t)
		w.tablet.Before[method] = always(errBroken)
		v := w.installer.Install(t.Context(), l, []domain.App{board()}, settings, &user{})
		same(t, "it worked without "+method, v.Good, false)
		same(t, "the app without "+method, w.tablet.Version("inkboard"), "")
	}
	// Reading the settings works before the copy and breaks after it.
	w := newWorld()
	l := w.link(t)
	w.tablet.After["Held"] = func() error { w.tablet.Before["HasSettings"] = always(errBroken); return nil }
	v := w.installer.Install(t.Context(), l, []domain.App{board()}, settings, &user{})
	same(t, "it worked", v.Good, false)
	same(t, "the app", w.tablet.Version("inkboard"), "")
	_, err := application.NeedPlace(t.Context(), l, []domain.App{board()})
	fails(t, "asking which apps need a place", err, errBroken)
}
