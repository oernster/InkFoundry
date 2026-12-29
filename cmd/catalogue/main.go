// Command catalogue writes the list of apps that InkFoundry reads. Everything it states of a file
// comes from the file that is published, fetched as a user would, never from a local build. A file
// that the list already names is not fetched again: delete the list to have all of it checked anew.
//
//	go run ./cmd/catalogue -sources <sources.json> -out <catalogue.json> -owed <owed.txt>
//
// A release without its file holds up nothing: the list is written all the same and the file at
// -owed, when one is asked for, has a line for each such release. It is empty when none is owed.
//
// The sources name the repositories and what no package says of itself. The apps are listed in the
// order of the alphabet, whatever order the sources have.
// A token in GITHUB_TOKEN is shown to GitHub alone, which answers more questions an hour with one.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/infrastructure/catalogue"
	"inkfoundry/internal/infrastructure/home"
	"inkfoundry/internal/infrastructure/pack"
	"inkfoundry/internal/infrastructure/web"
)

const (
	// patience is how long the whole may take: some hundreds of megabytes are fetched.
	patience = 30 * time.Minute
	// maxAnswer bounds what GitHub says of one release.
	maxAnswer = 4 << 20
	server    = "api.github.com"
	releases  = "https://" + server + "/repos/%s/releases/latest"
	tokenName = "GITHUB_TOKEN"
	sumPrefix = "sha256:"
	// setupName is the file of InkFoundry's own releases.
	setupName = home.Setup
)

// sources is what the publisher writes by hand.
type sources struct {
	// InkFoundry is its own repository, as owner/name.
	InkFoundry  string `json:"inkFoundry"`
	Preparation []struct {
		Software []string `json:"software"`
		Xovi     pinned   `json:"xovi"`
		AppLoad  pinned   `json:"appLoad"`
	} `json:"preparation"`
	Apps []struct {
		ID         string `json:"id"`
		Repository string `json:"repository"`
		Line       string `json:"line"`
		NeedsPlace bool   `json:"needsPlace"`
		Grows      bool   `json:"grows"`
	} `json:"apps"`
}

// pinned is a file of somebody else's, held to what it was when the preparation was tried.
type pinned struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// release is what GitHub says of a repository's latest.
type release struct {
	Tag    string `json:"tag_name"`
	Page   string `json:"html_url"`
	Assets []struct {
		Name   string `json:"name"`
		Size   int64  `json:"size"`
		Digest string `json:"digest"`
		URL    string `json:"browser_download_url"`
	} `json:"assets"`
}

func (r release) version() string { return strings.TrimPrefix(r.Tag, "v") }

func main() {
	from := flag.String("sources", "sources.json", "the publisher's list of repositories")
	out := flag.String("out", "catalogue.json", "the list to write")
	owed := flag.String("owed", "", "where to name the releases that lack their file")
	flag.Parse()
	if err := run(*from, *out, *owed); err != nil {
		fmt.Fprintln(os.Stderr, "catalogue:", err)
		os.Exit(1)
	}
}

