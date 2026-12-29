package application

import (
	"context"
	"errors"
	"fmt"

	"inkfoundry/internal/domain"
)

// ErrStaysOpen is an InkFoundry that was asked to close and did not.
var ErrStaysOpen = errors.New("InkFoundry has not closed. It may be working on the tablet: let it finish, then try again")

// ErrNoShortcuts is an install that lacks nothing but its shortcuts.
var ErrNoShortcuts = errors.New("the shortcuts could not be set")

// Extras are the ways to InkFoundry that setup makes when they are wanted.
type Extras struct{ StartMenu, Desktop bool }

// Present is how InkFoundry stands on this computer.
type Present struct {
	// Version is the one Windows lists, empty when it lists none.
	Version string
	// Folder is where InkFoundry is or would go.
	Folder string
	// Resident is true when the setup that runs is the copy kept there.
	Resident bool
	Extras
}

// Computer is this computer, as setup changes it. Each step may be done again.
type Computer interface {
	Look() (Present, error)
	// Running tells whether an InkFoundry is open.
	Running() (bool, error)
	// AskToClose asks it to close as its user would and waits; ErrStaysOpen when it does not.
	AskToClose(ctx context.Context) error
	// PutProgram puts the InkFoundry that setup carries in place, whole or not at all.
	PutProgram() error
	// KeepSetup keeps a copy of setup beside it, for Windows to open.
	KeepSetup() error
	// Enter puts InkFoundry on the list of programs that Windows shows; Strike takes it off.
	Enter(version string) error
	Strike() error
	// SetExtras makes what is wanted and removes what is not.
	SetExtras(want Extras) error
	// Open starts InkFoundry and waits for its window.
	Open(ctx context.Context) error
	// DeleteProgram deletes what PutProgram and KeepSetup put there.
	DeleteProgram() error
	// DeleteData deletes this computer's key, the tablets it knows and the log.
	DeleteData() error
}

// Setup installs InkFoundry on this computer and removes it again.
type Setup struct {
	Computer Computer
	Log      Log
	// Version is the InkFoundry that setup carries.
	Version string
	// Removal is true when Windows was asked to uninstall.
	Removal bool
}

// Look reads the computer once, which decides the route.
func (s Setup) Look() (Present, domain.SetupRoute, error) {
	now, err := s.Computer.Look()
	if err != nil {
		return Present{}, "", err
	}
	route := domain.SetupFacts{Installed: now.Version, Carried: s.Version, Resident: now.Resident, Removal: s.Removal}.Route()
	s.Log.Line("setup " + s.Version + " found InkFoundry " + now.Version + " and goes to " + string(route))
	return now, route, nil
}

// Told hears how far setup is: the part done, in percent, with what it does now.
type Told func(percent int, words string)

// setupStep is one step; from is how much of the time has gone when it begins.
type setupStep struct {
	from  int
	words string
	do    func() error
}

func (s Setup) run(steps []setupStep, told Told) error {
	for _, step := range steps {
		s.Log.Line(step.words)
		told(step.from, step.words)
		if err := step.do(); err != nil {
			s.Log.Line("that failed: " + err.Error())
			return err
		}
	}
	return nil
}

// Install puts InkFoundry on this computer, whatever version was there (FR-122). Windows lists it
// once its files are there, so nothing is listed that does not exist.
func (s Setup) Install(want Extras, told Told) error {
	return s.run([]setupStep{
		{1, "Putting InkFoundry in place", s.Computer.PutProgram},
		{55, "Keeping a copy of setup for Windows", s.Computer.KeepSetup},
		{70, "Adding InkFoundry to the list of installed apps", func() error { return s.Computer.Enter(s.Version) }},
		{71, "Setting the shortcuts", func() error {
			if err := s.Computer.SetExtras(want); err != nil {
				return fmt.Errorf("%w: %w", ErrNoShortcuts, err)
			}
			return nil
		}},
	}, told)
}

// Remove takes InkFoundry off this computer (FR-126). Windows goes on listing it until all the rest
// is gone, so a removal that fails can be tried again from there.
func (s Setup) Remove(forget bool, told Told) error {
	steps := []setupStep{{1, "Removing the shortcuts", func() error { return s.Computer.SetExtras(Extras{}) }}}
	if forget {
		steps = append(steps, setupStep{20, "Forgetting the tablet", s.Computer.DeleteData})
	}
	return s.run(append(steps,
		setupStep{50, "Removing the program", s.Computer.DeleteProgram},
		setupStep{90, "Taking InkFoundry off the list of installed apps", s.Computer.Strike},
	), told)
}
