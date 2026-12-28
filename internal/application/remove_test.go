package application_test

import (
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

func TestNotesOutliveTheApp(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Give("inkgem", "1.3.1")
	v, err := w.installer.Remove(t.Context(), w.link(t), threeApps()[0], application.Removal{}, &user{})
	fails(t, "removing", err, nil)
	same(t, "the title", v.Title, "The inkgem was removed")
	same(t, "the app", w.tablet.Version("inkgem"), "")
	same(t, "its notes", w.tablet.Notes["inkgem"], "a note in inkgem")
}

func TestNotesNeedASecondYes(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Give("inkgem", "1.3.1")
	w.tablet.Give("inkcosmos", "1.4.0")
	l := w.link(t)
	_, err := w.installer.Remove(t.Context(), l, threeApps()[0], application.Removal{Notes: true}, &user{})
	fails(t, "with one yes", err, application.ErrAskAgain)
	same(t, "the app after one yes", w.tablet.Version("inkgem"), "1.3.1")
	v, err := w.installer.Remove(t.Context(), l, threeApps()[0], application.Removal{Notes: true, NotesAgain: true}, &user{})
	fails(t, "with two", err, nil)
	same(t, "it worked", v.Good, true)
	same(t, "its notes", w.tablet.Notes["inkgem"], "")
	same(t, "another app's notes", w.tablet.Notes["inkcosmos"], "a note in inkcosmos")
}

func TestRemovingThatDoesNotWork(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Give("inkgem", "1.3.1")
	w.tablet.OpenApps["inkgem"] = true
	l := w.link(t)
	u := &user{answer: func(domain.App) application.Choice { return application.ChoiceSkip }}
	v, err := w.installer.Remove(t.Context(), l, threeApps()[0], application.Removal{Notes: true, NotesAgain: true}, u)
	fails(t, "an open app", err, nil)
	same(t, "it worked", v.Good, false)
	same(t, "the app", w.tablet.Version("inkgem"), "1.3.1")
	same(t, "its notes", w.tablet.Notes["inkgem"], "a note in inkgem")
}

func TestPuttingTheTabletBack(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Prepared().Give("inkgem", "1.3.1")
	l := w.link(t)
	v := w.preparer.PutBack(t.Context(), l)
	same(t, "it worked", v.Good, true)
	list(t, "what was done to the tablet", w.tablet.Journal()[1:], "step stock", "step remove-autostart", "step remove-xovi")
	stockIsBack(t, "putting it back", w.tablet)
	same(t, "xovi", w.tablet.Xovi, false)
	same(t, "the app", w.tablet.Version("inkgem"), "")
	same(t, "its notes", w.tablet.Notes["inkgem"], "a note in inkgem")
	same(t, "prepared for", w.known.All[0].PreparedFor, "")

	for _, step := range []application.Step{application.StepStock, application.StepRemoveAutostart, application.StepRemoveXovi} {
		w := newWorld()
		w.tablet.Prepared().Fails[step] = true
		same(t, "it worked without "+string(step), w.preparer.PutBack(t.Context(), w.link(t)).Good, false)
		same(t, "xovi after a failure", w.tablet.Xovi, true)
	}
}
