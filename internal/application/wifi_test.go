package application_test

import (
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

func TestAccessIsTurnedOn(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	address, err := w.connect.WiFiAddress(t.Context(), l)
	fails(t, "reading the address", err, nil)
	same(t, "the address shown", address, wifiAddress)
	same(t, "access before the user agrees", w.tablet.WiFiOn, false)
	_, err = w.connect.AllowWiFi(t.Context(), l)
	fails(t, "turning it on", err, nil)
	same(t, "access", w.tablet.WiFiOn, true)
}

func TestNoWiFi(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.WiFiPrinted = "3: wlan0: <NO-CARRIER>"
	l := w.link(t)
	_, err := w.connect.AllowWiFi(t.Context(), l)
	fails(t, "with no network", err, application.ErrNoWiFi)
	same(t, "access", w.tablet.WiFiOn, false)
	same(t, "the cable still works", l.Address(), domain.CableAddress)
	if _, err := application.RouteOf(t.Context(), l); err != nil {
		t.Errorf("going on over the cable: %v", err)
	}
}

func TestWiFiIsProved(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	// A network that keeps its devices apart: access is on, yet nothing gets through.
	w.net.Put(wifiAddress, nil)
	address, err := w.connect.AllowWiFi(t.Context(), l)
	fails(t, "a network that lets nothing through", err, application.ErrNoAnswer)
	same(t, "the address that was tried", address, wifiAddress)
	same(t, "the address remembered", w.known.All[0].Address, "")

	w.net.Put(wifiAddress, w.tablet)
	_, err = w.connect.AllowWiFi(t.Context(), l)
	fails(t, "a network that does", err, nil)
	same(t, "the address remembered", w.known.All[0].Address, wifiAddress)
	same(t, "connections open", w.tablet.Connections(), 1)
}

func TestWiFiThatBreaks(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"WiFiAddress", "AllowWiFi"} {
		w := newWorld()
		l := w.link(t)
		w.tablet.Before[method] = always(errBroken)
		_, err := w.connect.AllowWiFi(t.Context(), l)
		fails(t, method, err, errBroken)
	}
}
