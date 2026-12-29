package domain

import (
	"slices"
	"testing"
)

const mb = 1_000_000

func fourApps() []App {
	return []App{
		{ID: "fresh", Version: "1.0.0", Package: File{Size: 7 * mb}, Room: 16 * mb},
		{ID: "older", Version: "1.1.0", Package: File{Size: 11 * mb}, Room: 17 * mb},
		{ID: "same", Version: "1.2.0", Package: File{Size: 40 * mb}, Room: 51 * mb},
		{ID: "ahead", Version: "1.3.0", Package: File{Size: 30 * mb}, Room: 39 * mb},
	}
}

func sample() Selection {
	return Select(fourApps(), map[string]string{"older": "1.0.9", "same": "1.2.0", "ahead": "1.4.0", "stranger": "9.0"})
}

func ticked(s Selection) []string {
	var ids []string
	for _, r := range s.Rows() {
		if r.Ticked {
			ids = append(ids, r.App.ID)
		}
	}
	return ids
}

func chosen(s Selection) []string { return ids(s.ToInstall()) }

func going(s Selection) []string { return ids(s.ToRemove()) }

func ids(apps []App) []string {
	var all []string
	for _, a := range apps {
		all = append(all, a.ID)
	}
	return all
}

func expect(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

func TestBoxesStartFromTheTablet(t *testing.T) {
	t.Parallel()
	s := sample()
	expect(t, "ticked at first", ticked(s), "older")
	expect(t, "to install at first", chosen(s), "older")
	if r := s.Rows()[1]; r.Have != "1.0.9" || r.State != UpdateReady {
		t.Errorf("the row of an older app: %+v", r)
	}
}

// TestANewerList is FR-105: the boxes stay, save for an update that was not there before.
func TestANewerList(t *testing.T) {
	t.Parallel()
	apps := fourApps()
	apps[2].Version = "1.3.0"
	apps = append(apps, App{ID: "added", Version: "1.0.0"})
	now := sample().Tick("older", false).Tick("fresh", true).Against(apps)
	expect(t, "ticked", ticked(now), "fresh", "same")
	if n := now.Count(UpdateReady); n != 2 {
		t.Errorf("%d updates are ready", n)
	}
	expect(t, "with nothing before", ticked(sample().Keeping(Selection{})), "older")
}

func TestAllAndNone(t *testing.T) {
	t.Parallel()
	expect(t, "all", ticked(sample().All()), "fresh", "older", "same", "ahead")
	expect(t, "to install of all", chosen(sample().All()), "fresh", "older")
	expect(t, "none", ticked(sample().None()))
}

func TestClearingLeavesTheApp(t *testing.T) {
	t.Parallel()
	before := sample()
	after := before.Tick("older", false)
	expect(t, "to install once cleared", chosen(after))
	if r := after.Rows()[1]; r.Have != "1.0.9" {
		t.Errorf("clearing the box changed what is installed: %+v", r)
	}
	expect(t, "the earlier choice", chosen(before), "older")
	expect(t, "one ticked", chosen(before.Tick("fresh", true)), "fresh", "older")
}

func TestANewerAppIsLeft(t *testing.T) {
	t.Parallel()
	s := sample()
	if r := s.Rows()[3]; r.State != NewerOnTablet || r.Ticked {
		t.Errorf("the row of a newer app: %+v", r)
	}
	expect(t, "installing it", chosen(s.None().Tick("ahead", true)))
}

// TestWhatMayGo is FR-087: every ticked app that is on the tablet, whatever its version.
func TestWhatMayGo(t *testing.T) {
	t.Parallel()
	expect(t, "to remove of all", going(sample().All()), "older", "same", "ahead")
	expect(t, "to remove of none", going(sample().None()))
	expect(t, "one that is newer", going(sample().None().Tick("ahead", true)), "ahead")
	expect(t, "one that is not there", going(sample().None().Tick("fresh", true)))
}

// TestWhatAppsTake stays with its app when the list is read again (FR-136).
func TestWhatAppsTake(t *testing.T) {
	t.Parallel()
	s := sample().Taking(map[string]Footprint{"older": {App: 17 * mb, Saved: 160 * mb, Own: 1 * mb}, "stranger": {App: mb}})
	for _, one := range []Selection{s, s.All(), s.Against(fourApps())} {
		if got := one.Rows()[1].Takes.Total(); got != 178*mb {
			t.Errorf("an app takes %d", got)
		}
		if got := one.Rows()[0].Takes.Total(); got != 0 {
			t.Errorf("an app that is not there takes %d", got)
		}
	}
}

// TestTheRoomThatIsLeft is FR-137: an update gives back the app it replaces, never what that app saved.
func TestTheRoomThatIsLeft(t *testing.T) {
	t.Parallel()
	s := sample().Taking(map[string]Footprint{"older": {App: 15 * mb, Saved: 160 * mb}, "same": {App: 51 * mb}})
	if left := s.All().Leaves(500 * mb); left != (500-16-17+15)*mb {
		t.Errorf("%d are left", left)
	}
	if left := s.None().Leaves(500 * mb); left != 500*mb {
		t.Errorf("with nothing ticked %d are left", left)
	}
}

func TestTheTotals(t *testing.T) {
	t.Parallel()
	download, room, used := Totals(sample().All().ToInstall())
	if download != 18*mb || room != 33*mb || used != room {
		t.Errorf("totals %d, %d and %d", download, room, used)
	}
}
