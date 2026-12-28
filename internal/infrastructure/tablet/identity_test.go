package tablet

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"inkfoundry/internal/application"
)

func fails(t *testing.T, what string, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// nobodyNamed holds that the device was told nothing about who asks. The server hears of a try
// beside the test, so it is given a moment.
func (w *world) nobodyNamed() {
	w.t.Helper()
	time.Sleep(200 * time.Millisecond)
	w.set(func(s *server) { same(w.t, "logins tried", s.named+len(s.tried), 0) })
}

func TestTheIdentityIsReadWithoutALogin(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	shown, err := w.dialer.Identity(t.Context(), "tablet")
	if err != nil || shown != w.identity() {
		t.Fatalf("got %q, %v; want %q", shown, err, w.identity())
	}
	w.nobodyNamed()
}

// TestAStrangerIsRefused is FR-025: a device with another identity is sent neither the key
// nor the password.
func TestAStrangerIsRefused(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	_, err := w.dialer.WithKey(t.Context(), "tablet", "SHA256:another", newKey(t))
	fails(t, "with the key", err, application.ErrStranger)
	_, err = w.dialer.WithPassword(t.Context(), "tablet", "SHA256:another", password)
	fails(t, "with the password", err, application.ErrStranger)
	w.nobodyNamed()
}

func TestALoginThatIsNotAccepted(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	_, err := w.dialer.WithPassword(t.Context(), "tablet", w.identity(), "wrong")
	fails(t, "a wrong password", err, application.ErrRefused)
	_, err = w.dialer.WithKey(t.Context(), "tablet", w.identity(), newKey(t))
	fails(t, "a key it does not hold", err, application.ErrRefused)
	same(t, "logins tried", strings.Join(w.logins(), " "), "password key")
	if _, err := w.dialer.WithKey(t.Context(), "tablet", w.identity(), application.Key{Private: []byte("no key")}); err == nil {
		t.Error("something that is no key was accepted")
	}
}

func TestNobodyAnswers(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.set(func(s *server) { s.mute = true })
	// A device that accepts the line and says nothing ends with the user giving up.
	ctx, stop := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer stop()
	_, err := w.dialer.Identity(ctx, "tablet")
	fails(t, "a mute device", err, context.DeadlineExceeded)
	away := NewDialer(w.log)
	away.reach = w.dialer.reach
	gone, stop := context.WithCancel(t.Context())
	stop()
	_, err = away.Identity(gone, "tablet")
	fails(t, "a search that was stopped", err, context.Canceled)
}

func TestATabletThatIsNotThere(t *testing.T) {
	t.Parallel()
	d := NewDialer(&records{})
	// Port 22 of this computer's own loopback network, where nothing listens.
	_, err := d.Identity(t.Context(), "127.88.77.66")
	fails(t, "an empty address", err, application.ErrNoAnswer)
}
