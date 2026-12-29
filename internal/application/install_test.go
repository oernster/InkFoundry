package application_test

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

func threeApps() []domain.App {
	return []domain.App{app("inkgem", "1.3.1"), app("inkcosmos", "1.4.0"), app("inkmatter", "1.2.0")}
}

func TestInstallingThree(t *testing.T) {
	t.Parallel()
	w, u := newWorld(), &user{}
	w.tablet.Give("inkgem", "1.3.0")
	v := w.install(t, w.link(t), u, threeApps()...)
	same(t, "it worked", v.Good, true)
	for _, a := range threeApps() {
		same(t, a.ID, w.tablet.Version(a.ID), a.Version)
	}
	same(t, "the words for an update", result(t, v, "The inkgem").Words, "updated from 1.3.0 to 1.3.1")
	same(t, "the words for a new one", result(t, v, "The inkcosmos").Words, "1.4.0 installed")
	same(t, "files left on the computer", len(w.downloads.Folder), 0)
	last := u.progress[len(u.progress)-1]
	same(t, "the progress ends whole", last.Copying && last.Done == last.Total, true)
}

func TestNoRoom(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Free = 250
	l := w.link(t)
	v := w.install(t, l, &user{}, threeApps()...)
	same(t, "it worked", v.Good, false)
	same(t, "changes to the tablet beyond the key", len(w.tablet.Journal()), 1)
	same(t, "files fetched", len(w.downloads.Fetched), 0)

	short := application.NoRoom{Needed: 671_000_001, Free: 510_000_000}
	same(t, "what is short", short.Short(), 261_000_001)
	same(t, "the words", short.Error(), "672 MB are needed, besides 100 MB that are kept free for your documents and for what the apps save. 510 MB are free, so 262 MB are missing")

	// The last byte that may be taken, then one more.
	const mb = 1_000_000
	apps := []domain.App{{Room: 40 * mb}, {Room: 60 * mb}}
	fails(t, "an install that leaves just enough", application.Fits(200*mb, apps), nil)
	fails(t, "one that does not", application.Fits(200*mb-1, apps), application.NoRoom{Needed: 100 * mb, Free: 200*mb - 1})
}

func TestCheckedBeforeCopying(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	w.tablet.Before["Hold"] = func() error {
		same(t, "packages fetched before the first copy", len(w.downloads.Fetched), 3)
		return nil
	}
	same(t, "it worked", w.install(t, l, &user{}, threeApps()...).Good, true)
}

func TestAPackageThatDiffers(t *testing.T) {
	t.Parallel()
	w := newWorld()
	apps := threeApps()
	w.downloads.Altered[apps[1].Package.URL] = true
	v := w.install(t, w.link(t), &user{}, apps...)
	same(t, "it worked", v.Good, false)
	same(t, "the app is blamed", result(t, v, "The inkcosmos").OK, false)
	same(t, "it was kept off the tablet", w.tablet.Version("inkcosmos"), "")
	same(t, "the others are there", w.tablet.Version("inkmatter"), "1.2.0")
	same(t, "files left on the computer", len(w.downloads.Folder), 0)
}

func TestACutConnection(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"FreeRoom", "Installed", "Open", "Hold", "Held", "Swap"} {
		w := newWorld()
		w.tablet.Give("inkcosmos", "1.3.0")
		l := w.link(t)
		w.tablet.After[method] = once(application.ErrLost)
		same(t, "it worked with a cut after "+method, w.install(t, l, &user{}, threeApps()[1]).Good, true)
		same(t, "the version after "+method, w.tablet.Version("inkcosmos"), "1.4.0")
	}
	// The cable is pulled halfway through the copy and stays out.
	w := newWorld()
	w.tablet.Give("inkcosmos", "1.3.0")
	l := w.link(t)
	w.tablet.After["Hold"] = func() error {
		w.net.Put(domain.CableAddress, nil)
		return application.ErrLost
	}
	v := w.install(t, l, &user{}, threeApps()[1])
	same(t, "it worked with no cable", v.Good, false)
	same(t, "the version from before", w.tablet.Version("inkcosmos"), "1.3.0")
	if words := result(t, v, "The inkcosmos").Words; strings.Contains(words, "\n") {
		t.Errorf("the verdict breaks its line: %q", words)
	}
}

