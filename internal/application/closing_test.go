package application_test

import (
	"context"
	"testing"

	"inkfoundry/internal/application"
)

func TestClosingDuringPreparation(t *testing.T) {
	t.Parallel()
	w := newWorld()
	l := w.link(t)
	plan := w.plan(t, l)
	ctx, leave := context.WithCancel(t.Context())
	v := w.preparer.Prepare(ctx, l, plan, func(s application.Stage) {
		same(t, "it may close during "+string(s), w.work.MayClose(), s == application.StageDownload)
		if s == application.StageTable {
			leave() // the window going away does not cut it short
		}
	})
	same(t, "it was finished", v.Good, true)
	same(t, "it may close afterwards", w.work.MayClose(), true)

	w.tablet.Before["Begin"] = func() error {
		same(t, "it may close while the tablet is changed", w.work.MayClose(), false)
		return nil
	}
	w.preparer.StartAppLoad(t.Context(), l)
	w.preparer.PutBack(t.Context(), l)
	same(t, "it may close at the end", w.work.MayClose(), true)
}
