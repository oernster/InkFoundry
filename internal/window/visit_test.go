package window

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

const (
	wifiAddress = "192.168.1.50"
	password    = "sample-pass"
	// patience is how long a test waits for a screen before it says that it never came.
	patience = 10 * time.Second
	// scenesFile holds the screens these visits show, for the page's own tests to draw.
	scenesFile = "../../frontend/src/testing/scenes.json"
)

var (
	errBroken = errors.New("it broke")
	update    = flag.Bool("update", false, "write the screens the page is tested with")
	kept      = struct {
		sync.Mutex
		scenes map[string]Scene
	}{scenes: map[string]Scene{}}
)

// TestMain compares every screen the visits kept with the file the page is tested with.
func TestMain(m *testing.M) {
	code := m.Run()
	if filter := flag.Lookup("test.run").Value.String(); code == 0 && filter == "" {
		code = compareScenes()
	}
	os.Exit(code)
}

func compareScenes() int {
	var text bytes.Buffer
	to := json.NewEncoder(&text)
	to.SetEscapeHTML(false)
	to.SetIndent("", " ")
	if err := to.Encode(kept.scenes); err != nil {
		fmt.Println(err)
		return 1
	}
	if *update {
		if err := os.WriteFile(scenesFile, text.Bytes(), 0o600); err != nil {
			fmt.Println(err)
			return 1
		}
		return 0
	}
	if have, err := os.ReadFile(scenesFile); err != nil || !bytes.Equal(have, text.Bytes()) {
		fmt.Println("the page is tested with other screens than these: go test ./internal/window -update", err)
		return 1
	}
	return 0
}

// visit is a session with a user at it.
type visit struct {
	t         *testing.T
	session   *Session
	clock     *standin.Clock
	tablet    *standin.Tablet
	net       *standin.Network
	known     *standin.Known
	keys      *standin.Keys
	downloads *standin.Downloads
	program   *standin.Program
	log       *standin.Log
	places    standin.Places
	shown     chan Scene
	now       Scene
	opened    []string
	openErr   error
	idle      chan struct{}
	quit      chan struct{}
	ended     chan struct{}
	bar       steady
}

// newVisit is a computer that knows no tablet, with one on its cable.
func newVisit(t *testing.T) *visit {
	clock := standin.NewClock()
	tablet := standin.NewTablet(clock)
	v := &visit{
		t: t, clock: clock, tablet: tablet,
		net:       standin.NewNetwork(map[string]*standin.Tablet{domain.CableAddress: tablet, wifiAddress: tablet}),
		keys:      &standin.Keys{Fail: map[string]error{}},
		known:     &standin.Known{Fail: map[string]error{}},
		downloads: &standin.Downloads{Altered: map[string]bool{}, Fail: map[string]error{}},
		program:   &standin.Program{Fail: map[string]error{}},
		log:       &standin.Log{}, places: standin.Places{},
		shown: make(chan Scene, 100_000), idle: make(chan struct{}), quit: make(chan struct{}), ended: make(chan struct{}),
	}
	connector := application.Connector{Dialer: v.net, Keys: v.keys, Known: v.known, Clock: clock, Log: v.log}
	runs := 0
	v.session = NewSession(Parts{
		Finder: application.Finder{Connector: connector, Networks: v.net},
		Preparer: application.Preparer{Connector: connector, Downloads: v.downloads, Work: &application.Work{},
			Run: func() string { runs++; return fmt.Sprint("run", runs) }},
		Installer: application.Installer{Downloads: v.downloads, Log: v.log},
		Renewer:   application.Renewer{Downloads: v.downloads, Program: v.program, Log: v.log},
		Catalogue: standin.Catalogue{Published: published()},
		Places:    v.places, Log: v.log, LogFile: `C:\Logs\InkFoundry.log`, Version: "1.0.0",
		Idle: func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-v.idle:
				if ctx.Err() != nil {
					// It was meant for the page that followed.
					go func() { v.idle <- struct{}{} }()
					return ctx.Err()
				}
				return nil
			}
		},
		Slow: func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() },
		Show: func(s Scene) { v.bar.watch(v.t, s); v.shown <- s },
		Open: func(address string) error { v.opened = append(v.opened, address); return v.openErr },
		Quit: func() { close(v.quit) },
	})
	return v
}

// returning is a visit from a computer that has prepared this tablet and reached it over Wi-Fi.
func returning(t *testing.T) *visit {
	v := newVisit(t)
	v.tablet.Prepared()
	v.tablet.WiFiOn = true
	key, err := v.keys.Create()
	if err != nil {
		t.Fatal(err)
	}
	v.tablet.Keys = []string{key.Public}
	v.known.All = []application.Known{{Identity: v.tablet.Identity, Address: wifiAddress, PreparedFor: v.tablet.Software}}
	v.net.Put(domain.CableAddress, nil)
	return v
}

func file(name string, size int64) domain.File {
	return domain.File{URL: "https://example.com/" + name, SHA256: strings.Repeat("a1", 32), Size: size}
}

