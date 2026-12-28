package application_test

import (
	"testing"

	"inkfoundry/internal/application"
)

func TestBackupComesFirst(t *testing.T) {
	t.Parallel()
	steps := application.GuideSteps(true)
	for i, s := range steps[1:] {
		if steps[i].Erases && !s.Erases {
			t.Errorf("%q comes after a step that leads to developer mode", s.Title)
		}
	}
	same(t, "the first step leads to developer mode", steps[0].Erases, false)
}

func TestErasingIsAgreedTo(t *testing.T) {
	t.Parallel()
	before := application.GuideSteps(false)
	for _, s := range before {
		same(t, s.Title+" may be shown before the user agrees", s.Erases, false)
	}
	same(t, "the box is on the last step before it", before[len(before)-1].Agree, true)
	next := len(before)
	_, err := application.GuideStepAt(next, false)
	fails(t, "going on without agreeing", err, application.ErrNotAgreed)
	step, err := application.GuideStepAt(next, true)
	fails(t, "going on having agreed", err, nil)
	same(t, "the next step leads to developer mode", step.Erases, true)
	_, err = application.GuideStepAt(-1, true)
	fails(t, "a page before the first", err, application.ErrNotAgreed)
}

func TestEveryStepHasItsDrawing(t *testing.T) {
	t.Parallel()
	drawings := map[string]bool{}
	steps := application.GuideSteps(true)
	for _, s := range steps {
		if s.Title == "" || s.Lead == "" || len(s.Do) == 0 || s.Drawing == "" {
			t.Errorf("a step is not whole: %+v", s)
		}
		drawings[s.Drawing] = true
	}
	same(t, "steps", len(steps), 8)
	same(t, "drawings, one for each", len(drawings), 8)
}
