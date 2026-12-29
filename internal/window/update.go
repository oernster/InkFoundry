package window

import (
	"context"
	"errors"
	"fmt"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file is what the header says on every screen of InkFoundry's version and of the apps, with the
// button that checks both (FR-116). Any goroutine may use it: it never touches the tablet. A list it
// brings is laid ready for the visit, which takes it when it next shows the apps.

// header is what that needs; Session.mu guards all of it.
type header struct {
	update Update
	// found is the newer InkFoundry, if there is one.
	found *domain.Release
	// occupied is true while a question belongs to work on the tablet.
	occupied bool
	// known is how the apps stood when they were last listed, nil when nobody can say.
	known *domain.Selection
	// checked is true once the user asked for a check.
	checked bool
	// brought is the list the last check brought, until the visit takes it.
	brought *domain.Catalogue
}

// checkTime is how long a check that was asked for may take.
const checkTime = 10 * time.Second

// The states of an update.
const (
	updateNone     = ""
	updateChecking = "checking"
	updateLatest   = "latest"
	updateNewer    = "newer"
	updateUnknown  = "unknown"
	// updateUnasked is a list that arrived while InkFoundry's own newest release could not be asked for.
	updateUnasked  = "unasked"
	updateUnderWay = "underway"
)

const (
	checkWords = "Check for updates"
	// appsUnknown is said after a check that had no apps to compare.
	appsUnknown = "Apps: checked on their list, once the tablet is connected"
)

// relisting is the key that has a list of apps make way for the one a check brought.
const relisting = "relisting"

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

// Check looks for a newer InkFoundry and for newer apps because the user asked. The answer is always
// said. A list of apps that is on the screen makes way for the new one (FR-105).
func (s *Session) Check(ctx context.Context) {
	s.mu.Lock()
	s.checked = true
	if s.update.State == updateChecking || s.update.State == updateUnderWay {
		s.mu.Unlock()
		return
	}
	s.mark(updateChecking)
	s.hand()
	s.mu.Unlock()
	seen := look(ctx, s.Catalogue, checkTime)
	if seen.err != nil {
		s.Log.Line("the check for updates failed: " + seen.err.Error())
	}
	s.learn(seen)
	s.mu.Lock()
	if seen.err == nil {
		s.brought = seen.list
	}
	makesWay, page := s.makeWay(), s.scene.Page
	s.hand()
	s.mu.Unlock()
	if makesWay {
		s.choices <- choice{page: page, key: relisting}
	}
}

// makeWay tells whether the page is a list of apps older than the one a check brought. Such a page
// takes no more presses. s.mu is held.
func (s *Session) makeWay() bool {
	if s.brought == nil || !s.live || s.scene.Screen != screenApps {
		return false
	}
	s.live = false
	return true
}

// outdated is makeWay for the visit, which asks as it shows a page.
func (s *Session) outdated() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.makeWay()
}

// adopt makes the list a check brought, if any, the one in use. The header told of a newer
// InkFoundry already.
func (s *Session) adopt() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.brought != nil {
		s.catalogue, s.toldNewer, s.brought = s.brought, true, nil
	}
}

// tell keeps how the apps stand for the header.
func (s *Session) tell(apps domain.Selection) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.known = &apps
}

// unknow is for when what is on the tablet is about to change or out of reach.
func (s *Session) unknow() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.known = nil
}

// learn takes from a look how InkFoundry stands. The next scene to be sent says it.
func (s *Session) learn(seen glanced) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if seen.err != nil {
		s.mark(updateUnknown)
		return
	}
	if s.known != nil {
		now := s.known.Against(seen.list.Apps)
		s.known = &now
	}
	release, newer := s.newerIn(*seen.list)
	_, err := domain.Compare(s.Version, release.Version)
	s.found = nil
	switch {
	case err != nil:
		s.mark(updateUnknown)
	case newer:
		s.found = &release
		s.mark(updateNewer)
	case seen.list.Unasked:
		s.mark(updateUnasked)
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
	s.update = Update{Running: s.Version, State: state, Check: checkWords}
	switch state {
	case updateChecking:
		s.update.Words = "checking for updates"
	case updateLatest:
		s.update.Words = "the latest version"
	case updateNewer:
		s.update.Words, s.update.Renew = s.found.Version+" is available", "Update to "+s.found.Version
	case updateUnknown:
		s.update.Words = "could not check for updates"
	case updateUnasked:
		s.update.Words = "could not check for a newer version"
	case updateUnderWay:
		s.update.Words, s.update.Check = "updating", ""
	}
}

// heading is the header as it is now; s.mu is held.
func (s *Session) heading() Update {
	now := s.update
	switch {
	case now.State == updateUnknown:
		// Nothing newer than the last look is known, so nothing is claimed of the apps.
	case s.known != nil:
		now.Apps = appsWords(*s.known)
	case s.checked && (now.State == updateLatest || now.State == updateNewer || now.State == updateUnasked):
		now.Apps = appsUnknown
	}
	return now
}

func appsWords(apps domain.Selection) string {
	switch ready := apps.Count(domain.UpdateReady); {
	case ready > 0:
		return "Apps: " + count(ready, "update") + " ready"
	case apps.Count(domain.NotInstalled) == len(apps.Rows()):
		return "Apps: none on the tablet"
	}
	return "Apps: all up to date"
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
