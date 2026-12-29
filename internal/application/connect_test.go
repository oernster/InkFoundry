package application_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

func TestTheCableIsLookedFor(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.net.Put(domain.CableAddress, nil)
	looks := 0
	w.clock.Woke = func(slept time.Duration) {
		same(t, "the pause between looks", slept, 2*time.Second)
		if looks++; looks == 3 {
			w.net.Put(domain.CableAddress, w.tablet)
		}
	}
	told := 0
	news, err := w.connect.WatchCable(t.Context(), func(application.News) { told++ })
	fails(t, "watching", err, nil)
	same(t, "the identity found", news.Identity, w.tablet.Identity)
	same(t, "looks told to the window", told, 4)
}

func TestWhatToCheck(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.net.Put(domain.CableAddress, nil)
	began := w.clock.Now()
	var first time.Duration
	_, err := w.connect.WatchCable(t.Context(), func(n application.News) {
		if n.Check && first == 0 {
			first = w.clock.Now().Sub(began)
			w.net.Put(domain.CableAddress, w.tablet)
		}
	})
	fails(t, "watching", err, nil)
	same(t, "when the user is told what to check", first, 30*time.Second)
}

func TestLeavingTheConnectScreen(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.net.Put(domain.CableAddress, nil)
	_, err := w.connect.WatchCable(stopped(t), func(application.News) {})
	if err == nil {
		t.Error("the look went on after it was called off")
	}
	w.net.Put(domain.CableAddress, w.tablet)
	w.known.Fail["Load"] = errBroken
	_, err = w.connect.WatchCable(t.Context(), func(application.News) {})
	fails(t, "a record that cannot be read", err, errBroken)
}

func TestAWrongPassword(t *testing.T) {
	t.Parallel()
	w := newWorld()
	_, err := w.connect.OpenWithPassword(t.Context(), domain.CableAddress, w.tablet.Identity, "another")
	fails(t, "a wrong password", err, application.ErrRefused)
	same(t, "changes to the tablet", len(w.tablet.Journal()), 0)
	w.link(t) // the user tries again
}

func TestThePasswordIsNotToldToTheLog(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.link(t)
	_, err := w.connect.OpenWithPassword(t.Context(), domain.CableAddress, "another", password)
	if all := strings.Join(w.log.Lines, " ") + err.Error(); strings.Contains(all, password) {
		t.Errorf("the password was given away in %q", all)
	}
}

func TestAnotherDeviceIsLeftAlone(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Model = "reMarkable 2.0"
	_, err := w.connect.OpenWithPassword(t.Context(), domain.CableAddress, w.tablet.Identity, password)
	var wrong application.WrongDevice
	if !errors.As(err, &wrong) || !strings.Contains(err.Error(), "reMarkable 2.0") {
		t.Errorf("another device was answered with %v", err)
	}
	same(t, "changes to it", len(w.tablet.Journal()), 0)
	same(t, "keys made", w.keys.Made, 0)
	same(t, "tablets recorded", len(w.known.All), 0)
	same(t, "connections left open", w.tablet.Connections(), 0)
}

func TestOpeningWithTheKey(t *testing.T) {
	t.Parallel()
	w := newWorld()
	open := func() error {
		l, err := w.connect.OpenWithKey(t.Context(), domain.CableAddress, w.tablet.Identity)
		if err == nil {
			same(t, "the address", l.Address(), domain.CableAddress)
			l.Close()
		}
		return err
	}
	fails(t, "with no key", open(), application.ErrNeedsPassword)
	w.link(t).Close()
	fails(t, "with the key", open(), nil)
	w.tablet.Keys = nil
	fails(t, "after a reset", open(), application.ErrNeedsPassword)
	w.net.Fail["WithKey"] = application.ErrNoAnswer
	fails(t, "with nothing there", open(), application.ErrNoAnswer)
	w.keys.Fail["Load"] = errBroken
	fails(t, "with a key that cannot be read", open(), errBroken)
	same(t, "connections left open", w.tablet.Connections(), 0)
}

func TestConnectingThatBreaks(t *testing.T) {
	t.Parallel()
	for name, spoil := range map[string]func(*world){
		"reading the model":     func(w *world) { w.tablet.Before["Model"] = always(errBroken) },
		"adding the key":        func(w *world) { w.tablet.Before["AddKey"] = always(errBroken) },
		"reading the key":       func(w *world) { w.keys.Fail["Load"] = errBroken },
		"making the key":        func(w *world) { w.keys.Fail["Create"] = errBroken },
		"reading the record":    func(w *world) { w.known.Fail["Load"] = errBroken },
		"recording the tablet":  func(w *world) { w.known.Fail["Save"] = errBroken },
		"logging in by the key": func(w *world) { w.net.Fail["WithKey"] = errBroken },
	} {
		w := newWorld()
		spoil(w)
		_, err := w.connect.OpenWithPassword(t.Context(), domain.CableAddress, w.tablet.Identity, password)
		fails(t, name, err, errBroken)
		same(t, "connections left open after "+name, w.tablet.Connections(), 0)
	}
}
