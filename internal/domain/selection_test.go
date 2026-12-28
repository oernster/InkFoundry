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

func chosen(s Selection) []string {
	var ids []string
	for _, a := range s.ToInstall() {
		ids = append(ids, a.ID)
	}
	return ids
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
	expect(t, "ticked at first", ticked(s), "older", "same")
	expect(t, "to install at first", chosen(s), "older")
	if r := s.Rows()[1]; r.Have != "1.0.9" || r.State != UpdateReady {
		t.Errorf("the row of an older app: %+v", r)
	}
}

func TestAllAndNone(t *testing.T) {
	t.Parallel()
	expect(t, "all", ticked(sample().All()), "fresh", "older", "same")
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
	expect(t, "ticking it", chosen(s.None().Tick("ahead", true)))
}

// TestWhatMayGo is FR-087: every app on the tablet, whatever its version, all clear at first.
func TestWhatMayGo(t *testing.T) {
	t.Parallel()
	s := sample().Leaving()
	for _, r := range s.Rows() {
		if r.State == NotInstalled || r.Ticked {
			t.Errorf("%s is %v with its box %v", r.App.ID, r.State, r.Ticked)
		}
	}
	if len(s.Rows()) == 0 || len(s.Ticked()) != 0 {
		t.Fatalf("%d may go, %d are ticked", len(s.Rows()), len(s.Ticked()))
	}
	if all := s.All(); len(all.Ticked()) != len(s.Rows()) {
		t.Errorf("%d of %d can be ticked", len(all.Ticked()), len(s.Rows()))
	}
	first := s.Rows()[0].App.ID
	if one := s.Tick(first, true).Ticked(); len(one) != 1 || one[0].ID != first {
		t.Errorf("ticking %s gave %v", first, one)
	}
}

func TestTheTotals(t *testing.T) {
	t.Parallel()
	download, room := Totals(sample().All().ToInstall())
	if download != 18*mb || room != 33*mb {
		t.Errorf("totals %d and %d", download, room)
	}
}