func published() domain.Catalogue {
	const mb = 1_000_000
	app := func(id, name, line, version string, download, room int64) domain.App {
		return domain.App{ID: id, Name: name, Line: line, Version: version, Icon: "data:image/png;base64,iVBORw0=",
			Package: file(id+"/"+version, download*mb), Room: room * mb}
	}
	board := app("inkboard", "InkBoard", "A dashboard", "1.1.2", 6, 11)
	board.NeedsPlace = true
	vault := app("curiovault", "CurioVault", "An illustrated encyclopaedia", "1.1.1", 11, 17)
	vault.Grows = true
	return domain.Catalogue{
		Format:     domain.CatalogueFormat,
		InkFoundry: domain.Release{Version: "1.0.0", Page: "https://example.com/inkfoundry"},
		Sets:       []domain.PrepSet{{Software: []string{"3.29"}, Xovi: file("xovi/19", 1), AppLoad: file("appload/0.6.0", 1)}},
		Apps: []domain.App{
			app("inkquirer", "The Inkquirer", "A newspaper", "1.1.2", 7, 12), board,
			vault,
			app("inkcosmos", "InkCosmos", "A tour of the universe", "1.0.3", 123, 130),
			app("inkgem", "InkGem", "A cabinet of gemstones", "1.3.1", 40, 51),
			app("wildfolio", "WildFolio", "A nature field guide", "1.1.0", 56, 63),
		},
	}
}

// begin runs the session until the test ends.
func (v *visit) begin() *visit {
	v.t.Helper()
	ctx, stop := context.WithCancel(v.t.Context())
	go func() { v.session.Run(ctx); close(v.ended) }()
	v.t.Cleanup(func() {
		stop()
		<-v.ended
		if left := v.tablet.Connections(); left != 0 {
			v.t.Errorf("%d connections were left open", left)
		}
	})
	return v
}

// see waits for the screen with that title.
func (v *visit) see(title string) *visit {
	v.t.Helper()
	return v.until("the screen "+title, func(s Scene) bool { return s.Title == title })
}

func (v *visit) until(what string, is func(Scene) bool) *visit {
	v.t.Helper()
	late := time.After(patience)
	for {
		select {
		case v.now = <-v.shown:
			if is(v.now) {
				return v
			}
		case <-late:
			v.t.Fatalf("%s never came; the last one was %+v", what, v.now)
		}
	}
}

// keep saves the screen shown for the page's tests, without what differs from run to run.
func (v *visit) keep(name string) *visit {
	kept.Lock()
	defer kept.Unlock()
	scene := v.now
	scene.Serial, scene.Page = 0, 0
	if before, there := kept.scenes[name]; there && say(before) != say(scene) {
		v.t.Errorf("two different screens are kept as %s", name)
	}
	kept.scenes[name] = scene
	return v
}

// buttons are all the buttons of a screen.
func buttons(s Scene) []Action {
	all := slices.Clone(s.Actions)
	add := func(a *Action) {
		if a != nil {
			all = append(all, *a)
		}
	}
	for _, boxes := range [][]Box{s.Choices, s.Boxes} {
		for _, b := range boxes {
			add(b.Action)
		}
	}
	for _, f := range s.Facts {
		add(f.Action)
	}
	if s.Field != nil {
		add(&s.Field.Send)
	}
	if s.List != nil {
		add(s.List.Ready)
	}
	return all
}

func labels(s Scene) []string {
	var all []string
	for _, a := range buttons(s) {
		all = append(all, a.Label)
	}
	return all
}

// press presses the button with that label.
func (v *visit) press(label string) *visit {
	v.t.Helper()
	return v.enter(label, "")
}

// enter presses it with something typed.
func (v *visit) enter(label, text string) *visit {
	v.t.Helper()
	for _, a := range buttons(v.now) {
		if a.Label == label {
			v.session.Choose(v.now.Page, a.Key, text)
			return v
		}
	}
	v.t.Fatalf("%q has no button %q but %q", v.now.Title, label, labels(v.now))
	return v
}

// more presses the button of an app's row.
func (v *visit) more(id string) *visit {
	v.t.Helper()
	v.session.Choose(v.now.Page, v.row(id).More.Key, "")
	return v
}

func (v *visit) row(id string) Row {
	v.t.Helper()
	for _, r := range v.now.List.Rows {
		if r.ID == id {
			return r
		}
	}
	v.t.Fatalf("there is no row %s", id)
	return Row{}
}

// tick ticks or clears a box and waits for the page with it changed.
func (v *visit) tick(name string, on bool) *visit {
	v.t.Helper()
	page := v.now.Page
	v.session.Tick(page, name, on)
	return v.until("the page with "+name+" changed", func(s Scene) bool { return s.Page == page })
}

// closes waits for the program to end.
func (v *visit) closes() {
	v.t.Helper()
	select {
	case <-v.quit:
	case <-time.After(patience):
		v.t.Fatal("the program did not end")
	}
}

func (v *visit) offers(want ...string) *visit {
	v.t.Helper()
	if got := labels(v.now); !slices.Equal(got, want) {
		v.t.Errorf("%q offers %q, want %q", v.now.Title, got, want)
	}
	return v
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// say is everything a screen says, to look for words in.
func say(s Scene) string {
	text, _ := json.Marshal(s)
	return string(text)
}

func (v *visit) says(words ...string) *visit {
	v.t.Helper()
	for _, w := range words {
		if !strings.Contains(say(v.now), w) {
			v.t.Errorf("%q does not say %q: %s", v.now.Title, w, say(v.now))
		}
	}
	return v
}

func always(err error) func() error { return func() error { return err } }

func installed(v *visit) []string { return slices.Sorted(maps.Keys(v.tablet.Apps)) }
