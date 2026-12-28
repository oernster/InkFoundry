package application_test

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

func (w *world) begin(t *testing.T) application.Visit {
	t.Helper()
	visit, err := w.finder.Begin(t.Context(), func(string, bool) {})
	fails(t, "beginning a visit", err, nil)
	return visit
}

func TestHowAVisitBegins(t *testing.T) {
	t.Parallel()
	w := newWorld()
	same(t, "a computer that knows no tablet", w.begin(t).Route, domain.RouteWelcome)

	w, known := away(t)
	same(t, "a tablet not prepared", w.begin(t).Route, domain.RoutePrepare)

	w.tablet.Prepared()
	w.known.All = []application.Known{{Identity: "one that sleeps"}, known}
	visit := w.begin(t)
	same(t, "a prepared one, second in the record", visit.Route, domain.RouteApps)
	same(t, "it is connected", visit.Link.Address(), wifiAddress)
	same(t, "it is first in the record now", w.known.All[0].Identity, w.tablet.Identity)

	w.net.Put(wifiAddress, nil)
	visit = w.begin(t)
	same(t, "none that answers", visit.Route, domain.RouteConnect)
	fails(t, "the reason", visit.Problem, application.ErrNotFound)
}

func TestAVisitThatBreaks(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"Software", "Preparation"} {
		w, _ := away(t)
		w.tablet.Before[method] = always(errBroken)
		visit := w.begin(t)
		same(t, "the route after "+method, visit.Route, domain.RouteConnect)
		fails(t, "the reason after "+method, visit.Problem, errBroken)
		same(t, "connections left open", w.tablet.Connections(), 0)
	}
	w := newWorld()
	w.known.Fail["Load"] = errBroken
	_, err := w.finder.Begin(t.Context(), func(string, bool) {})
	fails(t, "a record that cannot be read", err, errBroken)
}

// plugged is the computer's own address on the cable's little network.
var plugged = netip.MustParsePrefix("10.11.99.2/27")

func TestTheCableIsTakenFirst(t *testing.T) {
	t.Parallel()
	w, known := away(t)
	w.tablet.Prepared()
	w.net.Nets = append(w.net.Nets, plugged)
	same(t, "with the cable in", w.begin(t).Link.OnCable(), true)
	same(t, "the Wi-Fi address is kept", w.known.All[0].Address, known.Address)

	w.known.All[0].Address = ""
	visit := w.begin(t)
	same(t, "one that has no Wi-Fi access", visit.Link.OnCable(), true)
	same(t, "the cable's address is not taken for a Wi-Fi one", w.known.All[0].Address, "")

	w.net.Put(domain.CableAddress, nil)
	w.known.All[0].Address = wifiAddress
	same(t, "with a cable that brings nothing", w.begin(t).Link.OnCable(), false)
	w.known.All[0].Address = ""
	nets := w.net.Nets
	w.net.Nets = []netip.Prefix{plugged}
	same(t, "with nothing but that cable", w.begin(t).Route, domain.RouteConnect)
	w.net.Nets = nets

	w.net.Put(domain.CableAddress, w.tablet)
	w.keys.Key = &application.Key{Public: "another"}
	visit = w.begin(t)
	same(t, "a tablet that no longer takes the key", visit.Route, domain.RouteConnect)
	fails(t, "the reason", visit.Problem, application.ErrNeedsPassword)
}

func TestACableThatIsAStrangers(t *testing.T) {
	t.Parallel()
	w, _ := away(t)
	other := standin.NewTablet(w.clock)
	other.Identity = "SHA256:another"
	w.net.Put(domain.CableAddress, other)
	w.net.Nets = append(w.net.Nets, plugged)
	same(t, "the known one is found over Wi-Fi", w.begin(t).Link.OnCable(), false)
	same(t, "nobody was logged in to on the cable", other.Connections(), 0)
	w.net.Fail["Own"] = errBroken
	w.known.All[0].Address = wifiAddress
	same(t, "networks that cannot be read do not stop a visit", w.begin(t).Link.OnCable(), false)
}

func TestWhereItLooks(t *testing.T) {
	t.Parallel()
	w, _ := away(t)
	w.net.Put(wifiAddress, nil)
	var said []string
	_, err := w.finder.Begin(t.Context(), func(at string, further bool) { said = append(said, fmt.Sprint(at, " ", further)) })
	fails(t, "beginning", err, nil)
	same(t, "what the window is told", strings.Join(said, ", "), wifiAddress+" false, "+wifiAddress+" true")
}

func TestTheTabletsFacts(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	facts, err := application.ReadFacts(t.Context(), l)
	fails(t, "reading", err, nil)
	same(t, "the software", facts.Software, w.tablet.Software)
	same(t, "the free room", facts.Free, w.tablet.Free)
	same(t, "AppLoad", facts.Preparation, domain.Preparation{})
	for _, method := range []string{"Software", "FreeRoom", "Preparation"} {
		w.tablet.Before[method] = always(errBroken)
		_, err = application.ReadFacts(t.Context(), l)
		fails(t, method, err, errBroken)
		delete(w.tablet.Before, method)
	}
}
