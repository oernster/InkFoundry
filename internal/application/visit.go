package application

import (
	"context"

	"inkfoundry/internal/domain"
)

// Visit is how a visit starts: its route with the connection, when there is one.
type Visit struct {
	Route domain.Route
	Link  *Link
	// Problem says why a known tablet did not answer.
	Problem error
}

// Begin reads the known tablets, tries each until one answers and chooses the
// route from what it says (FR-001).
func (f Finder) Begin(ctx context.Context, searching func()) (Visit, error) {
	all, err := f.Known.Load()
	if err != nil {
		return Visit{}, err
	}
	visit := Visit{Route: domain.RouteFor(domain.Situation{Known: len(all) > 0})}
	for _, known := range all {
		l, err := f.Find(ctx, known, searching)
		if err != nil {
			visit.Problem = err
			continue
		}
		route, err := RouteOf(ctx, l)
		if err != nil {
			l.Close()
			visit.Problem = err
			continue
		}
		return Visit{Route: route, Link: l}, nil
	}
	return visit, nil
}

// RouteOf chooses the route for a tablet that is connected.
func RouteOf(ctx context.Context, l *Link) (domain.Route, error) {
	software, err := ask(ctx, l, func(t Tablet) (string, error) { return t.Software(ctx) })
	if err != nil {
		return 0, err
	}
	held, err := ask(ctx, l, func(t Tablet) (domain.Preparation, error) { return t.Preparation(ctx) })
	return domain.RouteFor(domain.Situation{
		Known: true, Answers: true, Software: software, PreparedFor: l.Known.PreparedFor, Preparation: held,
	}), err
}
