package application_test

import (
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// TestEveryEnding runs each operation to its good end and to a bad one, then checks that both
// tell the user what happened and what to do.
func TestEveryEnding(t *testing.T) {
	t.Parallel()
	operations := map[string]func(*world, *application.Link) application.Verdict{
		"preparing": func(w *world, l *application.Link) application.Verdict { return w.prepare(t, l) },
		"starting AppLoad": func(w *world, l *application.Link) application.Verdict {
			w.tablet.Prepared().Hooked = false
			return w.preparer.StartAppLoad(t.Context(), l)
		},
		"installing": func(w *world, l *application.Link) application.Verdict {
			return w.install(t, l, &user{}, threeApps()...)
		},
		"removing": func(w *world, l *application.Link) application.Verdict {
			v, err := w.installer.Remove(t.Context(), l, []domain.App{threeApps()[0]}, application.Removal{}, &user{})
			fails(t, "removing", err, nil)
			return v
		},
		"putting back": func(w *world, l *application.Link) application.Verdict {
			w.tablet.Prepared()
			return w.preparer.PutBack(t.Context(), l)
		},
	}
	for name, operate := range operations {
		for _, good := range []bool{true, false} {
			w := newWorld()
			l := w.link(t)
			if !good {
				for _, method := range []string{"Begin", "Hold", "RemoveApp"} {
					w.tablet.Before[method] = always(errBroken)
				}
			}
			v := operate(w, l)
			same(t, name+": it worked", v.Good, good)
			same(t, name+": the log is named", v.ShowLog, !good)
			if v.Title == "" || !strings.HasSuffix(v.Lead, ".") {
				t.Errorf("%s, good %v: the verdict says %q, %q", name, good, v.Title, v.Lead)
			}
		}
	}
}

func TestTheTitleOfAnInstall(t *testing.T) {
	t.Parallel()
	for spoiled, want := range map[int]string{
		0: "Your apps are on the tablet", 1: "1 of 3 apps was not installed",
		2: "2 of 3 apps were not installed", 3: "Nothing was installed",
	} {
		w := newWorld()
		for _, a := range threeApps()[:spoiled] {
			w.downloads.Fail[a.Package.URL] = errBroken
		}
		v := w.install(t, w.link(t), &user{}, threeApps()...)
		same(t, "the title", v.Title, want)
		// An AppLoad that was open lists a new app only after its Reload button.
		same(t, want+": Reload is told", strings.Contains(v.Lead, "press Reload"), spoiled < len(threeApps()))
	}
	same(t, "a full tablet needs no log", noRoom(t).ShowLog, false)
}

func noRoom(t *testing.T) application.Verdict {
	t.Helper()
	w := newWorld()
	w.tablet.Free = 1
	return w.install(t, w.link(t), &user{}, []domain.App{app("inkgem", "1.3.1")}...)
}
