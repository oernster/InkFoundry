package application

import (
	"context"
	"errors"
	"time"

	"inkfoundry/internal/domain"
)

const (
	// redialWait is the pause before a lost connection is dialled again;
	// redials is how often. Together they give the tablet a minute: its
	// interface restarting can take the connection with it.
	redialWait = 3 * time.Second
	redials    = 20
	// stepPoll is how often a running step is asked after.
	stepPoll = 3 * time.Second
	// stepLimit is how long a step may take. Reading the interface's resources
	// takes one to two minutes on the tablet, so that step has longer.
	stepLimit  = 90 * time.Second
	tableLimit = 4 * time.Minute
)

// Link is a connection to one known tablet that dials again when it is lost.
type Link struct {
	Known  Known
	at     string
	key    Key
	dialer Dialer
	clock  Clock
	tablet Tablet
}

// Address is where the tablet answered.
func (l *Link) Address() string { return l.at }

// OnCable tells whether it was reached over the cable.
func (l *Link) OnCable() bool { return l.at == domain.CableAddress }

// Close ends the connection.
func (l *Link) Close() {
	if l.tablet != nil {
		l.tablet.Close()
		l.tablet = nil
	}
}

// do runs work on the tablet. Work that loses the connection is run again on a new
// one, so it must be safe to repeat.
func (l *Link) do(ctx context.Context, work func(Tablet) error) error {
	for try := 0; ; try++ {
		if l.tablet != nil {
			err := work(l.tablet)
			if !errors.Is(err, ErrLost) {
				return err
			}
			l.Close()
		}
		if try == redials {
			return ErrLost
		}
		if err := l.clock.Sleep(ctx, redialWait); err != nil {
			return err
		}
		tablet, err := l.dialer.WithKey(ctx, l.at, l.Known.Identity, l.key)
		switch {
		case err == nil:
			l.tablet = tablet
		case !errors.Is(err, ErrNoAnswer) && !errors.Is(err, ErrLost):
			return err
		}
	}
}

// ask reads one thing from the tablet.
func ask[T any](ctx context.Context, l *Link, question func(Tablet) (T, error)) (T, error) {
	var answer T
	err := l.do(ctx, func(t Tablet) error {
		var err error
		answer, err = question(t)
		return err
	})
	return answer, err
}

// step has the tablet run a step and waits for its end (FR-047).
func (l *Link) step(ctx context.Context, run string, step Step) error {
	// A connection lost while beginning may have begun it, so the tablet is asked
	// first each time.
	err := l.do(ctx, func(t Tablet) error {
		if so, err := t.Outcome(ctx, run, step); err != nil || so != OutcomeNone {
			return err
		}
		return t.Begin(ctx, run, step)
	})
	if err != nil {
		return err
	}
	limit := stepLimit
	if step == StepTable {
		limit = tableLimit
	}
	for waited := time.Duration(0); waited < limit; waited += stepPoll {
		if err := l.clock.Sleep(ctx, stepPoll); err != nil {
			return err
		}
		so, err := ask(ctx, l, func(t Tablet) (Outcome, error) { return t.Outcome(ctx, run, step) })
		if err != nil {
			return err
		}
		switch so {
		case OutcomeDone:
			return nil
		case OutcomeFailed:
			return ErrStepFailed
		}
	}
	// It must not finish later, behind whatever is done next.
	return errors.Join(ErrTimedOut, l.do(ctx, func(t Tablet) error { return t.Abandon(ctx, run, step) }))
}
