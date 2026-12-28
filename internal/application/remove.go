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

// Remove deletes an app and keeps its notes, unless the user agreed twice to losing
// them (FR-083, FR-084). ErrAskAgain comes before anything is deleted.
func (i Installer) Remove(ctx context.Context, l *Link, app domain.App, agreed Removal, w Window) (Verdict, error) {
	if agreed.Notes && !agreed.NotesAgain {
		return Verdict{}, ErrAskAgain
	}
	_, err := closed(ctx, l, app, w)
	if err == nil {
		err = l.do(ctx, func(t Tablet) error { return t.RemoveApp(ctx, app.ID) })
	}
	if err == nil && agreed.Notes {
		err = l.do(ctx, func(t Tablet) error { return t.RemoveNotes(ctx, app.ID) })
	}
	verdict := removedVerdict(app.Name, agreed.Notes, err)
	i.Log.Line(app.ID + ": " + verdict.Title)
	return verdict, nil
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
