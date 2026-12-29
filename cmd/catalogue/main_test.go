package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/infrastructure/catalogue"
	"inkfoundry/internal/infrastructure/pack"
	"inkfoundry/internal/infrastructure/web"
)

// github stands in for the servers: what each address answers.
type github map[string][]byte

func (g github) RoundTrip(r *http.Request) (*http.Response, error) {
	body, there := g[r.URL.String()]
	status := http.StatusOK
	if !there {
		status = http.StatusNotFound
	}
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Body: io.NopCloser(bytes.NewReader(body)), Request: r}, nil
}

func sum(body []byte) string { return fmt.Sprintf("%x", sha256.Sum256(body)) }

func (g github) release(t *testing.T, repository, tag string, assets map[string][]byte) {
	t.Helper()
	r := map[string]any{"tag_name": tag, "html_url": "https://example.com/" + repository}
	var all []map[string]any
	for name, body := range assets {
		address := "https://example.com/" + repository + "/" + name
		g[address] = body
		all = append(all, map[string]any{"name": name, "size": len(body), "digest": "sha256:" + sum(body), "browser_download_url": address})
	}
	r["assets"] = all
	text, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	g[web.LatestAddress(repository)] = text
}

const side = 300

// picture is an icon: red on the left, nothing at all on the right.
func picture(t *testing.T, wide, high int) []byte {
	t.Helper()
	p := image.NewNRGBA(image.Rect(0, 0, wide, high))
	for y := range high {
		for x := range wide / 2 {
			p.Set(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	var body bytes.Buffer
	if err := png.Encode(&body, p); err != nil {
		t.Fatal(err)
	}
	return body.Bytes()
}

func packed(t *testing.T, manifest string, icon []byte) []byte {
	t.Helper()
	var app struct{ ID string }
	if err := json.Unmarshal([]byte(manifest), &app); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	for name, body := range map[string][]byte{app.ID: []byte("a program"), pack.Icon: icon, pack.Manifest: []byte(manifest), "LICENSE": []byte("the licence")} {
		if err := os.WriteFile(filepath.Join(folder, name), body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	path, _, err := pack.Make(app.ID, "1.2.3", folder, folder, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

const (
	manifest = `{"id": "sample", "name": "Sample", "version": "1.2.3"}`
	file     = "sample-1.2.3.tar.gz"
)

func published(t *testing.T) (github, string) {
	t.Helper()
	g := github{"https://example.com/xovi": []byte("xovi"), "https://example.com/appload": []byte("appload")}
	g.release(t, "owner/InkFoundry", "v1.0.0", nil)
	g.release(t, "owner/Sample", "v1.2.3", map[string][]byte{file: packed(t, manifest, picture(t, side, side))})
	return g, fmt.Sprintf(`{"inkFoundry": "owner/InkFoundry",
		"preparation": [{"software": ["3.29"],
			"xovi": {"url": "https://example.com/xovi", "sha256": "%s", "size": 4},
			"appLoad": {"url": "https://example.com/appload", "sha256": "%s", "size": 7}}],
		"apps": [{"id": "sample", "repository": "owner/Sample", "line": "A sample.", "needsPlace": true, "firstUse": 7, "grows": true}]}`,
		sum([]byte("xovi")), sum([]byte("appload")))
}

func newPublisher(t *testing.T, g github) publisher {
	t.Helper()
	client := web.NewClient(g)
	return publisher{client: client, downloads: web.Downloads{Client: client, Folder: t.TempDir()}, say: func(string) {}, owed: &bytes.Buffer{}}
}

func publish(t *testing.T, g github, sources string) ([]byte, error) {
	t.Helper()
	return newPublisher(t, g).publish(context.Background(), []byte(sources))
}

// TestListedByTheAlphabet is FR-104: the order of the sources does not show.
func TestListedByTheAlphabet(t *testing.T) {
	t.Parallel()
	g, sources := published(t)
	g.release(t, "owner/Another", "v1.2.3", map[string][]byte{"another-1.2.3.tar.gz": packed(t,
		`{"id": "another", "name": "The Another", "version": "1.2.3"}`, picture(t, side, side))})
	list, err := publish(t, g, strings.Replace(sources, `"grows": true}`,
		`"grows": true}, {"id": "another", "repository": "owner/Another", "line": "Another."}`, 1))
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalogue.Read(list)
	if err != nil || len(c.Apps) != 2 || c.Apps[0].ID != "another" || c.Apps[1].ID != "sample" {
		t.Fatalf("listed %v, %v", c.Apps, err)
	}
}

// TestWrittenFromWhatIsPublished is FR-104.
func TestWrittenFromWhatIsPublished(t *testing.T) {
	t.Parallel()
	g, sources := published(t)
	text, err := publish(t, g, sources)
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalogue.Read(text)
	if err != nil {
		t.Fatal(err)
	}
	if c.InkFoundry != (domain.Release{Version: "1.0.0", Page: "https://example.com/owner/InkFoundry"}) || len(c.Sets) != 1 || len(c.Apps) != 1 {
		t.Fatalf("got %+v", c)
	}
	body := g["https://example.com/owner/Sample/"+file]
	want := domain.File{URL: "https://example.com/owner/Sample/" + file, SHA256: sum(body), Size: int64(len(body))}
	room := int64(len("a program") + len(manifest) + len("the licence") + len(picture(t, side, side)))
	if a := c.Apps[0]; a.Name != "Sample" || a.Version != "1.2.3" || a.Line != "A sample." || !a.NeedsPlace || !a.Grows || a.FirstUse != 7 || a.Package != want || a.Room != room {
		t.Errorf("got %+v, want %+v and %d bytes of room", a, want, room)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(c.Apps[0].Icon, dataAddress))
	if err != nil {
		t.Fatal(err)
	}
	icon, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if icon.Bounds().Dx() != iconSide || icon.Bounds().Dy() != iconSide {
		t.Errorf("the icon is %v", icon.Bounds())
	}
	for x, want := range map[int]color.NRGBA{0: {R: 255, A: 255}, iconSide/2 - 1: {R: 255, A: 255}, iconSide / 2: {}, iconSide - 1: {}} {
		if got := icon.At(x, 5); got != want {
			t.Errorf("the icon at %d is %v, want %v", x, got, want)
		}
	}
}

func TestWhatIsNotWritten(t *testing.T) {
	t.Parallel()
	icon := picture(t, side, side)
	with := func(body []byte) func(github) {
		return func(g github) { g.release(t, "owner/Sample", "v1.2.3", map[string][]byte{file: body}) }
	}
	for name, c := range map[string]struct {
		spoil    func(github)
		from, to string
	}{
		"no InkFoundry yet":      {spoil: func(g github) { delete(g, web.LatestAddress("owner/InkFoundry")) }},
		"an app with no release": {spoil: func(g github) { delete(g, web.LatestAddress("owner/Sample")) }},
		"a release with no file": {spoil: func(g github) { g.release(t, "owner/Sample", "v1.2.3", nil) }},
		"a file of an older one": {spoil: func(g github) {
			g.release(t, "owner/Sample", "v1.2.4", map[string][]byte{file: packed(t, manifest, icon)})
		}},
		"a file that was swapped": {spoil: func(g github) { g["https://example.com/owner/Sample/"+file] = packed(t, manifest+" ", icon) }},
		"another version inside":  {spoil: with(packed(t, strings.Replace(manifest, "1.2.3", "1.2.2", 1), icon))},
		"not a package":           {spoil: with([]byte("hello"))},
		"an icon that is none":    {spoil: with(packed(t, manifest, []byte("hello")))},
		"an icon too small":       {spoil: with(packed(t, manifest, picture(t, 64, 64)))},
		"an icon not square":      {spoil: with(packed(t, manifest, picture(t, side, side/2)))},
		"xovi that has changed":   {spoil: func(g github) { g["https://example.com/xovi"] = []byte("XOVI") }},
		"an app without words":    {from: `"A sample."`, to: `""`},
		"a word nobody knows":     {from: `"needsPlace"`, to: `"needPlace"`},
		"another release address": {from: "owner/Sample", to: "owner/Other"},
	} {
		g, sources := published(t)
		if c.spoil != nil {
			c.spoil(g)
		}
		if text, err := publish(t, g, strings.Replace(sources, c.from, c.to, 1)); err == nil {
			t.Errorf("%s was written: %.200s", name, text)
		}
	}
}
