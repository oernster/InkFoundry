package application

import (
	"context"

	"inkfoundry/internal/domain"
)

// Removal is what the user agreed to when removing an app.
type Removal struct {
	// Notes is the box that deletes the notes as well.
	Notes bool
	// NotesAgain is the second yes, given after being told what is lost.
	NotesAgain bool
}

// Remove deletes apps and keeps their notes, unless the user agreed twice to losing
// them (FR-083, FR-084). ErrAskAgain comes before anything is deleted. An app that is
// skipped or fails does not hold up the rest (FR-088).
func (i Installer) Remove(ctx context.Context, l *Link, apps []domain.App, agreed Removal, w Window) (Verdict, error) {
	if agreed.Notes && !agreed.NotesAgain {
		return Verdict{}, ErrAskAgain
	}
	results, stopped := make([]Result, len(apps)), false
	for n, app := range apps {
		err := errNotRemoved
		if !stopped {
			w.Progress(Progress{App: app, Total: 1})
			stopped, err = remove(ctx, l, app, agreed.Notes, w)
		}
		if err == nil {
			w.Progress(Progress{App: app, Done: 1, Total: 1})
		}
		results[n] = Result{Name: app.Name, OK: err == nil, Words: removedWords(err)}
		i.Log.Line(app.ID + ": " + results[n].Words)
	}
	return removedVerdict(results, agreed.Notes), nil
}

// remove takes one app off the tablet. The notes go first: if that fails, the app is still there to
// be tried again. It answers true when the user chose to stop.
func remove(ctx context.Context, l *Link, app domain.App, notes bool, w Window) (stop bool, err error) {
	if stop, err = closed(ctx, l, app, w); err != nil {
		return stop, err
	}
	if notes {
		err = l.do(ctx, func(t Tablet) error { return t.RemoveNotes(ctx, app.ID) })
	}
	if err == nil {
		err = l.do(ctx, func(t Tablet) error { return t.RemoveApp(ctx, app.ID) })
	}
	return false, err
}

// PutBack removes everything InkFoundry installed: AppLoad out of use first, then the
// autostart, then xovi with the apps under it. Notes stay (FR-085).
func (p Preparer) PutBack(ctx context.Context, l *Link) Verdict {
	defer p.Work.Changing()()
	ctx = context.WithoutCancel(ctx)
	run := p.Run()
	err := p.stock(ctx, l)
	for _, step := range []Step{StepRemoveAutostart, StepRemoveXovi} {
		if err == nil {
			err = l.step(ctx, run, step)
		}
	}
	if err == nil {
		err = p.update(l, func(k *Known) { k.PreparedFor = "" })
	}
	p.Log.Line("putting the tablet back: " + Words(err))
	return putBackAllVerdict(err)
}
