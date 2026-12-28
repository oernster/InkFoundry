package domain

import "slices"

// SetFor finds the preparation set for a tablet's software (FR-042); false
// when none was tried on it.
func SetFor(sets []PrepSet, software string) (PrepSet, bool) {
	for _, s := range sets {
		if slices.ContainsFunc(s.Software, func(v string) bool { return covers(v, software) }) {
			return s, true
		}
	}
	return PrepSet{}, false
}

// Covered lists every version of the tablet's software some set was tried on.
func Covered(sets []PrepSet) []string {
	var all []string
	for _, s := range sets {
		all = append(all, s.Software...)
	}
	return all
}

// covers tells whether software is of the stated version: 3.29 covers
// 3.29.1.0, never 3.2 nor 3.290.
func covers(stated, software string) bool {
	want, err := versionParts(stated)
	if err != nil {
		return false
	}
	have, err := versionParts(software)
	return err == nil && len(have) >= len(want) && slices.Equal(want, have[:len(want)])
}

// Preparation is what a tablet holds of xovi and AppLoad.
type Preparation struct {
	// Installed is true when the files of both are there.
	Installed bool
	// Running is true when AppLoad is loaded in the tablet's interface.
	Running bool
	// AutostartFor is the software the autostart was set up for; empty when
	// there is none.
	AutostartFor string
}

// Interface is one look at the tablet's own interface.
type Interface struct {
	// Start tells one start of it from the next.
	Start string
	// Up is true while it runs.
	Up bool
	// AppLoad is true when AppLoad is loaded in it.
	AppLoad bool
}
