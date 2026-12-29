package domain

import "testing"

// player is an app that writes 100 MB more when it is first used.
func player() App {
	return App{ID: "player", Version: "1.0.0", Package: File{Size: 60 * mb}, Room: 89 * mb, FirstUse: 100 * mb}
}

// TestWhatAFirstUseTakes is FR-140: it counts until the app has saved that much, never twice.
func TestWhatAFirstUseTakes(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		have  map[string]string
		takes Footprint
		used  int64
		left  int64
	}{
		"not installed":             {nil, Footprint{}, 189 * mb, 311 * mb},
		"an update before its use":  {map[string]string{"player": "0.9.0"}, Footprint{App: 80 * mb, Saved: 100*mb - 1}, 189 * mb, 391 * mb},
		"an update after its use":   {map[string]string{"player": "0.9.0"}, Footprint{App: 80 * mb, Saved: 100 * mb}, 89 * mb, 491 * mb},
		"an update nobody measured": {map[string]string{"player": "0.9.0"}, Footprint{}, 189 * mb, 311 * mb},
	} {
		s := Select([]App{player()}, c.have).Taking(map[string]Footprint{"player": c.takes}).All()
		download, room, used := Totals(s.ToInstall())
		if download != 60*mb || room != 89*mb || used != c.used {
			t.Errorf("%s: totals %d, %d and %d", name, download, room, used)
		}
		if left := s.Leaves(500 * mb); left != c.left {
			t.Errorf("%s: %d are left", name, left)
		}
	}
}

func TestAFirstUseThatCannotBe(t *testing.T) {
	t.Parallel()
	c := wholeCatalogue()
	c.Apps[0].FirstUse = -1
	if c.Check() == nil {
		t.Error("a first use of less than nothing was taken")
	}
}
