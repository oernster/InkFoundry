package window

import (
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

// stands waits for what the header says of InkFoundry itself. The button that checks is always there,
// save during an update.
func (v *visit) stands(state, words, renew string) *visit {
	v.t.Helper()
	v.until("the header saying "+state, func(s Scene) bool { return s.Update.State == state })
	check := checkWords
	if state == updateUnderWay {
		check = ""
	}
	v.now.Update.Apps = ""
	same(v.t, "the header", v.now.Update, Update{Running: v.session.Version, State: state, Words: words, Check: check, Renew: renew})
	return v
}

// TestCheckingForUpdates is FR-116: a check is always answered.
func TestCheckingForUpdates(t *testing.T) {
	t.Parallel()
	v := returning(t)
	same(t, "before anything is known", v.session.Scene().Update.Check, "Check for updates")
	v.begin().stands("checking", "checking for updates", "").see("Choose your apps")
	same(t, "the header", v.now.Update.Words, "the latest version")

	v.check().stands("checking", "checking for updates", "").stands("latest", "the latest version", "").news(nothingNew)
	page := v.now.Page

	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.check().stands("unknown", "could not check for updates", "")
	same(t, "the page was left alone", v.now.Page, page)

	v.session.Catalogue = newer(true)
	v.check().stands("newer", "1.1.0 is available", "Update to 1.1.0").see("One moment").news(nothingNew).keep("newerheld")
}

// TestANewestReleaseNobodyCouldName is FR-139: the header never calls this one the latest then, while the
// apps were compared all the same.
func TestANewestReleaseNobodyCouldName(t *testing.T) {
	t.Parallel()
	v := returning(t)
	unasked := published()
	unasked.Unasked = true
	v.session.Catalogue = standin.Catalogue{Published: unasked}
	v.begin().see("Choose your apps").keep("unasked")
	same(t, "the header", v.now.Update, Update{Running: "1.0.0", State: "unasked", Words: "could not check for a newer version",
		Apps: "Apps: none on the tablet", Check: checkWords})

	unasked.InkFoundry = newer(true).Published.InkFoundry
	v.session.Catalogue = standin.Catalogue{Published: unasked}
	v.check().stands("newer", "1.1.0 is available", "Update to 1.1.0")
}

// TestUpdatingFromAnyScreen is FR-116: the update is taken there and the page kept as it was.
func TestUpdatingFromAnyScreen(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps").tick("inkgem", true)
	v.session.Catalogue = newer(true)
	v.check().stands("newer", "1.1.0 is available", "Update to 1.1.0").see("One moment").news(nothingNew)
	v.downloads.Altered[newer(true).Published.InkFoundry.Setup.URL] = true
	// A check meanwhile changes nothing.
	v.downloads.Fetching = func(string) { v.session.Check(t.Context()) }
	v.renew().stands("underway", "updating", "")
	same(t, "the screen", v.now.Title, "Updating InkFoundry")
	v.see("InkFoundry was not updated").press("Go on without it").see("Choose your apps")
	same(t, "the box that was ticked", v.row("inkgem").On, true)
	clear(v.downloads.Altered)
	v.renew().see("Updating InkFoundry").closes()
	same(t, "what was done to the program", len(v.program.Done), 2)
}

func (v *visit) renew() *visit {
	v.t.Helper()
	if err := v.session.Renew(); err != nil {
		v.t.Fatal(err)
	}
	return v
}

// TestUpdatingWhileAPasswordIsAsked begins the visit again when the update is stopped.
func TestUpdatingWhileAPasswordIsAsked(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.session.Catalogue = newer(true)
	stopped := make(chan struct{})
	v.downloads.Fetching = func(string) { <-stopped }
	v.begin().see("A newer InkFoundry is ready").press("Not now").see("Welcome").press("Developer mode is on").see("Type the tablet's password")
	v.renew().see("Updating InkFoundry").press("Stop")
	close(stopped)
	v.see("Welcome")
	same(t, "the header", v.now.Update.State, "newer")
}

// TestNoUpdateInTheMiddleOfWork keeps the tablet's work whole.
func TestNoUpdateInTheMiddleOfWork(t *testing.T) {
	t.Parallel()
	v := returning(t)
	if v.session.Renew() == nil {
		t.Error("an update began with nothing found")
	}
	v.session.Catalogue = newer(true)
	v.tablet.Give("inkgem", "1.3.0")
	v.tablet.OpenApps["inkgem"] = true
	v.begin().see("A newer InkFoundry is ready").press("Not now").see("1 update is ready").press("Update InkGem").see("InkGem is open on the tablet")
	if err := v.session.Renew(); err == nil || !strings.Contains(err.Error(), "busy") {
		t.Errorf("got %v", err)
	}
	v.press("Stop").see("Nothing was installed").press("Back to the apps").see("1 update is ready")
	v.renew().see("Updating InkFoundry").closes()
}

// TestAVersionThatCannotBeCompared claims nothing of a build with no proper version.
func TestAVersionThatCannotBeCompared(t *testing.T) {
	t.Parallel()
	s := NewSession(Parts{Version: "0.0.0-dev", Log: &standin.Log{}, Show: func(Scene) {},
		Catalogue: standin.Catalogue{Published: published()}, Finder: application.Finder{}})
	s.Check(t.Context())
	same(t, "the state", s.Scene().Update.State, "unknown")
	same(t, "a list that names no version", domain.Catalogue{}.InkFoundry.ReplacesItself(), false)
}