func TestACopyThatDiffers(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Give("inkgem", "1.3.0")
	l := w.link(t)
	w.tablet.Before["Held"] = func() error { w.tablet.HeldApps["inkgem"]["inkgem"] = "damaged"; return nil }
	v := w.install(t, l, &user{}, threeApps()[0])
	same(t, "it worked", v.Good, false)
	same(t, "the version from before", w.tablet.Version("inkgem"), "1.3.0")
	same(t, "the damaged copy is gone", len(w.tablet.HeldApps), 0)
}

func TestAnOpenApp(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		answer  application.Choice
		version string
		next    string
	}{
		"closed":  {application.ChoiceClosed, "1.3.1", "1.4.0"},
		"skipped": {application.ChoiceSkip, "1.3.0", "1.4.0"},
		"stopped": {application.ChoiceStop, "1.3.0", ""},
	} {
		w := newWorld()
		w.tablet.Give("inkgem", "1.3.0")
		w.tablet.OpenApps["inkgem"] = true
		l := w.link(t)
		u := &user{}
		u.answer = func(domain.App) application.Choice {
			// The first time the user says so without having closed it.
			w.tablet.OpenApps["inkgem"] = c.answer != application.ChoiceClosed || len(u.asked) < 2
			return c.answer
		}
		v := w.install(t, l, u, threeApps()[:2]...)
		same(t, "the version when "+name, w.tablet.Version("inkgem"), c.version)
		same(t, "the next app when "+name, w.tablet.Version("inkcosmos"), c.next)
		same(t, "it worked when "+name, v.Good, name == "closed")
	}
}

func TestAnAppOpenedDuringTheCopy(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Give("inkgem", "1.3.0")
	l := w.link(t)
	w.tablet.After["Held"] = func() error { w.tablet.OpenApps["inkgem"] = true; return nil }
	u := &user{answer: func(domain.App) application.Choice { return application.ChoiceSkip }}
	same(t, "it worked when skipped", w.install(t, l, u, threeApps()[0]).Good, false)
	same(t, "times the user was asked", len(u.asked), 1)
	same(t, "the version from before", w.tablet.Version("inkgem"), "1.3.0")
	same(t, "the copy is gone", len(w.tablet.HeldApps), 0)

	w.tablet.OpenApps["inkgem"] = false
	u.answer = func(domain.App) application.Choice {
		w.tablet.OpenApps["inkgem"] = false
		return application.ChoiceClosed
	}
	same(t, "it worked when closed", w.install(t, l, u, threeApps()[0]).Good, true)
	same(t, "the version now", w.tablet.Version("inkgem"), "1.3.1")
}

func TestNotesAreUntouched(t *testing.T) {
	t.Parallel()
	w := newWorld()
	for _, a := range threeApps() {
		w.tablet.Give(a.ID, "1.0.0")
		w.tablet.Settings[a.ID] = "settings of " + a.ID
	}
	notes, settings := maps.Clone(w.tablet.Notes), maps.Clone(w.tablet.Settings)
	same(t, "it worked", w.install(t, w.link(t), &user{}, threeApps()...).Good, true)
	same(t, "the notes", maps.Equal(notes, w.tablet.Notes), true)
	same(t, "the settings", maps.Equal(settings, w.tablet.Settings), true)
}

func TestOneFailureOfThree(t *testing.T) {
	t.Parallel()
	w := newWorld()
	apps := threeApps()
	w.downloads.Fail["Unpack "+apps[0].Package.URL] = errBroken
	w.downloads.Fail[apps[1].Package.URL] = errBroken
	v := w.install(t, w.link(t), &user{}, apps...)
	same(t, "the title", v.Title, "2 of 3 apps were not installed")
	same(t, "the third", w.tablet.Version("inkmatter"), "1.2.0")
	same(t, "every app is named", len(v.Results), 3)
}

