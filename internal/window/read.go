package window

import (
	"context"
	"errors"
	"sync"

	"inkfoundry/internal/application"
)

// This file is what the window shows while the tablet is asked something.

// errLookAgain is a question the user gave up, to have the tablet looked for afresh.
var errLookAgain = errors.New("the user chose to look for the tablet again")

// slowTitle is over a question that has had no answer yet.
const slowTitle = "Waiting for the tablet"

// read asks the tablet something while the page says so. A tablet that sleeps or whose cable came
// out can take minutes to be given up, so once it is slow the page says what to do and offers to
// look for it afresh.
func read[T any](ctx context.Context, s *Session, question func(context.Context, *application.Link) (T, error)) (T, error) {
	s.working("One moment", "Reading the tablet")
	asking, stop := context.WithCancel(ctx)
	defer stop()
	watching, enough := context.WithCancel(asking)
	defer enough()
	var watch sync.WaitGroup
	watch.Go(func() {
		if s.Slow(watching) == nil {
			s.waiting(stop)
		}
	})
	answer, err := question(asking, s.link)
	enough()
	watch.Wait()
	if asking.Err() != nil && ctx.Err() == nil {
		return answer, errLookAgain
	}
	return answer, err
}

// waiting says on the page of a question that no answer has come yet.
func (s *Session) waiting(giveUp func()) {
	s.Log.Line("the tablet is slow to answer")
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scene.Title = slowTitle
	s.scene.Lead = "It may be asleep or its cable may have come out. Press its power button once. InkFoundry keeps trying."
	s.scene.Actions = []Action{goAhead("again", "Look again")}
	s.now = map[string]func(){"again": giveUp}
	s.hand()
}

// unread is where a question without an answer leads.
func (s *Session) unread(err error) screen {
	if errors.Is(err, errLookAgain) {
		return s.opening
	}
	return s.trouble(err, s.opening)
}
