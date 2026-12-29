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

// Footprint is what an app takes on the tablet, in bytes, as it was measured there.
type Footprint struct {
	// App is the app itself. Saved is what it fetched and kept since. Own is the user's notes and settings.
	App, Saved, Own int64
}

// Total is all of it; nought when nothing was measured.
func (f Footprint) Total() int64 { return f.App + f.Saved + f.Own }

// Row is one line of the list of apps.
type Row struct {
	App    App
	Have   string
	State  State
	Ticked bool
	// Takes is empty for an app that is not on the tablet or could not be measured.
	Takes Footprint
}

// Coming is the app as installing it brings it: what its first use writes is not to come any more
// once the app has saved that much (FR-140).
func (r Row) Coming() App {
	app := r.App
	if r.Takes.Saved >= app.FirstUse {
		app.FirstUse = 0
	}
	return app
}

// Selection is the list of apps with its boxes. It is never changed: each
// choice gives a new one.
type Selection struct {
	rows []Row
}

// Select lists the catalogue's apps against what the tablet holds, id to
// version. The boxes of apps with an update ready start ticked, all others
// clear, so that nothing is aimed at an app that is as it should be (FR-062).
func Select(apps []App, installed map[string]string) Selection {
	rows := make([]Row, len(apps))
	for i, a := range apps {
		have, present := installed[a.ID]
		state := StateOf(have, present, a.Version)
		rows[i] = Row{App: a, Have: have, State: state, Ticked: state == UpdateReady}
	}
	return Selection{rows: rows}
}

// Taking is the selection with what each app takes on the tablet, by its id.
func (s Selection) Taking(takes map[string]Footprint) Selection {
	rows := s.Rows()
	for i, r := range rows {
		rows[i].Takes = takes[r.App.ID]
	}
	return Selection{rows: rows}
}

// Keeping is the selection with the boxes of an earlier one, save that an update which was not there
// before starts ticked (FR-105).
func (s Selection) Keeping(before Selection) Selection {
	was := map[string]Row{}
	for _, r := range before.rows {
		was[r.App.ID] = r
	}
	return s.with(func(r Row) bool {
		b := was[r.App.ID]
		return b.Ticked || r.State == UpdateReady && b.State != UpdateReady
	})
}

// Against is the same tablet against a newer list of apps.
func (s Selection) Against(apps []App) Selection {
	have, takes := map[string]string{}, map[string]Footprint{}
	for _, r := range s.rows {
		if r.State != NotInstalled {
			have[r.App.ID], takes[r.App.ID] = r.Have, r.Takes
		}
	}
	return Select(apps, have).Taking(takes).Keeping(s)
}

// Count is how many apps stand so.
func (s Selection) Count(state State) int {
	n := 0
	for _, r := range s.rows {
		if r.State == state {
			n++
		}
	}
	return n
}

// Rows are the lines of the list.
func (s Selection) Rows() []Row { return slices.Clone(s.rows) }

// Tick sets or clears one app's box. Clearing one leaves the app out of the
// update; it never removes it (FR-064).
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

// with gives each row the box that ticked says.
func (s Selection) with(ticked func(Row) bool) Selection {
	rows := s.Rows()
	for i, r := range rows {
		rows[i].Ticked = ticked(r)
	}
	return Selection{rows: rows}
}

// ToRemove are the ticked apps the tablet holds, whatever their version (FR-087).
func (s Selection) ToRemove() []App {
	var apps []App
	for _, r := range s.rows {
		if r.Ticked && r.State != NotInstalled {
			apps = append(apps, r.App)
		}
	}
	return apps
}

// ToInstall are the ticked apps the tablet does not hold in their published
// version. One that is newer there is never put back (FR-081).
func (s Selection) ToInstall() []App {
	var apps []App
	for _, r := range s.rows {
		if r.Ticked && (r.State == NotInstalled || r.State == UpdateReady) {
			apps = append(apps, r.Coming())
		}
	}
	return apps
}

// Leaves is what stays free of the tablet's free bytes once the ticked apps are in place and used: an
// update gives back what the app before it took.
func (s Selection) Leaves(free int64) int64 {
	_, _, used := Totals(s.ToInstall())
	for _, r := range s.rows {
		if r.Ticked && r.State == UpdateReady {
			free += r.Takes.App
		}
	}
	return free - used
}

// Totals are the bytes to download for some apps, the bytes they need on the tablet (FR-065) and
// those they need once each has been used (FR-140).
func Totals(apps []App) (download, room, used int64) {
	for _, a := range apps {
		download += a.Package.Size
		room += a.Room
		used += a.Room + a.FirstUse
	}
	return download, room, used
}