func TestStopping(t *testing.T) {
	t.Parallel()
	stopAt := func(when func(application.Progress) bool) (*world, application.Verdict) {
		w := newWorld()
		w.tablet.Give("inkgem", "1.3.0")
		l := w.link(t)
		ctx, stop := context.WithCancel(t.Context())
		u := &user{watch: func(p application.Progress) {
			if when(p) {
				stop()
			}
		}}
		return w, w.installer.Install(ctx, l, threeApps(), nil, u)
	}
	w, v := stopAt(func(p application.Progress) bool { return !p.Copying })
	same(t, "it worked, stopped during the first download", v.Good, false)
	same(t, "files fetched", len(w.downloads.Fetched), 1)
	same(t, "changes to the tablet beyond the key", len(w.tablet.Journal()), 1)
	same(t, "every app is named", len(v.Results), 3)

	w, _ = stopAt(func(p application.Progress) bool { return p.Copying })
	same(t, "the app in hand is undone", w.tablet.Version("inkgem"), "1.3.0")
	same(t, "its copy is gone", len(w.tablet.HeldApps), 0)
	same(t, "no other was started", slices.Contains(w.tablet.Journal(), "held inkcosmos"), false)
}

func TestStoppingDuringTheSwap(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	ctx, stop := context.WithCancel(t.Context())
	w.tablet.Before["Swap"] = func() error { stop(); return nil }
	v := w.installer.Install(ctx, l, threeApps(), nil, &user{})
	same(t, "the app in hand is finished", w.tablet.Version("inkgem"), "1.3.1")
	same(t, "no other was started", w.tablet.Version("inkcosmos"), "")
	same(t, "the title", v.Title, "2 of 3 apps were not installed")
}

// TestStopWhileTheTabletIsRead presses Stop before the first download: it ends as a later Stop does.
func TestStopWhileTheTabletIsRead(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"FreeRoom", "Installed"} {
		w := newWorld()
		l := w.link(t)
		ctx, stop := context.WithCancel(t.Context())
		w.tablet.Before[method] = func() error { stop(); return ctx.Err() }
		v := w.installer.Install(ctx, l, threeApps(), nil, &user{})
		same(t, "the title, stopped at "+method, v.Title, "Nothing was installed")
		same(t, "every app is named", len(v.Results), 3)
		same(t, "files fetched", len(w.downloads.Fetched), 0)
		same(t, "changes to the tablet beyond the key", len(w.tablet.Journal()), 1)
	}
}

func TestRepair(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Give("inkgem", "1.3.1")
	w.tablet.Apps["inkgem"]["inkgem"] = "damaged"
	v := w.install(t, w.link(t), &user{}, threeApps()[0])
	same(t, "it worked", v.Good, true)
	same(t, "the binary", w.tablet.Apps["inkgem"]["inkgem"], "inkgem@1.3.1")
	same(t, "the words", result(t, v, "The inkgem").Words, "1.3.1 installed again")
}

func TestInstallingThatBreaks(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"FreeRoom", "Installed", "Open", "Hold", "Held", "Swap"} {
		w := newWorld()
		w.tablet.Give("inkgem", "1.3.0")
		l := w.link(t)
		w.tablet.Before[method] = always(errBroken)
		v := w.install(t, l, &user{}, threeApps()[0])
		same(t, "it worked without "+method, v.Good, false)
		same(t, "the version from before", w.tablet.Version("inkgem"), "1.3.0")
	}
	w := newWorld()
	l := w.link(t)
	w.downloads.Fail["Clear"] = errBroken
	same(t, "it worked though the folder was not cleared", w.install(t, l, &user{}, threeApps()[0]).Good, true)
	same(t, "the log says so", strings.Contains(strings.Join(w.log.Lines, " "), "not cleared"), true)
}
