package window

import (
	"context"
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

// refusing is a tablet's method that works some times, then ends in an error.
func refusing(after int) func() error {
	return func() error {
		if after--; after < 0 {
			return errBroken
		}
		return nil
	}
}

// TestEveryFailureIsSaid breaks one thing at a time; each ends in words with a way on.
func TestEveryFailureIsSaid(t *testing.T) {
	t.Parallel()
	const said = "That did not work"
	for name, at := range map[string]struct {
		spoil func(*visit)
		go_   func(*visit)
	}{
		"the record of tablets": {
			func(v *visit) { v.known.Fail["Load"] = errBroken }, func(*visit) {}},
		"the first look": {
			func(v *visit) { v.tablet.Before["Software"] = always(errBroken) }, func(*visit) {}},
		"the list": {
			func(v *visit) { v.tablet.Before["Installed"] = always(errBroken) }, func(*visit) {}},
		"the tablet's facts": {
			func(v *visit) { v.tablet.Before["FreeRoom"] = always(errBroken) }, func(*visit) {}},
		"the way back": {
			func(*visit) {}, func(v *visit) {
				v.see("Choose your apps").press("Tablet").see("Your tablet")
				v.tablet.Before["Software"] = always(errBroken)
				v.press("Back to the apps")
			}},
		"the list with no internet": {
			func(v *visit) {
				v.session.Catalogue = standin.Catalogue{Err: errBroken}
				v.tablet.Before["Installed"] = always(errBroken)
			}, func(*visit) {}},
		"the facts with no internet": {
			func(v *visit) {
				v.session.Catalogue = standin.Catalogue{Err: errBroken}
				v.tablet.Before["FreeRoom"] = always(errBroken)
			}, func(*visit) {}},
		"the plan": {
			func(v *visit) {
				v.known.All[0].PreparedFor = "3.28.0.1"
				v.tablet.Before["Preparation"] = refusing(1)
			}, func(*visit) {}},
		"the cable's record": {
			func(v *visit) { v.net.Put(wifiAddress, nil) }, func(v *visit) {
				v.see("The tablet did not answer")
				v.known.Fail["Load"] = errBroken
				v.net.Put(domain.CableAddress, v.tablet)
				v.press("Use the cable")
			}},
		"logging in on the cable": {
			func(v *visit) { v.net.Put(wifiAddress, nil) }, func(v *visit) {
				v.see("The tablet did not answer")
				v.net.Fail["WithKey"] = errBroken
				v.net.Put(domain.CableAddress, v.tablet)
				v.press("Use the cable")
			}},
		"the record when forgetting": {
			func(v *visit) { v.net.Put(wifiAddress, nil) }, func(v *visit) {
				v.see("The tablet did not answer")
				v.known.Fail["Load"] = errBroken
				v.press("Forget it")
			}},
		"forgetting here": {
			func(v *visit) { v.net.Put(wifiAddress, nil) }, func(v *visit) {
				v.see("The tablet did not answer").press("Forget it").see("Forget 1 tablet on this computer?")
				v.known.Fail["Save"] = errBroken
				v.press("Forget it here")
			}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			v := returning(t)
			at.spoil(v)
			at.go_(v.begin())
			v.see(said).says("It broke.").offers("Close", "Try again")
		})
	}
}

// TestAppsThatCannotBeMeasured are listed without a size, never with a wrong one (FR-136).
func TestAppsThatCannotBeMeasured(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("inkgem", "1.3.0")
	v.tablet.Give("inkquirer", "1.1.2")
	v.tablet.Before["Footprints"] = always(errBroken)
	v.begin().see("1 update is ready")
	same(t, "an app with an update", strings.Join(v.row("inkgem").State, ", "), "1.3.0 → 1.3.1, update")
	same(t, "an app up to date", strings.Join(v.row("inkquirer").State, ", "), "1.1.2, up to date")
	v.more("inkgem").see("InkGem 1.3.0")
	same(t, "the boxes under More", len(v.now.Boxes), 1)
}

// TestALinkLostWithoutTheInternet is said while the apps are measured as well.
func TestALinkLostWithoutTheInternet(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.tablet.Before["Footprints"] = always(application.ErrLost)
	v.begin().see("The tablet has gone quiet")
}

type brokenPlaces struct{}

func (brokenPlaces) Find(context.Context, string) ([]application.Place, error) { return nil, errBroken }

func TestAPlaceLookupThatFails(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Places = brokenPlaces{}
	v.begin().see("Choose your apps").tick("inkboard", true).press("Install").see("Where is InkBoard for?").enter("Look up", "Springfield")
	v.see("Looking up the place").see("Where is InkBoard for?")
	same(t, "the reason", v.now.Field.Problem, "The place could not be looked up: it broke.")
	same(t, "what was typed is kept", v.now.Field.Value, "Springfield")
	// Somebody who leaves here lets the tablet sleep as well.
	v.idle <- struct{}{}
	v.see("The tablet may sleep now")
}

// TestAFaultBeforeTheWindow is told in the window, the only place where somebody reads it.
func TestAFaultBeforeTheWindow(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.session.Fault = errBroken
	v.begin().see("That did not work").says("It broke.").press("Close").closes()
}

// TestEndingAnywhere closes the program on pages that wait and while it looks.
func TestEndingAnywhere(t *testing.T) {
	t.Parallel()
	for name, title := range map[string]string{"a page": "Type the tablet's password", "the guide": "Sync your documents", "a wait": "Connect the tablet"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			v := newVisit(t)
			if name == "a wait" {
				v.net.Put(domain.CableAddress, nil)
			}
			v.begin().see("Welcome")
			if name == "the guide" {
				v.press("It is new or I am not sure").see(title)
				return
			}
			v.press("Developer mode is on").see(title)
		})
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	v := returning(t)
	same(t, "a search in a program that closes", v.session.opening(ctx) == nil, true)
}

func TestWhatCannotHappen(t *testing.T) {
	t.Parallel()
	same(t, "a part of nothing", percent(0, 0), 0)
	same(t, "more than there is", percent(9, 3), 100)
	s := newVisit(t).session
	if s.guide(4, false)(t.Context()) == nil {
		t.Error("the guide past the warning led nowhere")
	}
	if s.removing([]domain.App{{}}, application.Removal{Notes: true})(t.Context()) == nil {
		t.Error("a deletion agreed to once led nowhere")
	}
	next := s.guarded(t.Context(), func(context.Context) screen { return s.left("nonsense") })
	same(t, "a button that leads nowhere is a fault that is said", next != nil, true)
}

// TestRepairingWithoutTheInternet still lets the tablet be looked after.
func TestRepairingWithoutTheInternet(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.known.All[0].PreparedFor = "3.28.0.1"
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.begin().see("The list of apps could not be fetched").offers("Tablet", "Try again").press("Try again").see("The list of apps could not be fetched")
}
