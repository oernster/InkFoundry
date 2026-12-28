package window

import (
	"testing"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

// earlier is the published list as it was before its last apps were added.
func earlier(missing int) domain.Catalogue {
	c := published()
	c.Apps = c.Apps[:len(c.Apps)-missing]
	return c
}

func TestRefreshing(t *testing.T) {
	t.Parallel()
	v := returning(t)
	const added = 2
	v.session.Catalogue = standin.Catalogue{Published: earlier(added)}
	v.begin().see("Choose your apps")
	before := len(v.now.List.Rows)

	v.session.Catalogue = standin.Catalogue{Published: published()}
	v.press("Refresh").see("One moment").see("Choose your apps").keep("refreshed")
	same(t, "the rows added", len(v.now.List.Rows)-before, added)
	all := published().Apps
	v.says("New on the list: " + all[len(all)-2].Name + ", " + all[len(all)-1].Name + ".")
	v.press("Refresh").see("One moment").see("Choose your apps").says("There are no new apps")
	v.press("Tablet").see("Your tablet").press("Back to the apps").see("Choose your apps")
	same(t, "what is said once the list is come back to", v.now.List.News, "")
}

func TestARefreshThatFails(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps")
	before := len(v.now.List.Rows)
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.press("Refresh").see("One moment").see("Choose your apps").says("could not be fetched just now").offers("Tablet", "Refresh")
	same(t, "rows", len(v.now.List.Rows), before)
}

func TestARefreshThatBringsANewerInkFoundry(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps")
	next := published()
	next.InkFoundry.Version = "9.0.0"
	v.session.Catalogue = standin.Catalogue{Published: next}
	v.press("Refresh").see("A newer InkFoundry is ready").press("Not now").see("Choose your apps").says("There are no new apps")
}
