//go:build windows

package main

import (
	"errors"
	"testing"

	"inkfoundry/internal/infrastructure/home"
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

// TestSetupIsAskedToHandOver is FR-089: how an InkFoundry that updates itself asks for the program.
func TestSetupIsAskedToHandOver(t *testing.T) {
	t.Parallel()
	// A published InkFoundry asks in these words, so they stay.
	if home.HandOver != "-hand-over=" {
		t.Errorf("setup answers to %q, which no published InkFoundry says", home.HandOver)
	}
	if to, told := handOver([]string{"other", home.HandOver + `C:\a b\new`}); !told || to != `C:\a b\new` {
		t.Errorf("got %q, %v", to, told)
	}
	if _, told := handOver([]string{setup.Removal}); told {
		t.Error("setup hands over without being asked")
	}
	if handedOver(nil, quiet{}) != 0 || handedOver(errors.New("it is damaged"), quiet{}) == 0 {
		t.Error("the exit code does not say how it went")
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
