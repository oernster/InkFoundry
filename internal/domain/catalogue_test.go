package domain

import (
	"strings"
	"testing"
)

func file(name string) File {
	return File{URL: "https://example.com/" + name, SHA256: strings.Repeat("a1", 32), Size: 10}
}

func wholeCatalogue() Catalogue {
	return Catalogue{
		Format:     CatalogueFormat,
		InkFoundry: Release{Version: "1.1.0", Page: "https://example.com/inkfoundry"},
		Sets:       []PrepSet{{Software: []string{"3.29"}, Xovi: file("xovi"), AppLoad: file("appload")}},
		Apps: []App{
			{ID: "inkgem", Name: "InkGem", Version: "1.3.1", Icon: "data:image/png;base64,iVBORw0=", Package: file("inkgem"), Room: 51},
			{ID: "inkboard", Name: "InkBoard", Version: "1.1.2", Package: file("inkboard"), Room: 11},
		},
	}
}

func TestAWholeCatalogue(t *testing.T) {
	t.Parallel()
	if err := wholeCatalogue().Check(); err != nil {
		t.Errorf("a whole catalogue was refused: %v", err)
	}
}

func TestACatalogueThatIsNotWhole(t *testing.T) {
	t.Parallel()
	for name, spoil := range map[string]func(*Catalogue){
		"another form":              func(c *Catalogue) { c.Format = 2 },
		"a setup not checked":       func(c *Catalogue) { c.InkFoundry.Setup = File{URL: "https://example.com/InkFoundrySetup.exe", Size: 1} },
		"no version of InkFoundry":  func(c *Catalogue) { c.InkFoundry.Version = "" },
		"no page of InkFoundry":     func(c *Catalogue) { c.InkFoundry.Page = "" },
		"no apps":                   func(c *Catalogue) { c.Apps = nil },
		"a set for no software":     func(c *Catalogue) { c.Sets[0].Software = nil },
		"a set for a strange one":   func(c *Catalogue) { c.Sets[0].Software = []string{"3.x"} },
		"a set with no checksum":    func(c *Catalogue) { c.Sets[0].Xovi.SHA256 = "" },
		"AppLoad over plain http":   func(c *Catalogue) { c.Sets[0].AppLoad.URL = "http://example.com/a" },
		"an app twice":              func(c *Catalogue) { c.Apps[1].ID = "inkgem" },
		"an app that climbs out":    func(c *Catalogue) { c.Apps[0].ID = "../xovi" },
		"an app that is a command":  func(c *Catalogue) { c.Apps[0].ID = "a; rm" },
		"an app with no name":       func(c *Catalogue) { c.Apps[0].Name = "" },
		"an app with no version":    func(c *Catalogue) { c.Apps[0].Version = "" },
		"an app of no size":         func(c *Catalogue) { c.Apps[0].Room = 0 },
		"an icon from elsewhere":    func(c *Catalogue) { c.Apps[0].Icon = "https://example.com/i.png" },
		"a package of no size":      func(c *Catalogue) { c.Apps[0].Package.Size = 0 },
		"a package with no address": func(c *Catalogue) { c.Apps[0].Package.URL = "https://" },
		"an address that is none":   func(c *Catalogue) { c.Apps[0].Package.URL = "https://a b\x7f" },
	} {
		c := wholeCatalogue()
		spoil(&c)
		if c.Check() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestANewerInkFoundry(t *testing.T) {
	t.Parallel()
	c := wholeCatalogue()
	for running, want := range map[string]bool{"1.0.0": true, "1.1.0": false, "1.2.0": false, "0.0.0-dev": false} {
		if release, newer := c.NewerThan(running); newer != want || release != c.InkFoundry {
			t.Errorf("running %s: %+v, %v", running, release, newer)
		}
	}
}
