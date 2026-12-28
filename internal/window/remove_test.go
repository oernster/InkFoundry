package window

import (
	"strings"
	"testing"

	"inkfoundry/internal/standin"
)

// TestRemovingSeveral is FR-087: what is ticked goes, after one question that names it.
func TestRemovingSeveral(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps").offers("Tablet", "Refresh").press("Tablet").see("Your tablet")
	v.tablet.Give("inkgem", "1.3.1")
	v.tablet.Give("curiovault", "1.1.0")
	v.tablet.Give("wildfolio", "9.0.0")
	v.press("Back to the apps").see("1 update is ready").offers("Tablet", "Refresh", "Remove apps…", "Install").press("Remove apps…")
	v.see("Remove which apps?").offers("Back")
	same(t, "the apps to choose from", len(v.now.List.Rows), 3)
	same(t, "a box starts clear", v.row("inkgem").On || v.row("curiovault").On || v.row("wildfolio").On, false)
	same(t, "one that is newer may go", v.row("wildfolio").Fixed, false)
	v.tick("inkgem", true).offers("Back", "Remove InkGem").tick("wildfolio", true).offers("Back", "Remove 2 apps").keep("removelist")
	v.press("Remove 2 apps").see("Remove 2 apps?").says("InkGem and WildFolio").keep("removeseveral").press("Cancel")
	v.see("Remove which apps?").offers("Back", "Remove 2 apps").tick(EveryApp, false).offers("Back").tick(EveryApp, true).offers("Back", "Remove 3 apps")
	v.tick("curiovault", false).press("Remove 2 apps").see("Remove 2 apps?").press("Remove 2 apps")
	v.see("2 apps were removed").offers("Close", "Back to the apps").keep("removedseveral")
	same(t, "what is left", strings.Join(installed(v), " "), "curiovault")
	same(t, "a note", v.tablet.Notes["inkgem"], "a note in inkgem")
	v.press("Back to the apps").see("1 update is ready").press("Remove apps…").see("Remove which apps?").press("Back").see("1 update is ready")
}

// TestRemovingSeveralWithTheirNotes asks twice, as for one app (FR-084).
func TestRemovingSeveralWithTheirNotes(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("inkgem", "1.3.1")
	v.tablet.Give("curiovault", "1.1.1")
	v.tablet.Give("wildfolio", "1.1.0")
	v.begin().see("Choose your apps").press("Remove apps…").see("Remove which apps?").tick(EveryApp, true).press("Remove 3 apps")
	v.see("Remove 3 apps?").tick("notes", true).press("Remove 3 apps").see("Delete your notes in 3 apps?").says("CurioVault, InkGem and WildFolio").press("Cancel")
	v.see("Remove which apps?").tick("wildfolio", false).press("Remove 2 apps").see("Remove 2 apps?").tick("notes", true).press("Remove 2 apps")
	v.see("Delete your notes in 2 apps?").press("Delete them").see("2 apps were removed")
	same(t, "the notes that went", v.tablet.Notes["inkgem"]+v.tablet.Notes["curiovault"], "")
	same(t, "the notes that were not asked about", v.tablet.Notes["wildfolio"], "a note in wildfolio")
}

// TestRemovingSeveralWithOneOpen is FR-088.
func TestRemovingSeveralWithOneOpen(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("inkgem", "1.3.1")
	v.tablet.Give("curiovault", "1.1.1")
	v.tablet.Give("wildfolio", "1.1.0")
	v.tablet.OpenApps["inkgem"] = true
	v.begin().see("Choose your apps").press("Remove apps…").see("Remove which apps?").tick(EveryApp, true).press("Remove 3 apps").see("Remove 3 apps?").press("Remove 3 apps")
	v.see("InkGem is open on the tablet").offers("Stop", "Skip InkGem", "I have closed it").press("Skip InkGem")
	v.until("the work after the question", func(s Scene) bool { return s.Title == "Removing 3 apps" && s.Progress.Stages[0].State == stageDone })
	v.see("1 of 3 apps was not removed").says("it is open on the tablet").offers("Close", "Back to the apps", "Try the rest again").press("Try the rest again")
	v.see("InkGem is open on the tablet").offers("Stop", "I have closed it").press("Stop").see("InkGem was not removed")
	same(t, "what is left", strings.Join(installed(v), " "), "inkgem")
}

// TestRemovingSeveralWithoutTheInternet needs no list of apps (FR-101).
func TestRemovingSeveralWithoutTheInternet(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.tablet.Give("inkgem", "1.3.1")
	v.tablet.Give("wildfolio", "1.1.0")
	v.begin().see("The list of apps could not be fetched").offers("Tablet", "Remove apps…", "Try again").press("Remove apps…")
	v.see("Remove which apps?").tick(EveryApp, true).press("Remove 2 apps").see("Remove 2 apps?").press("Remove 2 apps").see("2 apps were removed")
	v.press("Back to the apps").see("The list of apps could not be fetched").offers("Tablet", "Try again")
}
