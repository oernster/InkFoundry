package window

import (
	"testing"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

const nothingNew = "Just checked. There are no new apps."

// earlier is the published list as it was before its last apps were added.
func earlier(missing int) domain.Catalogue {
	c := published()
	c.Apps = c.Apps[:len(c.Apps)-missing]
	return c
}

func versionOf(t *testing.T, id string) string {
	t.Helper()
	for _, app := range published().Apps {
		if app.ID == id {
			return app.Version
		}
	}
	t.Fatalf("no %s is published", id)
	return ""
}

// raised is the published list with a newer version of one app.
func raised(id string) standin.Catalogue {
	c := published()
	for i := range c.Apps {
		if c.Apps[i].ID == id {
			c.Apps[i].Version = "9.0.0"
		}
	}
	return standin.Catalogue{Published: c}
}

// check presses the button in the header.
func (v *visit) check() *visit {
	v.t.Helper()
	v.session.Check(v.t.Context())
	return v
}

// news waits for what stands beside the title of the list.
func (v *visit) news(words string) *visit {
	v.t.Helper()
	return v.until("the news "+words, func(s Scene) bool { return s.List != nil && s.List.News == words })
}

// apps waits for what the header says of the apps.
func (v *visit) apps(words string) *visit {
	v.t.Helper()
	return v.until("the header saying "+words, func(s Scene) bool { return s.Update.Apps == words })
}

// TestACheckOnTheListOfApps is FR-105: the new list takes the place of the one shown.
func TestACheckOnTheListOfApps(t *testing.T) {
	t.Parallel()
	v := returning(t)
	const added = 2
	v.session.Catalogue = standin.Catalogue{Published: earlier(added)}
	v.tablet.Give("inkcosmos", versionOf(t, "inkcosmos"))
	all := published().Apps
	last := all[len(all)-1]
	// It is on the tablet before it is on the list.
	v.tablet.Give(last.ID, last.Version)
	v.begin().see("Choose your apps").tick("curiovault", true)
	same(t, "the header at first", v.now.Update.Apps, "Apps: all up to date")
	before := len(v.now.List.Rows)

	v.session.Catalogue = raised("inkcosmos")
	v.check().see("One moment").see("1 update is ready").keep("refreshed")
	v.says("New on the list: " + all[len(all)-2].Name + ", " + last.Name + ".")
	same(t, "the header", v.now.Update.Apps, "Apps: 1 update ready")
	same(t, "the rows added", len(v.now.List.Rows)-before, added)
	same(t, "the box that was ticked", v.row("curiovault").On, true)
	same(t, "the box of the update", v.row("inkcosmos").On, true)
	same(t, "the app that was there already", v.row(last.ID).Standing, standsInstalled)
	v.check().news(nothingNew)
	v.press("Tablet").see("Your tablet").press("Back to the apps").see("1 update is ready")
	same(t, "what is said once the list is come back to", v.now.List.News, "")
}

// TestACheckElsewhere leaves the page alone; the list takes what it brought when it is next shown.
func TestACheckElsewhere(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("inkgem", versionOf(t, "inkgem"))
	v.begin().see("Choose your apps").more("inkgem").until("its own screen", func(s Scene) bool { return s.Screen == screenPlain })
	page := v.now.Page
	v.session.Catalogue = raised("inkgem")
	v.check().apps("Apps: 1 update ready")
	same(t, "the page", v.now.Page, page)
	v.press("Back").see("One moment").see("1 update is ready").press("Tablet").see("Your tablet")

	v.session.Catalogue = standin.Catalogue{Published: published()}
	v.check().apps("Apps: all up to date").press("Back to the apps").see("Choose your apps")
}

// TestACheckWithNoTablet says when the apps can be checked.
func TestACheckWithNoTablet(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.begin().see("Welcome")
	same(t, "before it is asked", v.now.Update.Apps, "")
	v.check().apps(appsUnknown).keep("checkedearly")
	same(t, "InkFoundry", v.now.Update.Words, "the latest version")
}

// TestATabletWithNoApps claims nothing is up to date where nothing is.
func TestATabletWithNoApps(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps")
	same(t, "the header", v.now.Update.Apps, "Apps: none on the tablet")
}

// TestACheckThatFails is FR-106.
func TestACheckThatFails(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps").tick("inkgem", true)
	page := v.now.Page
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.check().stands("unknown", "could not check for updates", "")
	same(t, "what is claimed of the apps", v.session.Scene().Update.Apps, "")
	same(t, "the page", v.now.Page, page)
	same(t, "the box that was ticked", v.row("inkgem").On, true)
}

// TestACheckOnceTheInternetIsBack brings the list where there was none.
func TestACheckOnceTheInternetIsBack(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.begin().see("The list of apps could not be fetched")
	v.session.Catalogue = standin.Catalogue{Published: published()}
	v.check().see("Choose your apps")
}

// TestALateNewerInkFoundry is FR-086 where the first look failed and a later one did not.
func TestALateNewerInkFoundry(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.begin().see("The list of apps could not be fetched")
	v.session.Catalogue = newer(true)
	v.press("Try again").see("A newer InkFoundry is ready").press("Not now").see("Choose your apps")
}
