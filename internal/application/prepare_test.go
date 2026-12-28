package application_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

func (w *world) plan(t *testing.T, l *application.Link) application.Plan {
	t.Helper()
	plan, err := w.preparer.Plan(t.Context(), l, sets())
	fails(t, "planning", err, nil)
	return plan
}

func (w *world) prepare(t *testing.T, l *application.Link) application.Verdict {
	t.Helper()
	return w.preparer.Prepare(t.Context(), l, w.plan(t, l), func(application.Stage) {})
}

// stockIsBack checks that the tablet runs its own interface, up and without AppLoad.
func stockIsBack(t *testing.T, after string, d *standin.Tablet) {
	t.Helper()
	if d.Hooked || d.Down {
		t.Errorf("after %s the stock interface is not back: hooked %v, down %v", after, d.Hooked, d.Down)
	}
}

func TestTheStepsInOrder(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	plan := w.plan(t, l)
	same(t, "changes the user is shown", len(plan.Changes()), 3)
	var told []application.Stage
	v := w.preparer.Prepare(t.Context(), l, plan, func(s application.Stage) { told = append(told, s) })
	same(t, "it worked", v.Good, true)
	list(t, "what was done to the tablet", w.tablet.Journal()[1:],
		"step stock", "sent xovi", "step xovi", "sent AppLoad", "step appload", "step table", "step start", "step autostart")
	if !slices.Equal(told, plan.Stages()) {
		t.Errorf("the window was told %q of %q", told, plan.Stages())
	}
	same(t, "AppLoad runs", w.tablet.Hooked, true)
	same(t, "prepared for", w.known.All[0].PreparedFor, w.tablet.Software)
	same(t, "files left on the computer", len(w.downloads.Folder), 0)
	route, err := application.RouteOf(t.Context(), l)
	fails(t, "choosing the route", err, nil)
	same(t, "the route now", route, domain.RouteApps)
}

func TestAPreparedTabletIsLeft(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Prepared().Autostart = ""
	// Prepared by hand on software that no set covers: what runs is kept.
	w.tablet.Software = "3.40.0.1"
	l := w.link(t)
	v := w.prepare(t, l)
	same(t, "it worked", v.Good, true)
	list(t, "what was done to the tablet", w.tablet.Journal()[1:], "step autostart")

	plan := w.plan(t, l)
	same(t, "changes still to make", len(plan.Changes())+len(plan.Stages()), 0)
}

func TestAWrongChecksumStops(t *testing.T) {
	t.Parallel()
	for _, altered := range []domain.File{sets()[0].Xovi, sets()[0].AppLoad} {
		w := newWorld()
		l := w.link(t)
		w.downloads.Altered[altered.URL] = true
		v := w.prepare(t, l)
		same(t, "it worked", v.Good, false)
		same(t, "changes to the tablet beyond the key", len(w.tablet.Journal()), 1)
		same(t, "files left on the computer", len(w.downloads.Folder), 0)
	}
}

func TestUntestedSoftwareIsLeft(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Software = "3.30.0.1"
	_, err := w.preparer.Plan(t.Context(), w.link(t), sets())
	var untested application.Untested
	if !errors.As(err, &untested) || !strings.Contains(err.Error(), "3.30.0.1") || !strings.Contains(err.Error(), "3.29") {
		t.Errorf("untested software was answered with %v", err)
	}
}

func TestAppLoadIsProved(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	looks := 0
	w.tablet.Before["Interface"] = func() error { looks++; return nil }
	same(t, "it worked", w.prepare(t, l).Good, true)
	same(t, "looks, one a second for 20 seconds", looks, 21)

	for name, spoil := range map[string]func(*world){
		"a restart after 15 seconds": func(w *world) { w.tablet.CrashAfter = 15 * time.Second },
		"an interface that is down": func(w *world) {
			w.tablet.Before["Interface"] = func() error { w.tablet.Down = true; return nil }
		},
	} {
		w := newWorld()
		l := w.link(t)
		spoil(w)
		v := w.prepare(t, l)
		same(t, "it worked with "+name, v.Good, false)
		same(t, "AppLoad proved with "+name, result(t, v, string(application.StageStart)).OK, false)
		same(t, "the autostart after "+name, w.tablet.Autostart, "")
	}
}

