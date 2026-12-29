package application_test

import (
	"fmt"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

func published(apps ...domain.App) domain.Catalogue {
	return domain.Catalogue{
		Format:     domain.CatalogueFormat,
		InkFoundry: domain.Release{Version: "1.0.0", Page: "https://example.com/inkfoundry"},
		Sets:       sets(), Apps: apps,
	}
}

func TestWithoutTheInternet(t *testing.T) {
	t.Parallel()
	_, err := application.LoadCatalogue(t.Context(), standin.Catalogue{Err: errBroken})
	fails(t, "a catalogue that cannot be fetched", err, errBroken)

	// What needs no catalogue still works: starting AppLoad, removal and forgetting.
	w := newWorld()
	w.tablet.Prepared().Hooked = false
	w.tablet.Give("inkgem", "1.3.1")
	w.tablet.Give("curiovault", "1.1.0")
	w.tablet.Give("Not One of Ours", "1")
	l := w.link(t)
	same(t, "AppLoad started", w.preparer.StartAppLoad(t.Context(), l).Good, true)
	apps, err := application.OnTablet(t.Context(), l)
	fails(t, "listing the tablet's apps", err, nil)
	same(t, "apps listed", fmt.Sprint(len(apps), apps[0].Name, apps[1].Version), "2curiovault1.3.1")
	v, err := w.installer.Remove(t.Context(), l, []domain.App{apps[1]}, application.Removal{}, &user{})
	fails(t, "removing", err, nil)
	same(t, "removed", v.Good, true)
	fails(t, "forgetting", w.connect.Forget(t.Context(), l), nil)
}

func TestAFifteenthApp(t *testing.T) {
	t.Parallel()
	var apps []domain.App
	for n := range 15 {
		apps = append(apps, app(fmt.Sprint("app", n+1), "1.0.0"))
	}
	c, err := application.LoadCatalogue(t.Context(), standin.Catalogue{Published: published(apps...)})
	fails(t, "loading", err, nil)
	w := newWorld()
	w.tablet.Give("app1", "0.9.0")
	shown, err := application.ListApps(t.Context(), w.link(t), c.Apps)
	fails(t, "listing", err, nil)
	same(t, "apps shown", len(shown.Rows()), 15)
	same(t, "the first is out of date", shown.Rows()[0].State, domain.UpdateReady)
}

// TestSizesThatCannotBeMeasured keeps a size from costing the list (FR-136).
func TestSizesThatCannotBeMeasured(t *testing.T) {
	t.Parallel()
	apps := []domain.App{app("inkgem", "1.3.1")}
	for name, at := range map[string]struct {
		method string
		fault  error
		want   error
		total  int64
	}{
		"nothing wrong":     {"", nil, nil, standin.Usual.Total()},
		"a size":            {"Footprints", errBroken, nil, 0},
		"a lost connection": {"Footprints", application.ErrLost, application.ErrLost, 0},
		"the apps":          {"Installed", errBroken, errBroken, 0},
	} {
		w := newWorld()
		w.tablet.Give("inkgem", "1.3.0")
		w.tablet.Before[at.method] = always(at.fault)
		shown, err := application.ListApps(t.Context(), w.link(t), apps)
		fails(t, name, err, at.want)
		if at.want == nil {
			same(t, name, shown.Rows()[0].Takes.Total(), at.total)
		}
	}
}

func TestACatalogueThatIsNotWhole(t *testing.T) {
	t.Parallel()
	c, err := application.LoadCatalogue(t.Context(), standin.Catalogue{Published: published(app("../xovi", "1.0.0"))})
	if err == nil || len(c.Apps) != 0 {
		t.Errorf("a catalogue with a path in it was accepted: %v, %v", c, err)
	}
}