func run(from, out, owed string) error {
	text, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	say := func(words string) { fmt.Println(words) }
	before, err := previous(out, say)
	if err != nil {
		return err
	}
	folder, err := os.MkdirTemp("", "inkfoundry-catalogue")
	if err != nil {
		return err
	}
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	client := web.NewClient(web.Signed(server, os.Getenv(tokenName)))
	p := publisher{client: client, downloads: web.Downloads{Client: client, Folder: folder}, say: say, before: before, owed: &bytes.Buffer{}}
	list, err := p.publish(ctx, text)
	if err = errors.Join(err, p.downloads.Clear()); err != nil {
		return err
	}
	if owed != "" {
		if err := os.WriteFile(owed, p.owed.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(out, list, 0o644)
}

type publisher struct {
	client    *web.Client
	downloads web.Downloads
	say       func(string)
	// before is the list as it stands.
	before domain.Catalogue
	// owed gathers a line for each release that lacks its file.
	owed *bytes.Buffer
}

// publish gives the text of the list (FR-104).
func (p publisher) publish(ctx context.Context, text []byte) ([]byte, error) {
	var s sources
	strict := json.NewDecoder(bytes.NewReader(text))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&s); err != nil {
		return nil, fmt.Errorf("read the sources: %w", err)
	}
	own, err := p.own(ctx, s.InkFoundry)
	if err != nil {
		return nil, err
	}
	c := domain.Catalogue{Format: domain.CatalogueFormat, InkFoundry: own}
	for _, one := range s.Preparation {
		set := domain.PrepSet{Software: one.Software, Xovi: domain.File(one.Xovi), AppLoad: domain.File(one.AppLoad)}
		files := []domain.File{set.Xovi, set.AppLoad}
		if p.checked(set) {
			files = nil
		}
		for _, f := range files {
			if _, err := p.fetch(ctx, f); err != nil {
				return nil, err
			}
		}
		c.Sets = append(c.Sets, set)
	}
	// By id, so that "The Inkquirer" stands under I.
	sort.Slice(s.Apps, func(i, j int) bool { return s.Apps[i].ID < s.Apps[j].ID })
	for _, one := range s.Apps {
		app, err := p.app(ctx, one.ID, one.Repository)
		if errors.Is(err, errNotYet) {
			had := false
			if app, had = p.waiting(one.ID, err); !had {
				continue
			}
			err = nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", one.ID, err)
		}
		if app.Line = one.Line; app.Line == "" {
			return nil, fmt.Errorf("%s: the sources say nothing about it", one.ID)
		}
		app.NeedsPlace, app.Grows = one.NeedsPlace, one.Grows
		c.Apps = append(c.Apps, app)
		p.say(fmt.Sprintf("%s %s: %d bytes to fetch, %d on the tablet", app.Name, app.Version, app.Package.Size, app.Room))
	}
	list, err := catalogue.Write(c)
	if err == nil && len(list) > web.MaxCatalogue {
		err = fmt.Errorf("the list is %d bytes; InkFoundry reads no more than %d", len(list), web.MaxCatalogue)
	}
	return list, err
}

func (p publisher) latest(ctx context.Context, repository string) (release, error) {
	text, err := p.client.Read(ctx, fmt.Sprintf(releases, repository), maxAnswer)
	if err != nil {
		return release{}, err
	}
	var r release
	if err := json.Unmarshal(text, &r); err != nil {
		return release{}, fmt.Errorf("read the latest release of %s: %w", repository, err)
	}
	return r, nil
}

// own is InkFoundry's latest release with the setup program it updates itself from (FR-089). A release that
// does not hold it yet leaves the one already listed (FR-108).
func (p publisher) own(ctx context.Context, repository string) (domain.Release, error) {
	r, err := p.latest(ctx, repository)
	if err != nil {
		return domain.Release{}, err
	}
	own := domain.Release{Version: r.version(), Page: r.Page}
	for _, a := range r.Assets {
		if a.Name != setupName {
			continue
		}
		own.Setup = domain.File{URL: a.URL, SHA256: strings.TrimPrefix(a.Digest, sumPrefix), Size: a.Size}
		if own.Setup != p.before.InkFoundry.Setup {
			_, err = p.fetch(ctx, own.Setup)
		}
		return own, err
	}
	p.say(p.owes(repository, r, setupName))
	if p.before.InkFoundry.ReplacesItself() {
		return p.before.InkFoundry, nil
	}
	return own, nil
}

// app reads an app from the package its latest release carries.
func (p publisher) app(ctx context.Context, id, repository string) (domain.App, error) {
	r, err := p.latest(ctx, repository)
	if errors.Is(err, web.ErrMissing) {
		return domain.App{}, fmt.Errorf("%w: %s has no release", errNotYet, repository)
	}
	if err != nil {
		return domain.App{}, err
	}
	name := pack.FileName(id, r.version())
	for _, a := range r.Assets {
		if a.Name == name {
			file := domain.File{URL: a.URL, SHA256: strings.TrimPrefix(a.Digest, sumPrefix), Size: a.Size}
			if was, had := p.listed(id); had && was.Version == r.version() && was.Package == file {
				return was, nil
			}
			return p.open(ctx, id, r.version(), file)
		}
	}
	return domain.App{}, fmt.Errorf("%w: %s", errNotYet, p.owes(repository, r, name))
}

func (p publisher) open(ctx context.Context, id, version string, file domain.File) (domain.App, error) {
	path, err := p.fetch(ctx, file)
	if err != nil {
		return domain.App{}, err
	}
	pieces, err := p.downloads.Unpack(path, id)
	if err != nil {
		return domain.App{}, err
	}
	folder := filepath.Dir(pieces[0].Path)
	about, err := pack.ReadAbout(filepath.Join(folder, pack.Manifest))
	if err != nil {
		return domain.App{}, err
	}
	if about.ID != id || about.Version != version {
		return domain.App{}, fmt.Errorf("the package of %s holds %s %s", version, about.ID, about.Version)
	}
	icon, err := small(filepath.Join(folder, pack.Icon))
	if err != nil {
		return domain.App{}, err
	}
	app := domain.App{ID: id, Name: about.Name, Version: version, Icon: icon, Package: file}
	for _, piece := range pieces {
		app.Room += piece.Size
	}
	return app, nil
}

// fetch gives the path of a file that is what it is said to be.
func (p publisher) fetch(ctx context.Context, f domain.File) (string, error) {
	path, sum, err := p.downloads.Fetch(ctx, f, func(int64) {})
	if err == nil && sum != f.SHA256 {
		err = fmt.Errorf("%s hashes to %s, not to %s", f.URL, sum, f.SHA256)
	}
	return path, err
}
