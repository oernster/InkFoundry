package application_test

import (
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

func (w *world) begin(t *testing.T) application.Visit {
	t.Helper()
	visit, err := w.finder.Begin(t.Context(), func() {})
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
	_, err := w.finder.Begin(t.Context(), func() {})
	fails(t, "a record that cannot be read", err, errBroken)
}
