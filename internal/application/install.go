package application

import (
	"context"
	"errors"

	"inkfoundry/internal/domain"
)

// Choice is what the user says about an app that is open (FR-071).
type Choice int

const (
	// ChoiceClosed says the user has closed it; the tablet is asked again.
	ChoiceClosed Choice = iota
	ChoiceSkip
	ChoiceStop
)

// Progress is how far an install has come.
type Progress struct {
	App domain.App
	// Copying is false while the app is downloaded and true once it is on its way
	// to the tablet.
	Copying     bool
	Done, Total int64
}

// Window is what an install asks and tells the user.
type Window interface {
	// AppIsOpen asks about an app that must be closed.
	AppIsOpen(app domain.App) Choice
	Progress(Progress)
}

// Installer puts apps on a tablet.
type Installer struct {
	Downloads Downloads
	Log       Log
}

// Settings are the settings to write for an app that needs a place, by its id.
type Settings map[string][]byte

// job is one app on its way.
type job struct {
	app     domain.App
	fetched string
	result  Result
	ended   bool
}

// Install downloads, checks and installs apps. ctx ending is the user pressing Stop:
// the app in hand is finished or undone and no other is started (FR-074). An app that
// fails does not stop the rest (FR-073).
func (i Installer) Install(ctx context.Context, l *Link, apps []domain.App, settings Settings, w Window) Verdict {
	verdict := i.install(ctx, l, apps, settings, w)
	if err := i.Downloads.Clear(); err != nil {
		i.Log.Line("the downloads were not cleared: " + err.Error())
	}
	return verdict
}

func (i Installer) install(ctx context.Context, l *Link, apps []domain.App, settings Settings, w Window) Verdict {
	have, err := survey(ctx, l, apps)
	// A Stop as early as this ends as a later one does: below, each app is told as stopped.
	if err != nil && ctx.Err() == nil {
		return nothingDoneVerdict(err)
	}
	jobs := make([]*job, len(apps))
	for n, app := range apps {
		jobs[n] = &job{app: app}
		i.fetch(ctx, l, jobs[n], settings, w)
	}
	for _, j := range jobs {
		if j.ended {
			continue
		}
		if ctx.Err() != nil {
			j.fail(context.Canceled)
			continue
		}
		stop := i.put(ctx, l, j, settings[j.app.ID], have[j.app.ID], w)
		i.Log.Line(j.app.ID + ": " + j.result.Words)
		if stop {
			cancelled, cancel := context.WithCancel(ctx)
			cancel()
			ctx = cancelled
		}
	}
	results := make([]Result, len(jobs))
	for n, j := range jobs {
		results[n] = j.result
	}
	return installedVerdict(results)
}

func (j *job) fail(err error) {
	j.result, j.ended = Result{Name: j.app.Name, Words: Words(err)}, true
}

// survey checks that the apps fit, then reads which versions the tablet has.
func survey(ctx context.Context, l *Link, apps []domain.App) (map[string]string, error) {
	if err := room(ctx, l, apps); err != nil {
		return nil, err
	}
	return ask(ctx, l, func(t Tablet) (map[string]string, error) { return t.Installed(ctx) })
}

// room refuses a choice the tablet has no space for, before anything changes (FR-066).
func room(ctx context.Context, l *Link, apps []domain.App) error {
	free, err := ask(ctx, l, func(t Tablet) (int64, error) { return t.FreeRoom(ctx) })
	if err != nil {
		return err
	}
	if _, needed := domain.Totals(apps); needed > free {
		return NoRoom{Needed: needed, Free: free}
	}
	return nil
}

// fetch downloads one package and checks it (FR-067, FR-068). An app that waits for a
// place is not downloaded (FR-092).
func (i Installer) fetch(ctx context.Context, l *Link, j *job, settings Settings, w Window) {
	if ctx.Err() != nil {
		j.fail(context.Canceled)
		return
	}
	waits, err := needsPlace(ctx, l, j.app)
	if err == nil && waits && settings[j.app.ID] == nil {
		err = errWaitsForPlace
	}
	if err == nil {
		j.fetched, err = fetchChecked(ctx, i.Downloads, j.app.Package, func(got int64) {
			w.Progress(Progress{App: j.app, Done: got, Total: j.app.Package.Size})
		})
	}
	if err != nil {
		j.fail(err)
		i.Log.Line(j.app.ID + ": " + j.result.Words)
	}
}

// put copies an app beside the one in place, checks it there and swaps them
// (FR-070). It answers true when the user chose to stop.
func (i Installer) put(ctx context.Context, l *Link, j *job, settings []byte, had string, w Window) (stop bool) {
	pieces, err := i.Downloads.Unpack(j.fetched, j.app.ID)
	if err != nil {
		j.fail(err)
		return false
	}
	// It is asked before the long copy, so the user is not called back later, then
	// again before the swap, since it may have been opened meanwhile.
	stop, err = closed(ctx, l, j.app, w)
	if err == nil {
		err = hold(ctx, l, j.app, pieces, w)
	}
	if err == nil {
		stop, err = closed(ctx, l, j.app, w)
	}
	// From here on it is finished even when the user presses Stop.
	ctx = context.WithoutCancel(ctx)
	if err == nil {
		err = swap(ctx, l, j.app, settings)
	}
	if err != nil {
		j.fail(errors.Join(err, l.do(ctx, func(t Tablet) error { return t.DropHeld(ctx, j.app.ID) })))
		return stop
	}
	j.result = Result{Name: j.app.Name, OK: true, Words: installedWords(had, j.app.Version)}
	return false
}

// closed waits until an app is not open (FR-071). InkFoundry never closes it.
func closed(ctx context.Context, l *Link, app domain.App, w Window) (stop bool, err error) {
	for {
		open, err := ask(ctx, l, func(t Tablet) (bool, error) { return t.Open(ctx, app.ID) })
		if err != nil || !open {
			return false, err
		}
		switch w.AppIsOpen(app) {
		case ChoiceSkip:
			return false, ErrStillOpen
		case ChoiceStop:
			return true, ErrStillOpen
		}
	}
}

// hold copies the pieces to the holding folder and compares what arrived.
func hold(ctx context.Context, l *Link, app domain.App, pieces []Piece, w Window) error {
	var total, before int64
	for _, p := range pieces {
		total += p.Size
	}
	for _, p := range pieces {
		err := l.do(ctx, func(t Tablet) error {
			return t.Hold(ctx, app.ID, p, func(sent int64) {
				w.Progress(Progress{App: app, Copying: true, Done: before + sent, Total: total})
			})
		})
		if err != nil {
			return err
		}
		before += p.Size
	}
	held, err := ask(ctx, l, func(t Tablet) (map[string]string, error) { return t.Held(ctx, app.ID) })
	if err != nil {
		return err
	}
	for _, p := range pieces {
		if held[p.Name] != p.SHA256 {
			return ErrChecksum
		}
	}
	return nil
}

// swap writes the settings an app cannot run without, unless the tablet holds some
// (FR-093), then puts the app in place.
func swap(ctx context.Context, l *Link, app domain.App, settings []byte) error {
	waits, err := needsPlace(ctx, l, app)
	if err != nil {
		return err
	}
	return l.do(ctx, func(t Tablet) error {
		if waits {
			if err := t.WriteSettings(ctx, app.ID, settings); err != nil {
				return err
			}
		}
		return t.Swap(ctx, app.ID)
	})
}