func TestEveryFailureRestoresStock(t *testing.T) {
	t.Parallel()
	for step, stage := range map[application.Step]application.Stage{
		application.StepXovi: application.StageXovi, application.StepAppLoad: application.StageAppLoad,
		application.StepTable: application.StageTable, application.StepStart: application.StageStart,
		application.StepAutostart: application.StageAutostart,
	} {
		for how, spoil := range map[string]func(*standin.Tablet){
			"fails": func(d *standin.Tablet) { d.Fails[step] = true },
			"hangs": func(d *standin.Tablet) { d.Hangs[step] = true },
		} {
			w := newWorld()
			l := w.link(t)
			spoil(w.tablet)
			v := w.prepare(t, l)
			name := string(step) + " that " + how
			same(t, "it worked with "+name, v.Good, false)
			same(t, "the step blamed for "+name, result(t, v, string(stage)).OK, false)
			same(t, "stock reported after "+name, result(t, v, string(application.StageStock)).OK, true)
			stockIsBack(t, name, w.tablet)
			same(t, "prepared for", w.known.All[0].PreparedFor, "")
			same(t, "it was given up on", slices.Contains(w.tablet.Journal(), "abandoned "+string(step)), how == "hangs")
		}
	}
}

func TestStockThatDoesNotComeBack(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	w.tablet.Fails[application.StepStock] = true
	v := w.prepare(t, l)
	same(t, "stock reported", result(t, v, string(application.StageStock)).OK, false)
	same(t, "xovi installed under a running interface", w.tablet.Xovi, false)

	w = newWorld()
	l = w.link(t)
	w.tablet.Fails[application.StepTable] = true
	w.tablet.Before["Interface"] = func() error { w.tablet.Down = true; return nil }
	v = w.prepare(t, l)
	same(t, "stock reported while it is down", result(t, v, string(application.StageStock)).OK, false)
	if !strings.Contains(v.Lead, "could not see") {
		t.Errorf("the user is told %q", v.Lead)
	}
}

func TestALostConnection(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"Software", "Preparation", "Send", "Begin", "Outcome", "Interface"} {
		for when, hooks := range map[string]func(*standin.Tablet) map[string]func() error{
			"before": func(d *standin.Tablet) map[string]func() error { return d.Before },
			"after":  func(d *standin.Tablet) map[string]func() error { return d.After },
		} {
			w := newWorld()
			l := w.link(t)
			hooks(w.tablet)[method] = once(application.ErrLost)
			v := w.prepare(t, l)
			same(t, "it worked with the connection lost "+when+" "+method, v.Good, true)
			begun := 0
			for _, line := range w.tablet.Journal() {
				if line == "step xovi" {
					begun++
				}
			}
			same(t, "times xovi was installed", begun, 1)
		}
	}
}

func TestAConnectionThatStaysLost(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	w.tablet.After["Begin"] = func() error {
		w.net.Put(domain.CableAddress, nil)
		return application.ErrLost
	}
	v := w.prepare(t, l)
	same(t, "it worked", v.Good, false)
	same(t, "stock reported", result(t, v, string(application.StageStock)).OK, false)

	w = newWorld()
	l = w.link(t)
	w.tablet.Before["Software"] = func() error { w.tablet.Identity = "another"; return application.ErrLost }
	_, err := w.preparer.Plan(t.Context(), l, sets())
	fails(t, "another device after the loss", err, application.ErrStranger)
}

// TestTheCableThatCameOut: the tablet is reached over Wi-Fi instead, once access there was turned on.
func TestTheCableThatCameOut(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	if _, err := w.connect.AllowWiFi(t.Context(), l); err != nil {
		t.Fatal(err)
	}
	w.tablet.Before["Software"] = once(application.ErrLost)
	w.net.Put(domain.CableAddress, nil)
	if _, err := application.ReadFacts(t.Context(), l); err != nil {
		t.Fatal(err)
	}
	same(t, "it is on the cable", l.OnCable(), false)
}

