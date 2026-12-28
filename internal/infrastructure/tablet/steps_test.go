package tablet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

const lookEvery = 200 * time.Millisecond

// ended waits for a step and gives its outcome.
func ended(t *testing.T, tablet application.Tablet, run string, step application.Step) application.Outcome {
	t.Helper()
	var so application.Outcome
	eventually(t, "the step "+string(step)+" ended", func() bool {
		// Each look starts a shell of its own, so it is not asked without a pause.
		time.Sleep(lookEvery)
		var err error
		so, err = tablet.Outcome(t.Context(), run, step)
		must(t, err)
		return so == application.OutcomeDone || so == application.OutcomeFailed
	})
	return so
}

func (w *world) step(tablet application.Tablet, run string, step application.Step) application.Outcome {
	w.t.Helper()
	must(w.t, tablet.Begin(w.t.Context(), run, step))
	return ended(w.t, tablet, run, step)
}

// steps runs several that must all work.
func (w *world) steps(tablet application.Tablet, run string, steps ...application.Step) {
	w.t.Helper()
	for _, step := range steps {
		if so := w.step(tablet, run, step); so != application.OutcomeDone {
			w.t.Fatalf("the step %s ended in %v: %s", step, so, w.log.all())
		}
	}
}

func (w *world) sendParts(tablet application.Tablet) {
	w.t.Helper()
	must(w.t, tablet.Send(w.t.Context(), application.PartXovi, xoviArchive(w.t)))
	must(w.t, tablet.Send(w.t.Context(), application.PartAppLoad, apploadArchive(w.t)))
}

func (w *world) preparation(tablet application.Tablet) domain.Preparation {
	w.t.Helper()
	so, err := tablet.Preparation(w.t.Context())
	must(w.t, err)
	return so
}

const (
	hooks  = "home/xovi/extensions.d/appload.so"
	stager = "home/xovi/exthome/appload/.inkfoundry-appload.so"
	guards = "run/xochitl.service.d/99-inkfoundry-watch.conf"
)

func TestThePreparationOnAShell(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	so, err := tablet.Outcome(t.Context(), "one", application.StepStock)
	must(t, err)
	same(t, "a step that was never begun", so, application.OutcomeNone)

	w.sendParts(tablet)
	w.steps(tablet, "one", application.StepStock, application.StepXovi, application.StepAppLoad)
	same(t, "the broker is switched on", w.has("home/xovi/extensions.d/xovi-message-broker.so"), true)
	same(t, "the shims are there", w.has("home/xovi/exthome/appload/shims/qtfb-shim.so"), true)
	// Three presses of the power button now must not start hooks that have no table.
	same(t, "AppLoad waits outside xovi's reach", w.has(stager) && !w.has(hooks), true)
	same(t, "a tablet half way", w.preparation(tablet), domain.Preparation{})

	w.steps(tablet, "one", application.StepTable)
	same(t, "the table", strings.TrimSpace(w.read("home/xovi/exthome/qt-resource-rebuilder/hashtab")), "table")
	same(t, "the interface after the table", strings.TrimSpace(w.read("state")), "active")

	w.steps(tablet, "one", application.StepStart)
	same(t, "a prepared tablet", w.preparation(tablet), domain.Preparation{Installed: true, Running: true})
	same(t, "the guard is taken away", w.has(guards), false)
	same(t, "the hold is let go", strings.TrimSpace(w.read("power/wake_unlock")), "inkfoundry-step")

	// Preparing again takes AppLoad out of use first.
	w.sendParts(tablet)
	w.steps(tablet, "two", application.StepStock, application.StepXovi)
	same(t, "AppLoad is staged again", w.has(stager) && !w.has(hooks), true)
	w.steps(tablet, "two", application.StepAppLoad, application.StepTable, application.StepStart)
	same(t, "a tablet prepared twice", w.preparation(tablet).Running, true)

	if so := w.step(tablet, "two", application.StepRemoveXovi); so != application.OutcomeFailed || !w.has("home/xovi/start") {
		t.Errorf("xovi was removed while in use (%v)", so)
	}
	w.put("home/.config/sample/note", "kept")
	w.steps(tablet, "three", application.StepStock, application.StepRemoveAutostart, application.StepRemoveXovi)
	same(t, "xovi after its removal", w.has("home/xovi"), false)
	same(t, "a note after it", w.read("home/.config/sample/note"), "kept")
	left, err := os.ReadDir(w.path("work"))
	must(t, err)
	for _, one := range left {
		if one.IsDir() && one.Name() != autostartFolder {
			t.Errorf("a step left the folder %s", one.Name())
		}
	}
}

// ready gives a tablet with everything but the table and the start.
func ready(t *testing.T) (*world, application.Tablet) {
	t.Helper()
	w := newWorld(t)
	tablet := w.open()
	w.sendParts(tablet)
	w.steps(tablet, "ready", application.StepXovi, application.StepAppLoad)
	return w, tablet
}

func TestATableThatIsNotMade(t *testing.T) {
	t.Parallel()
	for fault, says := range map[string]string{"table-dies": "the interface ended", "table-hangs": "not written in time"} {
		w, tablet := ready(t)
		w.put(fault, "")
		same(t, fault, w.step(tablet, "one", application.StepTable), application.OutcomeFailed)
		same(t, fault+": the interface runs", strings.TrimSpace(w.read("state")), "active")
		same(t, fault+": a table", w.has("home/xovi/exthome/qt-resource-rebuilder/hashtab"), false)
		if !strings.Contains(w.log.all(), says) {
			t.Errorf("%s: the log does not say why: %s", fault, w.log.all())
		}
	}
}

