package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/infrastructure/catalogue"
	"inkfoundry/internal/infrastructure/web"
)

// This file is what the list already states. A file it names was fetched and checked when it was
// first listed, so while GitHub names the same one, by the same checksum, it is not fetched again.

// errNotYet is an app without a package to its latest release; it may have no release at all.
var errNotYet = errors.New("no package is published")

// previous reads the list there is. With none (or one that cannot be used) all is fetched.
func previous(path string, say func(string)) (domain.Catalogue, error) {
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return domain.Catalogue{}, nil
	}
	if err != nil {
		return domain.Catalogue{}, err
	}
	c, err := catalogue.Read(text)
	if err != nil {
		say("the list there is cannot be used, so everything is fetched: " + err.Error())
		return domain.Catalogue{}, nil
	}
	return c, nil
}

// listed is an app as the list has it.
func (p publisher) listed(id string) (domain.App, bool) {
	at := slices.IndexFunc(p.before.Apps, func(a domain.App) bool { return a.ID == id })
	if at < 0 {
		return domain.App{}, false
	}
	return p.before.Apps[at], true
}

// checked is true for a preparation whose files are the ones already listed.
func (p publisher) checked(set domain.PrepSet) bool {
	return slices.ContainsFunc(p.before.Sets, func(s domain.PrepSet) bool { return s.Xovi == set.Xovi && s.AppLoad == set.AppLoad })
}

// owes notes that a release lacks its file and says so.
func (p publisher) owes(repository string, r web.Published, file string) string {
	words := fmt.Sprintf("the release %s of %s carries no %s", r.Tag, repository, file)
	fmt.Fprintln(p.owed, words)
	return words
}

// waiting settles an app without a package: the version already listed stays, else the app is left
// out until it has one. One release that is not finished must not hold up the others.
func (p publisher) waiting(id string, why error) (domain.App, bool) {
	was, had := p.listed(id)
	if had {
		p.say(fmt.Sprintf("%s stays at %s: %v", id, was.Version, why))
	} else {
		p.say(fmt.Sprintf("%s is left out: %v", id, why))
	}
	return was, had
}
