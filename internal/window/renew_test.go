package window

import (
	"context"
	"slices"
	"strings"
	"testing"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

const programSize = 14

// newer is the published list with a newer InkFoundry on it, which states its file or does not.
func newer(replaces bool) standin.Catalogue {
	c := published()
	c.InkFoundry.Version = "1.1.0"
	if replaces {
		c.InkFoundry.Program = file("inkfoundry/1.1.0", programSize)
	}
	return standin.Catalogue{Published: c}
}

// TestInkFoundryUpdatesItself is FR-086 and FR-089: one press, then the new one opens.
func TestInkFoundryUpdatesItself(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = newer(true)
	v.begin().see("A newer InkFoundry is ready").keep("newer").offers("Not now", "Update now").press("Update now")
	v.see("Updating InkFoundry").until("the download", func(s Scene) bool { return s.Progress != nil && s.Progress.Percent == 100 }).keep("renewing").closes()
	want := []string{"replaced by " + newer(true).Published.InkFoundry.Program.URL, "reopened"}
	if !slices.Equal(v.program.Done, want) {
		t.Errorf("done: %q, want %q", v.program.Done, want)
	}
}

// TestSomebodyWithoutATabletIsTold is FR-086 before any tablet is known.
func TestSomebodyWithoutATabletIsTold(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.session.Catalogue = newer(true)
	v.begin().see("A newer InkFoundry is ready").press("Not now").see("Welcome")
}

// TestAnUpdateThatFails is FR-109: this InkFoundry goes on.
func TestAnUpdateThatFails(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = newer(true)
	v.downloads.Altered[newer(true).Published.InkFoundry.Program.URL] = true
	v.begin().see("A newer InkFoundry is ready").press("Update now").see("InkFoundry was not updated").keep("notrenewed")
	v.says("Nothing was changed").offers("Go on without it", "Open the download page").press("Open the download page").see("Choose your apps")
	same(t, "what was opened", strings.Join(v.opened, " "), published().InkFoundry.Page)
	same(t, "what was done to the program", len(v.program.Done), 0)

	v = returning(t)
	v.session.Catalogue = newer(true)
	v.program.Fail["Reopen"] = errBroken
	v.begin().see("A newer InkFoundry is ready").press("Update now").see("InkFoundry 1.1.0 is in place").offers("Close").press("Close").closes()
}

func TestStoppingAnUpdate(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = newer(true)
	stopped := make(chan struct{})
	v.downloads.Fetching = func(string) { <-stopped }
	v.begin().see("A newer InkFoundry is ready").press("Update now").see("Updating InkFoundry").offers("Stop").press("Stop")
	close(stopped)
	v.see("Choose your apps")
	same(t, "what was done to the program", len(v.program.Done), 0)
}

// TestAListThatStatesNoFile leaves the download to the user.
func TestAListThatStatesNoFile(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = newer(false)
	v.begin().see("A newer InkFoundry is ready").press("Open the download page").see("Choose your apps").press("Tablet").see("Your tablet").press("Back to the apps").see("Choose your apps")
	same(t, "what was opened", strings.Join(v.opened, " "), published().InkFoundry.Page)

	v = returning(t)
	v.session.Catalogue, v.openErr = newer(false), errBroken
	v.begin().see("A newer InkFoundry is ready").press("Open the download page").see("That did not work").says("could not be opened").press("Try again").see("Choose your apps")
}

// TestAnInkFoundryThatIsReplacedByHand is FR-130: the list states a file, which is left alone.
func TestAnInkFoundryThatIsReplacedByHand(t *testing.T) {
	t.Parallel()
	same(t, "what a user of Windows does", ByHandOn("windows"), "")
	for system, how := range map[string]string{"darwin": "drag the new one to Applications", "linux": "flatpak install --user"} {
		v := returning(t)
		v.session.ByHand, v.session.Catalogue = ByHandOn(system), newer(true)
		v.begin().see("A newer InkFoundry is ready").says(how).offers("Not now", "Open the download page")
		v.press("Not now").see("Choose your apps")
		if err := v.session.Renew(); err != nil {
			t.Fatal(err)
		}
		v.see("Choose your apps")
		same(t, "what was opened", strings.Join(v.opened, " "), published().InkFoundry.Page)
		same(t, "what was done to the program", len(v.program.Done), 0)
	}
}

// faultyOnce is a source with a fault of its own the first time it is asked.
type faultyOnce struct{ asked *int }

func (f faultyOnce) Fetch(context.Context) (domain.Catalogue, error) {
	*f.asked++
	if *f.asked == 1 {
		panic("a fault")
	}
	return published(), nil
}

func TestAFaultInTheLookIsOnlyLogged(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = faultyOnce{asked: new(int)}
	v.begin().see("Choose your apps")
	if !slices.ContainsFunc(v.log.Lines, func(l string) bool { return strings.Contains(l, "a fault while the list was fetched") }) {
		t.Errorf("the log says %q", v.log.Lines)
	}
}
