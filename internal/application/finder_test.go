package application_test

import (
	"context"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/standin"
)

// away is a known tablet with Wi-Fi access on and no cable.
func away(t *testing.T) (*world, application.Known) {
	t.Helper()
	w := newWorld()
	w.onWiFi(t).Close()
	return w, w.known.All[0]
}

func TestTheLastAddressFirst(t *testing.T) {
	t.Parallel()
	w, known := away(t)
	l, err := w.finder.Find(t.Context(), known, func() { t.Error("it searched for a tablet that answers") })
	fails(t, "finding", err, nil)
	same(t, "the address", l.Address(), wifiAddress)
}

func TestAnAddressThatChanged(t *testing.T) {
	t.Parallel()
	const moved = "192.168.1.201"
	w, known := away(t)
	w.net.Put(wifiAddress, nil)
	w.net.Put(moved, w.tablet)
	searched := false
	l, err := w.finder.Find(t.Context(), known, func() { searched = true })
	fails(t, "finding", err, nil)
	same(t, "the window was told of the search", searched, true)
	same(t, "the address", l.Address(), moved)
	same(t, "the address remembered", w.known.All[0].Address, moved)
}

func TestNotFound(t *testing.T) {
	t.Parallel()
	w, known := away(t)
	w.net.Put(wifiAddress, nil)
	_, err := w.finder.Find(t.Context(), known, func() {})
	fails(t, "a tablet that sleeps", err, application.ErrNotFound)
	known.Address = ""
	_, err = w.finder.Find(t.Context(), known, func() {})
	fails(t, "one never met over Wi-Fi", err, application.ErrNotFound)
	_, err = w.finder.Find(stopped(t), known, func() {})
	fails(t, "a search called off", err, context.Canceled)
}

func TestAStrangerAtTheAddress(t *testing.T) {
	t.Parallel()
	w, known := away(t)
	stranger := standin.NewTablet(w.clock)
	stranger.Identity, stranger.WiFiOn = "SHA256:stranger", true
	w.net.Put(wifiAddress, stranger)
	before := len(w.net.Journal())
	_, err := w.finder.Find(t.Context(), known, func() {})
	fails(t, "a stranger", err, application.ErrStranger)
	same(t, "logins tried on it", len(w.net.Journal()), before)
	same(t, "connections made to it", stranger.Connections(), 0)
}

func TestATabletAmongStrangers(t *testing.T) {
	t.Parallel()
	w, known := away(t)
	stranger := standin.NewTablet(w.clock)
	stranger.Identity, stranger.WiFiOn = "SHA256:stranger", true
	w.net.Put(wifiAddress, stranger) // it was given the tablet's old address
	w.net.Put("192.168.1.2", stranger)
	unmet := known
	unmet.Identity = "SHA256:asleep"
	unmet.Address = ""
	_, err := w.finder.Find(t.Context(), unmet, func() {})
	fails(t, "a tablet that is not there", err, application.ErrNotFound)

	w.net.Put("192.168.1.201", w.tablet)
	l, err := w.finder.Find(t.Context(), known, func() {})
	fails(t, "finding", err, nil)
	same(t, "the address", l.Address(), "192.168.1.201")
	same(t, "connections made to the stranger", stranger.Connections(), 0)
}

func TestFindingThatBreaks(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		spoil func(*world)
		want  error
	}{
		"no key":                   {func(w *world) { w.keys.Key = nil }, application.ErrNeedsPassword},
		"a key it does not know":   {func(w *world) { w.tablet.Keys = nil }, application.ErrNeedsPassword},
		"a key that is unreadable": {func(w *world) { w.keys.Fail["Load"] = errBroken }, errBroken},
		"a login that breaks":      {func(w *world) { w.net.Fail["WithKey"] = errBroken }, errBroken},
		"a record not written":     {func(w *world) { w.known.Fail["Save"] = errBroken }, errBroken},
		"networks not read":        {func(w *world) { w.net.Put(wifiAddress, nil); w.net.Fail["Own"] = errBroken }, errBroken},
	} {
		w, known := away(t)
		c.spoil(w)
		_, err := w.finder.Find(t.Context(), known, func() {})
		fails(t, name, err, c.want)
		same(t, "connections left open after "+name, w.tablet.Connections(), 0)
	}
}
