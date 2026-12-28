package domain

import "slices"

// State is how an app on the tablet stands against the catalogue.
type State int

const (
	NotInstalled State = iota
	UpToDate
	UpdateReady
	// NewerOnTablet is an app newer than the catalogue's; it is never put back
	// to an older one (FR-081).
	NewerOnTablet
)

// StateOf compares the installed version, empty when there is none, with the
// catalogue's (FR-080). A version that cannot be read is out of date.
func StateOf(installed string, present bool, published string) State {
	if !present {
		return NotInstalled
	}
	order, err := Compare(installed, published)
	switch {
	case err != nil || order < 0:
		return UpdateReady
	case order > 0:
		return NewerOnTablet
	}
	return UpToDate
}

// Row is one line of the list of apps.
type Row struct {
	App    App
	Have   string
	State  State
	Ticked bool
}

// Selection is the list of apps with its boxes. It is never changed: each
// choice gives a new one.
type Selection struct {
	rows []Row
	// leaving is true of a list of apps to remove, where one that is newer may go as well.
	leaving bool
}

// Select lists the catalogue's apps against what the tablet holds, id to
// version. The boxes start from the tablet: installed apps are ticked, all
// others are clear (FR-062).
func Select(apps []App, installed map[string]string) Selection {
	rows := make([]Row, len(apps))
	for i, a := range apps {
		have, present := installed[a.ID]
		state := StateOf(have, present, a.Version)
		rows[i] = Row{App: a, Have: have, State: state, Ticked: state == UpToDate || state == UpdateReady}
	}
	return Selection{rows: rows}
}

// Rows are the lines of the list.
func (s Selection) Rows() []Row { return slices.Clone(s.rows) }

// Tick sets or clears one app's box. Clearing an installed app leaves it out
// of the update; it never removes it (FR-064).
func (s Selection) Tick(id string, on bool) Selection {
	return s.with(func(r Row) bool {
		if r.App.ID == id {
			return on
		}
		return r.Ticked
	})
}

// All ticks every box and None clears them (FR-063).
func (s Selection) All() Selection { return s.with(func(Row) bool { return true }) }

// None clears every box.
func (s Selection) None() Selection { return s.with(func(Row) bool { return false }) }

// Leaving lists the apps on the tablet, all boxes clear, to tick those that shall go
// (FR-087).
func (s Selection) Leaving() Selection {
	held := slices.DeleteFunc(s.Rows(), func(r Row) bool { return r.State == NotInstalled })
	return Selection{rows: held, leaving: true}.None()
}

// with gives each row the box that ticked says. The box of an app that is newer
// on the tablet stays clear, unless it is to be removed.
func (s Selection) with(ticked func(Row) bool) Selection {
	rows := s.Rows()
	for i, r := range rows {
		rows[i].Ticked = (s.leaving || r.State != NewerOnTablet) && ticked(r)
	}
	return Selection{rows: rows, leaving: s.leaving}
}

// Ticked are the apps whose boxes are ticked.
func (s Selection) Ticked() []App {
	var apps []App
	for _, r := range s.rows {
		if r.Ticked {
			apps = append(apps, r.App)
		}
	}
	return apps
}

// ToInstall are the ticked apps the tablet does not hold in their published
// version.
func (s Selection) ToInstall() []App {
	var apps []App
	for _, r := range s.rows {
		if r.Ticked && r.State != UpToDate {
			apps = append(apps, r.App)
		}
	}
	return apps
}

// Totals are the bytes to download and the bytes needed on the tablet for some
// apps (FR-065).
func Totals(apps []App) (download, room int64) {
	for _, a := range apps {
		download += a.Package.Size
		room += a.Room
	}
	return download, room
}
