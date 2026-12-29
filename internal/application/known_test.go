package application_test

import (
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

func TestTheIdentityIsRecorded(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.known.All = []application.Known{{Identity: "the other"}, {Identity: w.tablet.Identity, Address: "192.168.1.9"}}
	l := w.link(t)
	same(t, "tablets recorded", len(w.known.All), 2)
	same(t, "the first of them", w.known.All[0], application.Known{Identity: w.tablet.Identity, Address: "192.168.1.9"})
	same(t, "what the link knows", l.Known, w.known.All[0])
}

func TestAResetTablet(t *testing.T) {
	t.Parallel()
	w := newWorld()
	watch := func() application.News {
		news, err := w.connect.WatchCable(t.Context(), func(application.News) {})
		fails(t, "watching", err, nil)
		return news
	}
	same(t, "the very first tablet is unrecorded news", watch().Unrecorded, false)
	w.link(t).Close()
	same(t, "a known tablet is unrecorded news", watch().Unrecorded, false)
	reset := standin.NewTablet(w.clock)
	reset.Identity = "SHA256:fresh"
	w.net.Put(domain.CableAddress, reset)
	same(t, "a reset tablet is unrecorded news", watch().Unrecorded, true)
	_, err := w.connect.OpenWithPassword(t.Context(), domain.CableAddress, reset.Identity, password)
	fails(t, "connecting it as a new one", err, nil)
	same(t, "tablets recorded", len(w.known.All), 2)
}