// TestAStrangerAtTheOldAddress: with the cable out, whoever has the tablet's old address is passed over.
func TestAStrangerAtTheOldAddress(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	l.Known.Address = "192.168.1.60"
	other := standin.NewTablet(w.clock)
	other.Identity, other.WiFiOn = "another", true
	w.net.Put(l.Known.Address, other)
	w.tablet.Before["Software"] = func() error {
		w.net.Put(domain.CableAddress, nil)
		return application.ErrLost
	}
	_, err := application.ReadFacts(t.Context(), l)
	fails(t, "nothing but a stranger", err, application.ErrLost)
	same(t, "logins at the stranger", other.Connections(), 0)
}

func TestTheAutostartComesLast(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	same(t, "it worked", w.prepare(t, l).Good, true)
	done := w.tablet.Journal()
	same(t, "the last step", done[len(done)-1], "step autostart")
	same(t, "it is for", w.tablet.Autostart, w.tablet.Software)
}

func TestStartingAppLoad(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Prepared().Hooked = false
	l := w.link(t)
	same(t, "it worked", w.preparer.StartAppLoad(t.Context(), l).Good, true)
	same(t, "AppLoad runs", w.tablet.Hooked, true)

	w.tablet.Hooked = false
	w.tablet.Fails[application.StepStart] = true
	v := w.preparer.StartAppLoad(t.Context(), l)
	same(t, "it worked when it fails", v.Good, false)
	stockIsBack(t, "a start that fails", w.tablet)
}

func TestPreparingThatBreaks(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"Software", "Preparation"} {
		w := newWorld()
		l := w.link(t)
		w.tablet.Before[method] = always(errBroken)
		_, err := w.preparer.Plan(t.Context(), l, sets())
		fails(t, method, err, errBroken)
	}
	for _, method := range []string{"Send", "Begin", "Outcome", "Interface"} {
		w := newWorld()
		l := w.link(t)
		plan := w.plan(t, l)
		w.tablet.Before[method] = always(errBroken)
		same(t, "it worked without "+method, w.preparer.Prepare(t.Context(), l, plan, func(application.Stage) {}).Good, false)
	}
	// The second look at the interface breaks, not the first.
	w := newWorld()
	l := w.link(t)
	looks := 0
	w.tablet.Before["Interface"] = func() error {
		if looks++; looks == 2 {
			return errBroken
		}
		return nil
	}
	same(t, "it worked without the second look", w.prepare(t, l).Good, false)
}

func TestWaitingThatBreaks(t *testing.T) {
	t.Parallel()
	for name, spoil := range map[string]func(*world){
		"waiting for a step": func(w *world) { w.tablet.After["Begin"] = func() error { w.clock.Err = errBroken; return nil } },
		"watching AppLoad":   func(w *world) { w.tablet.After["Interface"] = func() error { w.clock.Err = errBroken; return nil } },
		"asking after a step": func(w *world) {
			w.tablet.After["Begin"] = func() error { w.tablet.Before["Outcome"] = always(errBroken); return nil }
		},
	} {
		w := newWorld()
		l := w.link(t)
		spoil(w)
		same(t, "it worked with a fault in "+name, w.prepare(t, l).Good, false)
	}
}

func TestLeavingWhileTheConnectionIsLost(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	ctx, leave := context.WithCancel(t.Context())
	w.tablet.Before["Software"] = func() error { leave(); return application.ErrLost }
	_, err := w.preparer.Plan(ctx, l, sets())
	fails(t, "leaving", err, context.Canceled)
}

func TestARecordThatIsNotWritten(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	w.known.Fail["Save"] = errBroken
	v := w.prepare(t, l)
	same(t, "the tablet is ready all the same", v.Good, true)
	same(t, "the user is told", strings.Contains(v.Lead, errBroken.Error()), true)
}

func TestCallingOffTheDownload(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	plan := w.plan(t, l)
	ctx, stop := context.WithCancel(t.Context())
	w.downloads.Fetching = func(string) { stop() }
	v := w.preparer.Prepare(ctx, l, plan, func(application.Stage) {})
	same(t, "it worked", v.Good, false)
	same(t, "changes to the tablet beyond the key", len(w.tablet.Journal()), 1)
}
