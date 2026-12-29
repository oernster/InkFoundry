package window

import (
	"context"
	"errors"
	"fmt"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file is what the header says of InkFoundry's own version on every screen, with the button
// beside it (FR-116). Any goroutine may use it: it touches neither the tablet nor the visit's list.

// checkTime is how long a check that was asked for may take.
const checkTime = 10 * time.Second

// The states of an update.
const (
	updateNone     = ""
	updateChecking = "checking"
	updateLatest   = "latest"
	updateNewer    = "newer"
	updateUnknown  = "unknown"
	updateUnderWay = "underway"
)

const checkWords = "Check for updates"

// renewing is the key of the button that updates InkFoundry, which any page can have pressed.
const renewing = "renewing"

var errBusy = errors.New("InkFoundry is busy. Let it finish, then update")

// glanced is what a look at the published list brought.
type glanced struct {
	list *domain.Catalogue
	err  error
}

// look fetches the list; a fault on the way is a failure like any other.
func look(ctx context.Context, source application.CatalogueSource, patience time.Duration) (seen glanced) {
	defer func() {
		if fault := recover(); fault != nil {
			seen = glanced{err: fmt.Errorf("a fault while the list was fetched: %v", fault)}
		}
	}()
	ctx, stop := context.WithTimeout(ctx, patience)
	defer stop()
	c, err := application.LoadCatalogue(ctx, source)
	if err != nil {
		return glanced{err: err}
	}
	return glanced{list: &c}
}

// Check looks for a newer InkFoundry because the user asked. The answer is always said.
func (s *Session) Check(ctx context.Context) {
	s.mu.Lock()
	if s.update.State == updateChecking || s.update.State == updateUnderWay {
		s.mu.Unlock()
		return
	}
	s.mark(updateChecking)
	s.hand()
	s.mu.Unlock()
	seen := look(ctx, s.Catalogue, checkTime)
	if seen.err != nil {
		s.Log.Line("the check for a newer InkFoundry failed: " + seen.err.Error())
	}
	s.learn(seen)
	s.amend(func(*Scene) {})
}

// learn takes from a look how InkFoundry stands. The next scene to be sent says it.
func (s *Session) learn(seen glanced) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if seen.err != nil {
		s.mark(updateUnknown)
		return
	}
	release, newer := seen.list.NewerThan(s.Version)
	_, err := domain.Compare(s.Version, release.Version)
	s.found = nil
	switch {
	case err != nil:
		s.mark(updateUnknown)
	case newer:
		s.found = &release
		s.mark(updateNewer)
	default:
		s.mark(updateLatest)
	}
}

// standing changes what the header says from the next scene on.
func (s *Session) standing(state string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mark(state)
}

// mark is standing for one who holds s.mu.
func (s *Session) mark(state string) {
	s.update = Update{Running: s.Version, State: state}
	switch state {
	case updateChecking:
		s.update.Words = "checking for a newer one"
	case updateLatest:
		s.update.Words, s.update.Button = "the latest version", checkWords
	case updateNewer:
		s.update.Words, s.update.Button = s.found.Version+" is available", "Update to "+s.found.Version
	case updateUnknown:
		s.update.Words, s.update.Button = "could not check for a newer one", checkWords
	case updateUnderWay:
		s.update.Words = "updating"
	}
}

// Renew updates InkFoundry from whatever screen is shown. It is refused while the tablet is being
// worked on.
func (s *Session) Renew() error {
	s.mu.Lock()
	if s.found == nil || !s.live || s.occupied {
		s.mu.Unlock()
		return errBusy
	}
	s.live = false
	page := s.scene.Page
	s.mu.Unlock()
	s.choices <- choice{page: page, key: renewing}
	return nil
}

// occupy keeps Renew away from a question asked in the middle of work.
func (s *Session) occupy(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.occupied = on
}

// renewed is the update to the version that was found.
func (s *Session) renewed(then screen) screen {
	s.mu.Lock()
	release := *s.found
	s.mu.Unlock()
	return s.onward(release, then).to
}
