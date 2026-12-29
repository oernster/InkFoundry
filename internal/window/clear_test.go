package window

import (
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

// TestClearingWhatAnAppSaved is FR-138, from More beside the app back to the list with its new size.
func TestClearingWhatAnAppSaved(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("curiovault", "1.1.1")
	const mb = 1_000_000
	v.tablet.Takes["curiovault"] = domain.Footprint{App: 17 * mb, Saved: 161 * mb, Own: 30_000}
	v.begin().see("Choose your apps").more("curiovault").see("CurioVault 1.1.1").offers("Back", "Remove", "Clear what it saved", "Repair").press("Clear what it saved")
	v.see("Clear what CurioVault has saved?").says("This frees 161 MB", "your handwritten notes", "as they are then").keep("clear").offers("Cancel", "Clear it").press("Cancel")
	v.see("CurioVault 1.1.1").press("Clear what it saved").see("Clear what CurioVault has saved?").press("Clear it")
	v.see("What CurioVault had saved was cleared").keep("cleared").offers("Close", "Back to the apps").press("Back to the apps").see("Choose your apps").says("1.1.1 · 18 MB")
	same(t, "the note", v.tablet.Notes["curiovault"], "a note in curiovault")
	v.more("curiovault").see("CurioVault 1.1.1").offers("Back", "Remove", "Repair")
}

// TestClearingAnOpenApp asks for it to be closed first, with a way on when it is not.
func TestClearingAnOpenApp(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.tablet.Give("curiovault", "1.1.1")
	v.tablet.OpenApps["curiovault"] = true
	v.begin().see("The list of apps could not be fetched").more("curiovault").see("curiovault 1.1.1").offers("Back", "Remove", "Clear what it saved").press("Clear what it saved")
	v.see("Clear what curiovault has saved?").press("Clear it").see("curiovault is open on the tablet").offers("Stop", "I have closed it").press("Stop")
	v.see("What curiovault has saved was not cleared").says("It is open on the tablet").offers("Close", "Back to the apps", "Try again").press("Try again")
	v.see("curiovault is open on the tablet").press("Stop").see("What curiovault has saved was not cleared").press("Back to the apps").see("The list of apps could not be fetched")
	clearer{}.Progress(application.Progress{})
}
