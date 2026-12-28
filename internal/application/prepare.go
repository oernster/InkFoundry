package application

import (
	"context"
	"errors"
	"time"

	"inkfoundry/internal/domain"
)

const (
	// AppLoad has to stay up for this long before it is trusted (FR-045), looked
	// at once in every upLook.
	upFor  = 20 * time.Second
	upLook = time.Second
)

// Preparer readies a tablet for the apps.
type Preparer struct {
	Connector
	Downloads Downloads
	Work      *Work
	// Run names a run, differently each time.
	Run func() string
}

// Plan is what a preparation will do, for the window to show before the user
// agrees to it (FR-041).
type Plan struct {
	Software string
	Set      domain.PrepSet
	// Keep is true when AppLoad already runs, so it is left as it is (FR-040).
	Keep bool
	// Autostart is true when the autostart has still to be set up.
	Autostart bool
}

// Changes lists what the plan does to the tablet, in the user's words.
func (p Plan) Changes() []string {
	var words []string
	if !p.Keep {
		words = append(words, "xovi and AppLoad are installed beside your documents.",
			"The tablet's screen restarts a few times.")
	}
	if p.Autostart {
		words = append(words, "A small service starts AppLoad after each restart.")
	}
	return words
}

// Plan reads the tablet and changes nothing. Untested says that no preparation was
// tried on its software (FR-042).
func (p Preparer) Plan(ctx context.Context, l *Link, sets []domain.PrepSet) (Plan, error) {
	software, err := ask(ctx, l, func(t Tablet) (string, error) { return t.Software(ctx) })
	if err != nil {
		return Plan{}, err
	}
	held, err := ask(ctx, l, func(t Tablet) (domain.Preparation, error) { return t.Preparation(ctx) })
	if err != nil {
		return Plan{}, err
	}
	plan := Plan{Software: software, Keep: held.Installed && held.Running, Autostart: held.AutostartFor != software}
	set, found := domain.SetFor(sets, software)
	if !found && !plan.Keep {
		return Plan{}, Untested{Software: software, Covered: domain.Covered(sets)}
	}
	plan.Set = set
	return plan, nil
}

// Stage is one line of the progress of a preparation.
type Stage string

const (
	StageDownload  Stage = "Download xovi and AppLoad, then check them"
	StageXovi      Stage = "Install xovi"
	StageAppLoad   Stage = "Install AppLoad"
	StageTable     Stage = "Read the tablet's screens for AppLoad"
	StageStart     Stage = "Start AppLoad and watch that it stays up"
	StageAutostart Stage = "Start it after every restart"
	StageStock     Stage = "Put the normal screen back"
)

// Stages lists what the plan goes through, in order.
func (p Plan) Stages() []Stage {
	var stages []Stage
	if !p.Keep {
		stages = append(stages, StageDownload, StageXovi, StageAppLoad, StageTable, StageStart)
	}
	if p.Autostart {
		stages = append(stages, StageAutostart)
	}
	return stages
}

// Prepare carries the plan out. A failure once the tablet was touched puts the stock
// interface back (FR-046). Closing the window does not cut it short, since half a
// preparation is worse than a whole one or none.
func (p Preparer) Prepare(ctx context.Context, l *Link, plan Plan, tell func(Stage)) Verdict {
	fetched := map[Part]string{}
	run := p.Run()
	doing := map[Stage]func(context.Context) error{
		StageDownload: func(ctx context.Context) error { return p.fetch(ctx, plan.Set, fetched) },
		// Hooks that are in use must be out of the way before their files change.
		StageXovi: func(ctx context.Context) error {
			if err := l.step(ctx, run, StepStock); err != nil {
				return err
			}
			return p.install(ctx, l, run, PartXovi, fetched, StepXovi)
		},
		StageAppLoad:   func(ctx context.Context) error { return p.install(ctx, l, run, PartAppLoad, fetched, StepAppLoad) },
		StageTable:     func(ctx context.Context) error { return l.step(ctx, run, StepTable) },
		StageStart:     func(ctx context.Context) error { return p.start(ctx, l, run) },
		StageAutostart: func(ctx context.Context) error { return l.step(ctx, run, StepAutostart) },
	}
	var done []Stage
	for _, stage := range plan.Stages() {
		if stage != StageDownload {
			// From here the tablet changes: nothing stops it half way.
			defer p.Work.Changing()()
			ctx = context.WithoutCancel(ctx)
		}
		tell(stage)
		p.Log.Line("preparing: " + string(stage))
		if err := doing[stage](ctx); err != nil {
			p.Log.Line("failed: " + err.Error())
			return p.failed(ctx, l, plan, done, stage, err, tell)
		}
		done = append(done, stage)
	}
	err := p.update(l, func(k *Known) { k.PreparedFor = plan.Software })
	return preparedVerdict(done, errors.Join(err, p.Downloads.Clear()))
}

