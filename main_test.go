package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"inkfoundry/frontend"
	"inkfoundry/internal/infrastructure/program"
	"inkfoundry/internal/standin"
	"inkfoundry/internal/window"
)

// These tests put the real parts together and open no window: only what the page is shown is caught.

const patience = 5 * time.Second

type quiet struct{}

func (quiet) Line(string) {}

// shown starts a visit as the program does and gives each screen as it comes.
func shown(t *testing.T, fault error) (*App, string, <-chan window.Scene) {
	t.Helper()
	home := t.TempDir()
	app := newApp(home, filepath.Join(home, "InkFoundry.log"), fault, quiet{}, program.File{})
	// No test reaches the internet.
	app.window.Session.Catalogue = standin.Catalogue{Err: errors.New("there is no internet here")}
	scenes := make(chan window.Scene, 100)
	app.window.Session.Show = func(s window.Scene) { scenes <- s }
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); app.window.Session.Run(ctx) }()
	t.Cleanup(func() {
		stop()
		select {
		case <-done:
		case <-time.After(patience):
			t.Error("the visit did not end when it was told to")
		}
	})
	return app, home, scenes
}

func await(t *testing.T, scenes <-chan window.Scene, title string) window.Scene {
	t.Helper()
	late := time.After(patience)
	last := "nothing"
	for {
		select {
		case s := <-scenes:
			if s.Title == title {
				return s
			}
			last = s.Title
		case <-late:
			t.Fatalf("%q never came; last was %q", title, last)
		}
	}
}

func TestAFirstStartIsAWelcome(t *testing.T) {
	t.Parallel()
	app, home, scenes := shown(t, nil)
	await(t, scenes, "Welcome")
	if !app.window.Session.MayClose() {
		t.Error("the window may not close on its first screen")
	}
	if left, err := os.ReadDir(home); err != nil || len(left) > 0 {
		t.Errorf("a first look left %v behind (%v)", left, err)
	}
}

func TestAFaultAtTheStartIsShown(t *testing.T) {
	t.Parallel()
	_, _, scenes := shown(t, errors.New("windows names no folder"))
	if s := await(t, scenes, "That did not work"); s.Lead != "Windows names no folder." {
		t.Errorf("it says %q", s.Lead)
	}
}

func TestTheLicenceIsCarried(t *testing.T) {
	t.Parallel()
	if about().Version == "" {
		t.Error("About has no version")
	}
	// The page is built with the licence in it, which both programs then show.
	carried := false
	err := fs.WalkDir(frontend.Page, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := frontend.Page.ReadFile(path)
		carried = carried || strings.Contains(string(text), "GNU GENERAL PUBLIC LICENSE")
		return err
	})
	if err != nil || !carried {
		t.Errorf("the page does not carry the licence (%v)", err)
	}
}
