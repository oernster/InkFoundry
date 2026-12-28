package window

import (
	"context"
	"errors"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

// These visits meet a tablet that goes quiet while it is being asked something.

// TestTheCableComesOut is what happened on the first real visit: Wi-Fi had been proved, the cable
// was unplugged and InkFoundry went on asking the cable.
func TestTheCableComesOut(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.tablet.Prepared()
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.tablet.Give("anatomica", "1.2.2")
	v.begin().see("Welcome").press("Developer mode is on")
	v.see("Type the tablet's password").enter("Connect", password)
	v.see("Connected").press("Turn on Wi-Fi access")
	v.see("Wi-Fi works").press("Go on")
	v.see("The list of apps could not be fetched")
	v.net.Put(domain.CableAddress, nil)
	lost := false
	v.tablet.Before["Software"] = func() error {
		if lost {
			return nil
		}
		lost = true
		return application.ErrLost
	}
	v.press("Tablet").see("Your tablet").says(wifiAddress + ", over Wi-Fi")
}

// TestBackAsksNothing: the way back from an app is to the list that was shown.
func TestBackAsksNothing(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.tablet.Give("anatomica", "1.2.2")
	v.begin().see("The list of apps could not be fetched").more("anatomica").see("anatomica 1.2.2")
	v.tablet.Before["Installed"] = always(errors.New("the tablet was asked again"))
	v.press("Back").see("The list of apps could not be fetched")
}

// TestATabletThatIsSlowToAnswer says what to do and lets the user look for it afresh.
func TestATabletThatIsSlowToAnswer(t *testing.T) {
	t.Parallel()
	v := returning(t)
	slow, asked, free := make(chan struct{}), make(chan struct{}), make(chan struct{})
	v.session.Slow = func(ctx context.Context) error {
		select {
		case <-slow:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	v.begin().see("Choose your apps")
	first := true
	v.tablet.Before["Software"] = func() error {
		if first {
			first = false
			close(asked)
			<-free
		}
		return nil
	}
	v.press("Tablet").see("One moment").offers()
	<-asked
	close(slow)
	v.see("Waiting for the tablet").keep("waiting").offers("Look again").press("Look again")
	close(free)
	v.see("Finding your tablet").see("Choose your apps")
}
