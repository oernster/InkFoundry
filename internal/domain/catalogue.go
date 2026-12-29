package domain

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
)

// CatalogueFormat is the form of catalogue this InkFoundry reads.
const CatalogueFormat = 1

// File is something to download: where it is, what it must hash to and its
// size in bytes.
type File struct {
	URL    string
	SHA256 string
	Size   int64
}

// App is one app of the catalogue.
type App struct {
	// ID is its folder's name on the tablet, so its form is strict.
	ID      string
	Name    string
	Line    string
	Version string
	// Icon is a small PNG held in the catalogue itself, as a data address, so that showing
	// the list asks no server for anything; empty for an app that brings none.
	Icon    string
	Package File
	// Room is what it takes on the tablet, in bytes.
	Room int64
	// FirstUse is what it writes besides when it is first used, once, in bytes: a program it
	// carries packed (FR-140). It needs no Wi-Fi for that.
	FirstUse int64
	// NeedsPlace is true of an app that must be told where it is (FR-090).
	NeedsPlace bool
	// Grows is true of an app that saves much of what it fetches, so that its own size is only the
	// start of what it takes (FR-136).
	Grows bool
}

// PrepSet is the preparation that suits some versions of the tablet's software.
type PrepSet struct {
	// Software lists the versions it was tried on, such as 3.29; each covers
	// everything that starts with it.
	Software []string
	Xovi     File
	AppLoad  File
}

// Release is a published InkFoundry.
type Release struct {
	Version string
	Page    string
	// Setup is the setup program InkFoundry updates itself from; empty in a list that does not state it.
	Setup File
}

// ReplacesItself tells whether the release names a file to update with (FR-089).
func (r Release) ReplacesItself() bool { return r.Setup != File{} }

// Catalogue is what can be put on a tablet.
type Catalogue struct {
	Format     int
	InkFoundry Release
	Sets       []PrepSet
	Apps       []App
	// Unasked is true when nobody could say whether a newer InkFoundry than InkFoundry is out.
	Unasked bool
}

var (
	idForm   = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)
	sumForm  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	iconForm = regexp.MustCompile(`^data:image/png;base64,[A-Za-z0-9+/]+=*$`)
)

// IsID tells whether a word may name an app's folder on the tablet.
func IsID(word string) bool { return idForm.MatchString(word) }

// Check refuses a catalogue that is not whole (FR-100): a wrong word in it
// could otherwise reach a command on the tablet.
func (c Catalogue) Check() error {
	if c.Format != CatalogueFormat {
		return fmt.Errorf("the catalogue is of form %d; this InkFoundry reads form %d", c.Format, CatalogueFormat)
	}
	if err := c.InkFoundry.Check(); err != nil {
		return fmt.Errorf("InkFoundry's own entry: %w", err)
	}
	for i, s := range c.Sets {
		if err := s.check(); err != nil {
			return fmt.Errorf("preparation set %d: %w", i+1, err)
		}
	}
	if len(c.Apps) == 0 {
		return errors.New("the catalogue holds no apps")
	}
	seen := map[string]bool{}
	for i, a := range c.Apps {
		if err := a.check(); err != nil {
			return fmt.Errorf("app %d: %w", i+1, err)
		}
		if seen[a.ID] {
			return fmt.Errorf("app %d: %s is there twice", i+1, a.ID)
		}
		seen[a.ID] = true
	}
	return nil
}

// Check refuses a release that is not whole.
func (r Release) Check() error {
	if _, err := versionParts(r.Version); err != nil {
		return err
	}
	if r.ReplacesItself() {
		if err := r.Setup.check(); err != nil {
			return err
		}
	}
	return checkAddress(r.Page)
}

func (s PrepSet) check() error {
	if len(s.Software) == 0 {
		return errors.New("it names no software")
	}
	for _, v := range s.Software {
		if _, err := versionParts(v); err != nil {
			return err
		}
	}
	return errors.Join(s.Xovi.check(), s.AppLoad.check())
}

func (a App) check() error {
	if !IsID(a.ID) {
		return fmt.Errorf("%q cannot name a folder", a.ID)
	}
	if a.Name == "" {
		return fmt.Errorf("%s has no name", a.ID)
	}
	if a.Icon != "" && !iconForm.MatchString(a.Icon) {
		return fmt.Errorf("%s has an icon that is not a PNG held in the catalogue", a.ID)
	}
	if a.Room <= 0 {
		return fmt.Errorf("%s states no size on the tablet", a.ID)
	}
	if a.FirstUse < 0 {
		return fmt.Errorf("%s states less than nothing for its first use", a.ID)
	}
	if _, err := versionParts(a.Version); err != nil {
		return fmt.Errorf("%s: %w", a.ID, err)
	}
	if err := a.Package.check(); err != nil {
		return fmt.Errorf("%s: %w", a.ID, err)
	}
	return nil
}

func (f File) check() error {
	if !sumForm.MatchString(f.SHA256) {
		return fmt.Errorf("%q is not a SHA-256", f.SHA256)
	}
	if f.Size <= 0 {
		return errors.New("a file states no size")
	}
	return checkAddress(f.URL)
}

// checkAddress accepts only a whole address over HTTPS.
func checkAddress(address string) error {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("%q is not an https address", address)
	}
	return nil
}

// NewerThan gives the published InkFoundry when it is newer than the one
// running (FR-086). A build with no proper version is told nothing.
func (c Catalogue) NewerThan(running string) (Release, bool) {
	order, err := Compare(running, c.InkFoundry.Version)
	return c.InkFoundry, err == nil && order < 0
}
