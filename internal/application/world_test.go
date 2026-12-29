package application_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

const (
	wifiAddress = "192.168.1.50"
	password    = "sample-pass"
)

var errBroken = errors.New("it broke")

// world is a computer with a tablet on its cable.
type world struct {
	clock     *standin.Clock
	tablet    *standin.Tablet
	net       *standin.Network
	keys      *standin.Keys
	known     *standin.Known
	downloads *standin.Downloads
	log       *standin.Log
	work      *application.Work
	connect   application.Connector
	finder    application.Finder
	preparer  application.Preparer
	installer application.Installer
}

func newWorld() *world {
	clock := standin.NewClock()
	tablet := standin.NewTablet(clock)
	w := &world{
		clock: clock, tablet: tablet,
		net:       standin.NewNetwork(map[string]*standin.Tablet{domain.CableAddress: tablet, wifiAddress: tablet}),
		keys:      &standin.Keys{Fail: map[string]error{}},
		known:     &standin.Known{Fail: map[string]error{}},
		downloads: &standin.Downloads{Altered: map[string]bool{}, Fail: map[string]error{}},
		log:       &standin.Log{}, work: &application.Work{},
	}
	w.connect = application.Connector{Dialer: w.net, Keys: w.keys, Known: w.known, Clock: clock, Log: w.log}
	w.finder = application.Finder{Connector: w.connect, Networks: w.net}
	runs := 0
	w.preparer = application.Preparer{Connector: w.connect, Downloads: w.downloads, Work: w.work, Run: func() string {
		runs++
		return fmt.Sprint("run", runs)
	}}
	w.installer = application.Installer{Downloads: w.downloads, Log: w.log}
	return w
}

// link connects over the cable with the password.
func (w *world) link(t *testing.T) *application.Link {
	t.Helper()
	l, err := w.connect.OpenWithPassword(t.Context(), domain.CableAddress, w.tablet.Identity, password)
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	return l
}

func (w *world) onWiFi(t *testing.T) *application.Link {
	t.Helper()
	l := w.link(t)
	if _, err := w.connect.AllowWiFi(t.Context(), l); err != nil {
		t.Fatalf("turning on Wi-Fi access: %v", err)
	}
	return l
}

func sets() []domain.PrepSet {
	return []domain.PrepSet{{Software: []string{"3.29"}, Xovi: file("xovi/19"), AppLoad: file("appload/0.6.0")}}
}

func file(name string) domain.File {
	return domain.File{URL: "https://example.com/" + name, SHA256: strings.Repeat("a1", 32), Size: 10}
}

func app(id, version string) domain.App {
	return domain.App{ID: id, Name: "The " + id, Version: version, Package: file(id + "/" + version), Room: 100}
}

func board() domain.App {
	a := app("inkboard", "1.1.2")
	a.NeedsPlace = true
	return a
}

// user answers what an install asks.
type user struct {
	asked    []string
	answer   func(domain.App) application.Choice
	progress []application.Progress
	watch    func(application.Progress)
}

func (u *user) AppIsOpen(a domain.App) application.Choice {
	u.asked = append(u.asked, a.ID)
	return u.answer(a)
}

func (u *user) Progress(p application.Progress) {
	u.progress = append(u.progress, p)
	if u.watch != nil {
		u.watch(p)
	}
}

func (w *world) install(t *testing.T, l *application.Link, u *user, apps ...domain.App) application.Verdict {
	t.Helper()
	return w.installer.Install(t.Context(), l, apps, nil, u)
}

// once gives an error the first time it is called and nil afterwards.
func once(err error) func() error {
	return func() error {
		now := err
		err = nil
		return now
	}
}

func always(err error) func() error { return func() error { return err } }

func result(t *testing.T, v application.Verdict, name string) application.Result {
	t.Helper()
	i := slices.IndexFunc(v.Results, func(r application.Result) bool { return r.Name == name })
	if i < 0 {
		t.Fatalf("the verdict does not name %s: %+v", name, v)
	}
	return v.Results[i]
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func list(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

func fails(t *testing.T, what string, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func stopped(t *testing.T) context.Context {
	ctx, stop := context.WithCancel(t.Context())
	stop()
	return ctx
}
