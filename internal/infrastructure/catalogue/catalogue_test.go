package catalogue

import (
	"reflect"
	"strings"
	"testing"

	"inkfoundry/internal/domain"
)

func sample() domain.Catalogue {
	file := func(name string) domain.File {
		return domain.File{URL: "https://example.com/" + name, SHA256: strings.Repeat("ab", 32), Size: 9}
	}
	return domain.Catalogue{
		Format:     domain.CatalogueFormat,
		InkFoundry: domain.Release{Version: "1.0.0", Page: "https://example.com/inkfoundry", Setup: file("InkFoundrySetup.exe")},
		Sets:       []domain.PrepSet{{Software: []string{"3.29"}, Xovi: file("xovi"), AppLoad: file("appload")}},
		Apps: []domain.App{{ID: "sample", Name: "Sample", Line: "A sample.", Version: "1.2.3", Icon: "data:image/png;base64,iVBORw0=",
			Package: file("sample"), Room: 12, FirstUse: 5, NeedsPlace: true, Grows: true}},
	}
}

func TestWhatIsWrittenIsRead(t *testing.T) {
	t.Parallel()
	text, err := Write(sample())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Read(text); err != nil || !reflect.DeepEqual(got, sample()) {
		t.Errorf("got %+v, %v", got, err)
	}
}

// TestAListWithoutTheSetup is one written before a release had it.
func TestAListWithoutTheSetup(t *testing.T) {
	t.Parallel()
	c := sample()
	c.InkFoundry.Setup = domain.File{}
	text, err := Write(c)
	if err != nil || strings.Contains(string(text), `"setup"`) {
		t.Fatalf("got %v and %s", err, text)
	}
	if got, err := Read(text); err != nil || got.InkFoundry.ReplacesItself() {
		t.Errorf("got %+v, %v", got.InkFoundry, err)
	}
}

// TestAnOlderInkFoundryIsNotMisled holds the list to a name of its own for the setup program: one from
// before 1.11.0 puts what it finds under program in its own place.
func TestAnOlderInkFoundryIsNotMisled(t *testing.T) {
	t.Parallel()
	text, err := Write(sample())
	if err != nil || strings.Contains(string(text), `"program"`) || !strings.Contains(string(text), `"setup"`) {
		t.Errorf("got %v and %s", err, text)
	}
}

// TestWhatIsRefused is FR-100: a catalogue is read in full or not at all.
func TestWhatIsRefused(t *testing.T) {
	t.Parallel()
	good, err := Write(sample())
	if err != nil {
		t.Fatal(err)
	}
	swap := func(from, to string) string {
		if !strings.Contains(string(good), from) {
			t.Fatalf("the sample holds no %s", from)
		}
		return strings.Replace(string(good), from, to, 1)
	}
	for name, text := range map[string]string{
		"empty":              "",
		"cut short":          string(good[:len(good)/2]),
		"more after its end": string(good) + "{}",
		"a page":             "<!DOCTYPE html>",
		"another form":       swap(`"format": 1`, `"format": 2`),
		"a wrong kind":       swap(`"room": 12`, `"room": "12"`),
		"a folder outside":   swap(`"id": "sample"`, `"id": "../sample"`),
		"not over https":     swap("https://example.com/sample", "http://example.com/sample"),
	} {
		if _, err := Read([]byte(text)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if _, err := Write(domain.Catalogue{}); err == nil {
		t.Error("an empty catalogue was written")
	}
}