// failed ends a preparation that did not work.
func (p Preparer) failed(ctx context.Context, l *Link, plan Plan, done []Stage, stage Stage, err error, tell func(Stage)) Verdict {
	err = errors.Join(err, p.Downloads.Clear())
	if stage == StageDownload || plan.Keep {
		// The interface was never touched.
		return notPreparedVerdict(done, stage, err)
	}
	tell(StageStock)
	back := p.stock(ctx, l)
	if back != nil {
		p.Log.Line("the stock interface was not confirmed: " + back.Error())
	}
	return putBackVerdict(done, stage, err, back)
}

// fetch downloads both files and checks them before the tablet is touched (FR-043).
func (p Preparer) fetch(ctx context.Context, set domain.PrepSet, fetched map[Part]string) error {
	var err error
	if fetched[PartXovi], err = fetchChecked(ctx, p.Downloads, set.Xovi, func(int64) {}); err != nil {
		return err
	}
	fetched[PartAppLoad], err = fetchChecked(ctx, p.Downloads, set.AppLoad, func(int64) {})
	return err
}

func fetchChecked(ctx context.Context, d Downloads, file domain.File, progress func(int64)) (string, error) {
	path, sum, err := d.Fetch(ctx, file, progress)
	if err == nil && sum != file.SHA256 {
		err = ErrChecksum
	}
	return path, err
}

func (p Preparer) install(ctx context.Context, l *Link, run string, part Part, fetched map[Part]string, step Step) error {
	if err := l.do(ctx, func(t Tablet) error { return t.Send(ctx, part, fetched[part]) }); err != nil {
		return err
	}
	return l.step(ctx, run, step)
}

// start starts AppLoad, then watches one and the same start of the interface stay up
// with AppLoad in it (FR-045).
func (p Preparer) start(ctx context.Context, l *Link, run string) error {
	if err := l.step(ctx, run, StepStart); err != nil {
		return err
	}
	first, err := look(ctx, l)
	if err != nil {
		return err
	}
	for seen, waited := first, time.Duration(0); ; waited += upLook {
		if !seen.Up || !seen.AppLoad || seen.Start != first.Start {
			return ErrNotUp
		}
		if waited >= upFor {
			return nil
		}
		if err := p.Clock.Sleep(ctx, upLook); err != nil {
			return err
		}
		if seen, err = look(ctx, l); err != nil {
			return err
		}
	}
}

func look(ctx context.Context, l *Link) (domain.Interface, error) {
	return ask(ctx, l, func(t Tablet) (domain.Interface, error) { return t.Interface(ctx) })
}

// stock puts the stock interface back and sees that it runs. It is a run of its own,
// so an earlier run's outcome is not taken for this one's.
func (p Preparer) stock(ctx context.Context, l *Link) error {
	if err := l.step(ctx, p.Run(), StepStock); err != nil {
		return err
	}
	seen, err := look(ctx, l)
	if err == nil && (!seen.Up || seen.AppLoad) {
		err = ErrStepFailed
	}
	return err
}

// StartAppLoad starts AppLoad on a tablet that was prepared and is running the stock
// interface (FR-050).
func (p Preparer) StartAppLoad(ctx context.Context, l *Link) Verdict {
	defer p.Work.Changing()()
	ctx = context.WithoutCancel(ctx)
	if err := p.start(ctx, l, p.Run()); err != nil {
		return notStartedVerdict(err, p.stock(ctx, l))
	}
	return startedVerdict()
}
