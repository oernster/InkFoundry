package window

import (
	"strings"
	"testing"

	"inkfoundry/internal/standin"
)

// TestRemovingWhatIsTicked is FR-087: the one list of apps does it, after one question that names them.
func TestRemovingWhatIsTicked(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("inkgem", "1.3.1")
	v.tablet.Give("curiovault", "1.1.1")
	v.tablet.Give("wildfolio", "9.0.0")
	v.begin().see("Choose your apps").offers("Tablet", "Refresh")
	same(t, "a box starts clear", v.row("inkgem").On || v.row("curiovault").On || v.row("wildfolio").On, false)
	v.tick("inkgem", true).offers("Tablet", "Refresh", "Remove InkGem").tick("wildfolio", true).says("2 apps ticked").offers("Tablet", "Refresh", "Remove 2 apps").keep("removelist")
	v.press("Remove 2 apps").see("Remove 2 apps?").says("InkGem and WildFolio").keep("removeseveral").press("Cancel")
	v.see("Choose your apps").offers("Tablet", "Refresh", "Remove 2 apps")
	v.tick("inkcosmos", true).says("1 app: ").offers("Tablet", "Refresh", "Remove 2 apps", "Install")
	v.press("Remove 2 apps").see("Remove 2 apps?").press("Remove 2 apps")
	v.see("2 apps were removed").offers("Close", "Back to the apps").keep("removedseveral")
	same(t, "what is left", strings.Join(installed(v), " "), "curiovault")
	same(t, "a note", v.tablet.Notes["inkgem"], "a note in inkgem")
	v.press("Back to the apps").see("Choose your apps").offers("Tablet", "Refresh")
}

// TestRemovingSeveralWithTheirNotes asks twice, as for one app (FR-084).
func TestRemovingSeveralWithTheirNotes(t *testing.T) {
	t.Parallel()
	v := threeOnTablet(t)
	v.begin().see("Choose your apps").tick(EveryApp, true).press("Remove 3 apps")
	v.see("Remove 3 apps?").tick("notes", true).press("Remove 3 apps").see("Delete your notes in 3 apps?").says("CurioVault, InkGem and WildFolio").press("Cancel")
	v.see("Choose your apps").tick("wildfolio", false).press("Remove 2 apps").see("Remove 2 apps?").tick("notes", true).press("Remove 2 apps")
	v.see("Delete your notes in 2 apps?").press("Delete them").see("2 apps were removed")
	same(t, "the notes that went", v.tablet.Notes["inkgem"]+v.tablet.Notes["curiovault"], "")
	same(t, "the notes that were not asked about", v.tablet.Notes["wildfolio"], "a note in wildfolio")
}

// TestRemovingSeveralWithOneOpen is FR-088.
func TestRemovingSeveralWithOneOpen(t *testing.T) {
	t.Parallel()
	v := threeOnTablet(t)
	v.tablet.OpenApps["inkgem"] = true
	v.begin().see("Choose your apps").tick(EveryApp, true).press("Remove 3 apps").see("Remove 3 apps?").press("Remove 3 apps")
	v.see("InkGem is open on the tablet").offers("Stop", "Skip InkGem", "I have closed it").press("Skip InkGem")
	v.until("the work after the question", func(s Scene) bool { return s.Title == "Removing 3 apps" && s.Progress.Stages[0].State == stageDone })
	v.see("1 of 3 apps was not removed").says("it is open on the tablet").offers("Close", "Back to the apps", "Try the rest again").press("Try the rest again")
	v.see("InkGem is open on the tablet").offers("Stop", "I have closed it").press("Stop").see("InkGem was not removed")
	same(t, "what is left", strings.Join(installed(v), " "), "inkgem")
}

// TestRemovingWithoutTheInternet needs no published list (FR-101).
func TestRemovingWithoutTheInternet(t *testing.T) {
	t.Parallel()
	v := threeOnTablet(t)
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.begin().see("The list of apps could not be fetched").says("Tick an app to remove it").offers("Tablet", "Try again")
	v.tick(EveryApp, true).offers("Tablet", "Remove 3 apps", "Try again").tick("curiovault", false).press("Remove 2 apps")
	v.see("Remove 2 apps?").press("Cancel").see("The list of apps could not be fetched").press("Remove 2 apps")
	v.see("Remove 2 apps?").press("Remove 2 apps").see("2 apps were removed").press("Back to the apps")
	v.see("The list of apps could not be fetched").tick("curiovault", true).press("Remove curiovault").see("Remove curiovault?").press("Remove curiovault")
	v.see("curiovault was removed").press("Back to the apps").see("The list of apps could not be fetched").offers("Tablet", "Try again")
	same(t, "what the foot says with nothing to tick", v.now.Note, "")
}

func threeOnTablet(t *testing.T) *visit {
	t.Helper()
	v := returning(t)
	v.tablet.Give("inkgem", "1.3.1")
	v.tablet.Give("curiovault", "1.1.1")
	v.tablet.Give("wildfolio", "1.1.0")
	return v
}
