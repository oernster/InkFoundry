package tablet

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"

	"inkfoundry/internal/application"
)

const (
	app     = "sample"
	inPlace = "home/xovi/exthome/appload/" + app
	waiting = "home/.inkfoundry/" + app
)

func piece(t *testing.T, name, body string) application.Piece {
	t.Helper()
	return application.Piece{Name: name, Path: local(t, body), Size: int64(len(body)), SHA256: sum(body)}
}

func sum(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

// hold copies the program of the app to its holding folder.
func hold(t *testing.T, tablet application.Tablet, body string) {
	t.Helper()
	must(t, tablet.Hold(t.Context(), app, piece(t, app, body), func(int64) {}))
}

func TestAnAppIsHeldThenSwapped(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	// Every byte value, so nothing on the way may change a line's end or stop at a zero.
	var every strings.Builder
	for i := range 100_000 {
		every.WriteByte(byte(i))
	}
	for _, body := range []string{"the first version", every.String()} {
		was := w.read(inPlace + "/" + app)
		p, sent := piece(t, app, body), int64(0)
		must(t, tablet.Hold(t.Context(), app, p, func(n int64) { sent = n }))
		same(t, "bytes told of", sent, p.Size)
		same(t, "the app while another waits", w.read(inPlace+"/"+app), was)
		held, err := tablet.Held(t.Context(), app)
		must(t, err)
		same(t, "the sum of what waits", held[app], p.SHA256)
		for range 2 {
			must(t, tablet.Swap(t.Context(), app))
			same(t, "the app is the new one", w.read(inPlace+"/"+app) == body, true)
			same(t, "something still waits", w.has(waiting), false)
		}
	}
	held, err := tablet.Held(t.Context(), app)
	must(t, err)
	same(t, "files held of nothing", len(held), 0)
}

// TestASwapCutShort begins at each place where the tablet itself may have gone down.
func TestASwapCutShort(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		app, old, new string
		swap, drop    string
	}{
		"before it began":     {"old", "", "new", "new", "old"},
		"the old one aside":   {"", "old", "new", "new", "old"},
		"the new one in":      {"new", "old", "", "new", "new"},
		"a first install":     {"", "", "new", "new", ""},
		"the old one alone":   {"", "old", "", "old", "old"},
		"an older one's rest": {"old", "older", "new", "new", "old"},
	} {
		for _, dropping := range []bool{false, true} {
			w := newWorld(t)
			for folder, body := range map[string]string{inPlace: c.app, waiting + "/old": c.old, waiting + "/new": c.new} {
				if body != "" {
					w.put(folder+"/"+app, body)
				}
			}
			tablet, want, did := w.open(), c.swap, tabletSwap
			if dropping {
				want, did = c.drop, tabletDrop
			}
			must(t, did(t, tablet))
			same(t, fmt.Sprintf("%s, dropping %v", name, dropping), w.read(inPlace+"/"+app), want)
			same(t, fmt.Sprintf("%s, dropping %v: something is left behind", name, dropping), w.has("home/.inkfoundry"), false)
		}
	}
	w := newWorld(t)
	if err := w.open().Swap(t.Context(), app); err == nil {
		t.Error("swapping nothing for nothing did not fail")
	}
}

// TestTheOnlyCopyStays: an old app that cannot be put back is not deleted.
func TestTheOnlyCopyStays(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.put(waiting+"/old/"+app, "old")
	// A file where the folder of apps should be: nothing can be moved there.
	w.put("home/xovi/exthome/appload", "")
	tablet := w.open()
	if tablet.DropHeld(t.Context(), app) == nil || tablet.Swap(t.Context(), app) == nil {
		t.Error("an app that could not be put back was not told of")
	}
	same(t, "the only copy", w.read(waiting+"/old/"+app), "old")
}

func tabletSwap(t *testing.T, tablet application.Tablet) error { return tablet.Swap(t.Context(), app) }
func tabletDrop(t *testing.T, tablet application.Tablet) error {
	return tablet.DropHeld(t.Context(), app)
}

func TestRemovingKeepsTheNotes(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	hold(t, tablet, "program")
	must(t, tablet.Swap(t.Context(), app))
	for _, name := range []string{"home/.config/sample/note", "home/.cache/sample/page", "home/.config/other/note", inPlace + "2/" + app} {
		w.put(name, "kept")
	}
	w.put("home/.cache/other/page", "kept")
	must(t, tablet.RemoveSaved(t.Context(), app))
	same(t, "what it saved, once cleared", w.has("home/.cache/sample"), false)
	same(t, "its notes, once that was cleared", w.read("home/.config/sample/note"), "kept")
	same(t, "the app, once that was cleared", w.has(inPlace), true)
	same(t, "what another app saved", w.read("home/.cache/other/page"), "kept")
	w.put("home/.cache/sample/page", "kept")
	must(t, tablet.RemoveApp(t.Context(), app))
	same(t, "the app", w.has(inPlace), false)
	same(t, "its notes", w.read("home/.config/sample/note"), "kept")
	must(t, tablet.RemoveNotes(t.Context(), app))
	same(t, "its notes after a second yes", w.has("home/.config/sample") || w.has("home/.cache/sample"), false)
	same(t, "another app's notes", w.read("home/.config/other/note"), "kept")
	same(t, "another app", w.has(inPlace+"2"), true)
}

func TestSettingsAreNotReplaced(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	has, err := tablet.HasSettings(t.Context(), app)
	must(t, err)
	same(t, "settings before", has, false)
	for _, text := range []string{`{"placeName":"Sample's Town"}`, "another"} {
		must(t, tablet.WriteSettings(t.Context(), app, []byte(text)))
	}
	same(t, "the settings", w.read("home/.config/sample/settings.json"), `{"placeName":"Sample's Town"}`)
	same(t, "half a file", w.has("home/.config/sample/settings.json.new"), false)
}

// TestAnAppThatRuns finds an app by the program its process runs, not by its name.
func TestAnAppThatRuns(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	w.put(inPlace+"/"+app, "program")
	w.put("proc/7/exe", "another program")
	open, err := tablet.Open(t.Context(), app)
	must(t, err)
	same(t, "open while another runs", open, false)
	// A hard link is one and the same file, as a process's exe is.
	must(t, os.MkdirAll(w.path("proc/8"), 0o755))
	must(t, os.Link(w.path(inPlace+"/"+app), w.path("proc/8/exe")))
	open, err = tablet.Open(t.Context(), app)
	must(t, err)
	same(t, "open while it runs", open, true)
}

// TestOnlyAnID holds every word that is no id out of the commands, which delete.
func TestOnlyAnID(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	ctx := t.Context()
	w.set(func(s *server) { s.commands = nil })
	for _, id := range []string{"", ".", "..", "/", "a b", "../home", "A", "$(reboot)", "a;b"} {
		_, open := tablet.Open(ctx, id)
		_, held := tablet.Held(ctx, id)
		_, has := tablet.HasSettings(ctx, id)
		for n, err := range []error{open, held, has, tablet.Hold(ctx, id, piece(t, "x", "x"), func(int64) {}), tablet.Swap(ctx, id), tablet.DropHeld(ctx, id),
			tablet.RemoveApp(ctx, id), tablet.RemoveNotes(ctx, id), tablet.RemoveSaved(ctx, id), tablet.WriteSettings(ctx, id, nil)} {
			if err == nil {
				t.Errorf("method %d accepted %q", n, id)
			}
		}
	}
	w.set(func(s *server) { same(t, "commands sent", len(s.commands), 0) })
}
