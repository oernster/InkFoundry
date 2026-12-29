package application_test

import (
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

func TestAKeyIsMadeOnce(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Keys = []string{"ssh-rsa of somebody else"}
	w.link(t).Close()
	w.link(t).Close()
	same(t, "keys made", w.keys.Made, 1)
	list(t, "the tablet's keys", w.tablet.Keys, "ssh-rsa of somebody else", w.keys.Key.Public)
}

func TestTheKeyIsProved(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.link(t).Close()
	list(t, "logins", w.net.Journal(), "WithPassword "+domain.CableAddress, "WithKey "+domain.CableAddress)

	w = newWorld()
	w.tablet.After["AddKey"] = func() error { w.tablet.Keys = nil; return nil }
	_, err := w.connect.OpenWithPassword(t.Context(), domain.CableAddress, w.tablet.Identity, password)
	fails(t, "a key that does not work", err, application.ErrRefused)
	same(t, "tablets recorded", len(w.known.All), 0)
}

func TestForgetting(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.tablet.Keys = []string{"ssh-rsa of somebody else"}
	fails(t, "forgetting", w.connect.Forget(t.Context(), w.link(t)), nil)
	list(t, "the tablet's keys", w.tablet.Keys, "ssh-rsa of somebody else")
	same(t, "tablets recorded", len(w.known.All), 0)
	same(t, "the key is gone", w.keys.Wiped, true)
	same(t, "connections left open", w.tablet.Connections(), 0)
}

func TestForgettingOneOfTwo(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.known.All = []application.Known{{Identity: "the other"}}
	fails(t, "forgetting", w.connect.Forget(t.Context(), w.link(t)), nil)
	same(t, "tablets recorded", len(w.known.All), 1)
	same(t, "the key is gone", w.keys.Wiped, false)
}

func TestForgettingThroughALostConnection(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	// The key goes and the connection with it, so the tablet refuses the next login.
	w.tablet.After["RemoveKey"] = once(application.ErrLost)
	fails(t, "forgetting", w.connect.Forget(t.Context(), l), nil)
	same(t, "the tablet's keys", len(w.tablet.Keys), 0)
	same(t, "tablets recorded", len(w.known.All), 0)
}

func TestForgettingOutOfReach(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	w.tablet.Before["RemoveKey"] = always(application.ErrLost)
	w.net.Put(domain.CableAddress, nil)
	fails(t, "forgetting", w.connect.Forget(t.Context(), l), application.ErrLost)
	same(t, "tablets still recorded", len(w.known.All), 1)
	same(t, "the key is gone", w.keys.Wiped, false)

	fails(t, "forgetting here alone", w.connect.ForgetHere(w.tablet.Identity), nil)
	same(t, "tablets recorded", len(w.known.All), 0)
	same(t, "the key is gone", w.keys.Wiped, true)
	same(t, "keys the tablet still holds", len(w.tablet.Keys), 1)

	w.known.Fail["Load"] = errBroken
	fails(t, "a record that cannot be read", w.connect.ForgetHere(w.tablet.Identity), errBroken)
}