func TestAStartThatDoesNotHold(t *testing.T) {
	t.Parallel()
	for name, fault := range map[string]func(w *world){
		"it does not suit the interface": func(w *world) { w.put("journal", journal+"Couldn't resolve the hashed identifier 7\n") },
		"it did not load":                func(w *world) { w.put("journal", "nothing\n") },
		"the interface crashes": func(w *world) {
			w.put("home/xovi/start", startXovi+"sleep 0.02\nsystemctl stop xochitl\n")
		},
		"it starts again": func(w *world) {
			w.put("home/xovi/start", startXovi+"(sleep 0.3; systemctl restart xochitl) > /dev/null 2>&1 &\n")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w, tablet := ready(t)
			w.dialer.layout.watchLooks = 10
			w.steps(tablet, "one", application.StepTable)
			tablet = w.open()
			fault(w)
			same(t, "the start", w.step(tablet, "one", application.StepStart), application.OutcomeFailed)
			same(t, "AppLoad is out of xovi's reach", w.has(stager) && !w.has(hooks), true)
			same(t, "the guard is taken away", w.has(guards), false)
			seen, err := tablet.Interface(t.Context())
			must(t, err)
			same(t, "the interface runs", seen.Up, true)
			same(t, "AppLoad is in it", seen.AppLoad, false)
		})
	}
}

func TestAStepThatIsAbandoned(t *testing.T) {
	t.Parallel()
	w, _ := ready(t)
	w.put("table-hangs", "")
	w.dialer.layout.tableLooks = 1000
	tablet := w.open()
	must(t, tablet.Begin(t.Context(), "one", application.StepTable))
	eventually(t, "the interface was stopped", func() bool { return strings.TrimSpace(w.read("state")) == "inactive" })
	so, err := tablet.Outcome(t.Context(), "one", application.StepTable)
	must(t, err)
	same(t, "a step under way", so, application.OutcomeRunning)
	// It goes on without the connection that began it.
	w.cut()
	tablet = w.open()
	so, err = tablet.Outcome(t.Context(), "one", application.StepTable)
	must(t, err)
	same(t, "the step after a lost connection", so, application.OutcomeRunning)
	must(t, tablet.Abandon(t.Context(), "one", application.StepTable))
	same(t, "the step after it was abandoned", ended(t, tablet, "one", application.StepTable), application.OutcomeFailed)
	same(t, "the interface", strings.TrimSpace(w.read("state")), "active")
	must(t, tablet.Abandon(t.Context(), "one", application.StepTable))
}

func TestAStepThatDied(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.put("work/one.table.begun", "")
	so, err := w.open().Outcome(t.Context(), "one", application.StepTable)
	must(t, err)
	same(t, "a step with no outcome", so, application.OutcomeFailed)
	if _, err := w.open().Outcome(t.Context(), "../one", application.StepTable); err == nil {
		t.Error("a run that is a path was accepted")
	}
	if err := w.open().Begin(t.Context(), "one", "reboot"); err != nil {
		t.Fatal(err)
	}
	same(t, "a step that is none", ended(t, w.open(), "one", "reboot"), application.OutcomeFailed)
}

func TestTheAutostart(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	// With nothing to take out, the system partition is not opened.
	w.steps(tablet, "one", application.StepRemoveAutostart)
	// The real installer names the tablet's own folders, which are not here: it is put on the
	// tablet and refuses before it changes anything.
	same(t, "the autostart where xovi is not", w.step(tablet, "one", application.StepAutostart), application.OutcomeFailed)
	if !strings.Contains(w.log.all(), "xovi is not installed") {
		t.Errorf("the installer did not run: %s", w.log.all())
	}
	for _, name := range []string{"install.sh", "start.sh", "xovi-autostart.service"} {
		text, err := autostart.ReadFile(autostartFolder + "/" + name)
		must(t, err)
		same(t, name+" arrived whole", w.read("home/xovi-autostart/"+name) == string(text), true)
		if strings.Contains(string(text), "\r") {
			t.Errorf("%s has the line ends of Windows", name)
		}
	}
	if strings.Contains(stepsScript, "\r") {
		t.Error("steps.sh has the line ends of Windows")
	}
}

// TestTheLayoutIsTheTablets pins the real folders: a test's own must never be shipped.
func TestTheLayoutIsTheTablets(t *testing.T) {
	t.Parallel()
	l := NewDialer(&records{}).layout
	same(t, "the apps", l.apps("x"), "/home/root/xovi/exthome/appload/x")
	same(t, "the keys", l.keys(), "/home/root/.ssh/authorized_keys")
	same(t, "the settings", l.settings("x"), "/home/root/.config/x/settings.json")
	same(t, "the program", l.xochitl, "/usr/bin/xochitl")
	if filepath.ToSlash(l.preload) != l.xovi("xovi.so") {
		t.Errorf("the table is made with %s", l.preload)
	}
	if steady().beat >= 30*time.Second {
		t.Error("the hold ends before it is renewed")
	}
}
