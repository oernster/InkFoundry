package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"inkfoundry/internal/infrastructure/catalogue"
	"inkfoundry/internal/infrastructure/web"
)

// again publishes over a list written before, with only the servers that are left.
func again(t *testing.T, g github, sources string, before []byte) (text []byte, said []string, err error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "catalogue.json")
	if before != nil {
		if err := os.WriteFile(path, before, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	say := func(words string) { said = append(said, words) }
	p := newPublisher(t, g)
	p.say = say
	if p.before, err = previous(path, say); err != nil {
		t.Fatal(err)
	}
	text, err = p.publish(t.Context(), []byte(sources))
	return text, said, err
}

func first(t *testing.T, g github, sources string) []byte {
	t.Helper()
	text, err := publish(t, g, sources)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

// TestNothingIsFetchedTwice is FR-107: with every file gone from the servers, the same list comes out.
func TestNothingIsFetchedTwice(t *testing.T) {
	t.Parallel()
	g, sources := published(t)
	before := first(t, g, sources)
	for address := range g {
		if !strings.HasPrefix(address, "https://api.github.com/") {
			delete(g, address)
		}
	}
	text, _, err := again(t, g, sources, before)
	if err != nil || !bytes.Equal(text, before) {
		t.Errorf("got %v and another list: %.300s", err, text)
	}
	if _, _, err := again(t, g, sources, nil); err == nil {
		t.Error("with no list before, a file that is not there was not missed")
	}
	if _, said, err := again(t, g, sources, []byte("{}")); err == nil || len(said) == 0 {
		t.Errorf("a list that cannot be used was used: %v, %q", err, said)
	}
	if text, _, err := again(t, g, strings.Replace(sources, "A sample.", "Other words.", 1), before); err != nil || !bytes.Contains(text, []byte("Other words.")) {
		t.Errorf("words changed in the sources were missed: %v", err)
	}
}

// TestAFileThatWasReplaced keeps the version and changes the file.
func TestAFileThatWasReplaced(t *testing.T) {
	t.Parallel()
	g, sources := published(t)
	before := first(t, g, sources)
	body := packed(t, strings.Replace(manifest, "Sample", "Example", 1), picture(t, side, side))
	g.release(t, "owner/Sample", "v1.2.3", map[string][]byte{file: body})
	text, _, err := again(t, g, sources, before)
	if err != nil {
		t.Fatal(err)
	}
	if c, err := catalogue.Read(text); err != nil || c.Apps[0].Name != "Example" || c.Apps[0].Package.SHA256 != sum(body) {
		t.Errorf("got %+v, %v", c.Apps, err)
	}
}

// TestAReleaseThatIsNotFinished is FR-108.
func TestAReleaseThatIsNotFinished(t *testing.T) {
	t.Parallel()
	g, sources := published(t)
	before := first(t, g, sources)
	g.release(t, "owner/Sample", "v1.3.0", nil)
	sources = strings.Replace(sources, `"apps": [`, `"apps": [{"id": "coming", "repository": "owner/Coming", "line": "Not yet."}, `, 1)
	text, said, err := again(t, g, sources, before)
	if err != nil || !bytes.Equal(text, before) {
		t.Errorf("got %v and another list: %.300s", err, text)
	}
	if words := strings.Join(said, "\n"); !strings.Contains(words, "coming is left out") || !strings.Contains(words, "sample stays at 1.2.3") {
		t.Errorf("said %q", words)
	}
	delete(g, web.LatestAddress("owner/InkFoundry"))
	if _, _, err := again(t, g, sources, before); err == nil {
		t.Error("a list was written without InkFoundry's own release")
	}
}

// TestAReleaseWithoutItsFileIsNamed is FR-119: an app that has no release yet owes nothing.
func TestAReleaseWithoutItsFileIsNamed(t *testing.T) {
	t.Parallel()
	g, sources := published(t)
	g.release(t, "owner/InkFoundry", "v1.0.0", map[string][]byte{setupName: []byte("a setup")})
	sources = strings.Replace(sources, `"apps": [`, `"apps": [{"id": "coming", "repository": "owner/Coming", "line": "Not yet."}, `, 1)
	owed := func() string {
		t.Helper()
		p := newPublisher(t, g)
		if _, err := p.publish(t.Context(), []byte(sources)); err != nil {
			t.Fatal(err)
		}
		return p.owed.String()
	}
	if got := owed(); got != "" {
		t.Errorf("with every file there, %q is owed", got)
	}
	g.release(t, "owner/Another", "v2.0.0", nil)
	sources = strings.Replace(sources, "owner/Coming", "owner/Another", 1)
	g.release(t, "owner/InkFoundry", "v1.1.0", nil)
	want := "the release v1.1.0 of owner/InkFoundry carries no InkFoundrySetup.exe\n" +
		"the release v2.0.0 of owner/Another carries no coming-2.0.0.tar.gz\n"
	if got := owed(); got != want {
		t.Errorf("owed %q, want %q", got, want)
	}
}

// TestTheSetupOfInkFoundry is FR-089 for the list: its file is stated, once it was fetched and checked.
func TestTheSetupOfInkFoundry(t *testing.T) {
	t.Parallel()
	g, sources := published(t)
	body := []byte("a setup")
	g.release(t, "owner/InkFoundry", "v1.1.0", map[string][]byte{setupName: body})
	before := first(t, g, sources)
	c, err := catalogue.Read(before)
	if err != nil || c.InkFoundry.Setup.SHA256 != sum(body) || c.InkFoundry.Setup.Size != int64(len(body)) {
		t.Fatalf("got %+v, %v", c.InkFoundry, err)
	}
	address := c.InkFoundry.Setup.URL
	delete(g, address)
	if text, _, err := again(t, g, sources, before); err != nil || !bytes.Equal(text, before) {
		t.Errorf("the same file was fetched again: %v", err)
	}
	g[address] = []byte("another11")
	if _, err := publish(t, g, sources); err == nil {
		t.Error("a file that is not the one published was listed")
	}
	// A release still being made keeps the one before it.
	g.release(t, "owner/InkFoundry", "v1.2.0", nil)
	text, _, err := again(t, g, sources, before)
	if err != nil || !bytes.Equal(text, before) {
		t.Errorf("a release without its setup was listed: %v", err)
	}
}
