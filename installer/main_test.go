//go:build windows

package main

import (
	"testing"

	"inkfoundry/internal/infrastructure/setup"
)

type quiet struct{}

func (quiet) Line(string) {}

func TestSetupIsPutTogether(t *testing.T) {
	t.Parallel()
	computer, err := setup.This()
	if err != nil {
		t.Fatal(err)
	}
	app := App{Page: newWindow(computer, false, "", nil, quiet{}).Page()}
	if !app.Scene().Setup {
		t.Error("the page is not told that it is in setup")
	}
}

// TestNoProgramIsCommitted holds that the build took back what it put in: a committed one would
// weigh on every copy of the repository and grow old there.
func TestNoProgramIsCommitted(t *testing.T) {
	t.Parallel()
	if payload != "" {
		t.Errorf("payload.gz holds %d bytes; it is committed empty", len(payload))
	}
}
