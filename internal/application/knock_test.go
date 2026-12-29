package application_test

import (
	"testing"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// offTheCable is a computer whose tablet is on Wi-Fi only.
func offTheCable() *world {
	w := newWorld()
	w.tablet.WiFiOn = true
	w.net.Put(domain.CableAddress, nil)
	return w
}

// TestMeetingOverWiFi is FR-132: the cable is never asked and the address is remembered.
func TestMeetingOverWiFi(t *testing.T) {
	t.Parallel()
	w := offTheCable()
	news, err := w.connect.Knock(t.Context(), wifiAddress)
	fails(t, "looking", err, nil)
	same(t, "what was found", news, application.News{Address: wifiAddress, Identity: w.tablet.Identity})
	l, err := w.connect.OpenWithPassword(t.Context(), news.Address, news.Identity, password)
	fails(t, "connecting", err, nil)
	defer l.Close()
	same(t, "on the cable", l.OnCable(), false)
	list(t, "logins", w.net.Journal(), "WithPassword "+wifiAddress, "WithKey "+wifiAddress)
	same(t, "the address remembered", w.known.All[0].Address, wifiAddress)

	w.known.All[0].Identity = "another"
	news, err = w.connect.Knock(t.Context(), wifiAddress)
	fails(t, "looking again", err, nil)
	same(t, "a tablet that is not recorded", news.Unrecorded, true)
}

func TestATabletThatWakesSlowly(t *testing.T) {
	t.Parallel()
	w := offTheCable()
	w.net.Put(wifiAddress, nil)
	slept := 0
	w.clock.Woke = func(time.Duration) {
		if slept++; slept == 3 {
			w.net.Put(wifiAddress, w.tablet)
		}
	}
	_, err := w.connect.Knock(t.Context(), wifiAddress)
	fails(t, "one that woke", err, nil)

	w.net.Put(wifiAddress, nil)
	slept = 3
	_, err = w.connect.Knock(t.Context(), wifiAddress)
	fails(t, "one that never does", err, application.ErrNoAnswer)
	same(t, "pauses before giving up", slept, 6)

	w.clock.Err = errBroken
	_, err = w.connect.Knock(t.Context(), wifiAddress)
	fails(t, "a wait that was called off", err, errBroken)
}

func TestKnockingThatBreaks(t *testing.T) {
	t.Parallel()
	w := offTheCable()
	w.known.Fail["Load"] = errBroken
	_, err := w.connect.Knock(t.Context(), wifiAddress)
	fails(t, "a record that cannot be read", err, errBroken)
	w.net.Fail["Identity"] = errBroken
	_, err = w.connect.Knock(t.Context(), wifiAddress)
	fails(t, "a look that breaks", err, errBroken)
}
