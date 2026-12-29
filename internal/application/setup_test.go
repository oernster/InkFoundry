package application_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

var errRefused = errors.New("access is denied")

func setupOn(c *standin.Computer) application.Setup {
	return application.Setup{Computer: c, Log: &standin.Log{}, Version: "1.8.0"}
}

func TestLookingDecidesTheRoute(t *testing.T) {
	t.Parallel()
	c := &standin.Computer{Now: application.Present{Version: "1.9.0", Resident: true}}
	if _, route, err := setupOn(c).Look(); err != nil || route != domain.SetupOutrun {
		t.Errorf("got %s, %v", route, err)
	}
	c.Fail = map[string]error{"Look": errRefused}
	if _, _, err := setupOn(c).Look(); !errors.Is(err, errRefused) {
		t.Errorf("got %v", err)
	}
}

func TestInstalling(t *testing.T) {
	t.Parallel()
	c := &standin.Computer{}
	last := 0
	err := setupOn(c).Install(application.Extras{StartMenu: true}, func(percent int, words string) {
		if percent <= last || percent >= 100 || words == "" {
			t.Errorf("after %d it says %d, %q", last, percent, words)
		}
		last = percent
	})
	// Windows lists it only once it is there.
	if want := []string{"PutProgram", "KeepSetup", "Enter", "SetExtras"}; err != nil || !slices.Equal(c.Journal(), want) {
		t.Errorf("it did %v (%v)", c.Journal(), err)
	}
	if c.Now.Version != "1.8.0" || c.Now.Extras != (application.Extras{StartMenu: true}) {
		t.Errorf("it left %+v", c.Now)
	}
}

// TestSetupThatFails is FR-128: it goes no further than the step that failed.
func TestSetupThatFails(t *testing.T) {
	t.Parallel()
	silent := func(int, string) {}
	install := func(s application.Setup) error { return s.Install(application.Extras{}, silent) }
	remove := func(s application.Setup) error { return s.Remove(true, silent) }
	for name, at := range map[string]struct {
		do   func(application.Setup) error
		done string
	}{
		"PutProgram": {install, ""}, "KeepSetup": {install, "PutProgram"}, "Enter": {install, "PutProgram KeepSetup"},
		"DeleteData": {remove, "SetExtras"}, "DeleteProgram": {remove, "SetExtras DeleteData"},
		"Strike": {remove, "SetExtras DeleteData DeleteProgram"},
	} {
		c := &standin.Computer{Fail: map[string]error{name: errRefused}}
		if err := at.do(setupOn(c)); !errors.Is(err, errRefused) || strings.Join(c.Journal(), " ") != at.done {
			t.Errorf("%s: it did %v and said %v", name, c.Journal(), err)
		}
	}
	c := &standin.Computer{Fail: map[string]error{"SetExtras": errRefused}}
	if err := install(setupOn(c)); !errors.Is(err, application.ErrNoShortcuts) || !errors.Is(err, errRefused) {
		t.Errorf("shortcuts that could not be made: got %v", err)
	}
}

func TestRemoving(t *testing.T) {
	t.Parallel()
	for forget, want := range map[bool]string{
		false: "SetExtras DeleteProgram Strike", true: "SetExtras DeleteData DeleteProgram Strike",
	} {
		c := &standin.Computer{Now: application.Present{Version: "1.8.0", Extras: application.Extras{Desktop: true}}}
		err := setupOn(c).Remove(forget, func(int, string) {})
		if did := strings.Join(c.Journal(), " "); err != nil || did != want {
			t.Errorf("forgetting %t: it did %s (%v)", forget, did, err)
		}
		if c.Now.Version != "" || c.Now.Desktop {
			t.Errorf("it left %+v", c.Now)
		}
	}
}
