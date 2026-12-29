// Package catalogue reads and writes the published list of apps as JSON. The program reads
// it; the command that publishes it writes it, so the two cannot disagree on its form.
package catalogue

import (
	"encoding/json"
	"fmt"

	"inkfoundry/internal/domain"
)

type file struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type app struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Line       string `json:"line"`
	Version    string `json:"version"`
	Icon       string `json:"icon"`
	Package    file   `json:"package"`
	Room       int64  `json:"room"`
	FirstUse   int64  `json:"firstUse,omitempty"`
	NeedsPlace bool   `json:"needsPlace,omitempty"`
	Grows      bool   `json:"grows,omitempty"`
}

type set struct {
	Software []string `json:"software"`
	Xovi     file     `json:"xovi"`
	AppLoad  file     `json:"appLoad"`
}

type release struct {
	Version string `json:"version"`
	Page    string `json:"page"`
	// Setup has a name of its own. An InkFoundry from before 1.11.0 looks for program, which it puts
	// in place as it is: finding none it opens the download page.
	Setup file `json:"setup,omitzero"`
}

type whole struct {
	Format      int     `json:"format"`
	InkFoundry  release `json:"inkFoundry"`
	Preparation []set   `json:"preparation"`
	Apps        []app   `json:"apps"`
}

// Read understands a catalogue in full or refuses it (FR-100). Its values are checked
// too, since some of them reach commands on the tablet.
func Read(text []byte) (domain.Catalogue, error) {
	var w whole
	// Unmarshal refuses anything after the end as well.
	if err := json.Unmarshal(text, &w); err != nil {
		return domain.Catalogue{}, fmt.Errorf("the catalogue cannot be read: %w", err)
	}
	c := domain.Catalogue{Format: w.Format, InkFoundry: domain.Release{
		Version: w.InkFoundry.Version, Page: w.InkFoundry.Page, Setup: domain.File(w.InkFoundry.Setup)}}
	for _, s := range w.Preparation {
		c.Sets = append(c.Sets, domain.PrepSet{Software: s.Software, Xovi: domain.File(s.Xovi), AppLoad: domain.File(s.AppLoad)})
	}
	for _, a := range w.Apps {
		c.Apps = append(c.Apps, domain.App{ID: a.ID, Name: a.Name, Line: a.Line, Version: a.Version, Icon: a.Icon,
			Package: domain.File(a.Package), Room: a.Room, FirstUse: a.FirstUse, NeedsPlace: a.NeedsPlace, Grows: a.Grows})
	}
	if err := c.Check(); err != nil {
		return domain.Catalogue{}, err
	}
	return c, nil
}

// Write gives a catalogue's text, refusing one that Read would refuse.
func Write(c domain.Catalogue) ([]byte, error) {
	if err := c.Check(); err != nil {
		return nil, err
	}
	w := whole{Format: c.Format, InkFoundry: release{
		Version: c.InkFoundry.Version, Page: c.InkFoundry.Page, Setup: file(c.InkFoundry.Setup)}}
	for _, s := range c.Sets {
		w.Preparation = append(w.Preparation, set{Software: s.Software, Xovi: file(s.Xovi), AppLoad: file(s.AppLoad)})
	}
	for _, a := range c.Apps {
		w.Apps = append(w.Apps, app{ID: a.ID, Name: a.Name, Line: a.Line, Version: a.Version, Icon: a.Icon,
			Package: file(a.Package), Room: a.Room, FirstUse: a.FirstUse, NeedsPlace: a.NeedsPlace, Grows: a.Grows})
	}
	return json.MarshalIndent(w, "", "  ")
}
