package application

import (
	"context"
	"slices"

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
// route from what it says (FR-001). One on the cable comes first: the cable is the
// faster way. Then it tells where it looks: at the last address of each, further
// when it is not there.
func (f Finder) Begin(ctx context.Context, looking func(at string, further bool)) (Visit, error) {
	all, err := f.Known.Load()
	if err != nil {
		return Visit{}, err
	}
	visit := Visit{Route: domain.RouteFor(domain.Situation{Known: len(all) > 0})}
	ways := []func() (*Link, error){}
	if identity := f.plugged(ctx); indexOf(all, identity) >= 0 {
		ways = append(ways, func() (*Link, error) { return f.OpenWithKey(ctx, domain.CableAddress, identity) })
	}
	for _, known := range all {
		ways = append(ways, func() (*Link, error) {
			looking(known.Address, false)
			return f.Find(ctx, known, func() { looking(known.Address, true) })
		})
	}
	for _, open := range ways {
		l, err := open()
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

// plugged is the identity of the device on the cable; empty when there is none. The cable
// brings a little network of its own, so without one nothing is asked.
func (f Finder) plugged(ctx context.Context) string {
	own, err := f.Networks.Own()
	if err != nil || !slices.ContainsFunc(own, domain.HoldsCable) {
		return ""
	}
	identity, err := f.Dialer.Identity(ctx, domain.CableAddress)
	if err != nil {
		return ""
	}
	return identity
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

// Facts is what the window shows of a tablet.
type Facts struct {
	Software    string
	Free        int64
	Preparation domain.Preparation
}

// ReadFacts reads them and changes nothing.
func ReadFacts(ctx context.Context, l *Link) (Facts, error) {
	return ask(ctx, l, func(t Tablet) (Facts, error) {
		var f Facts
		var err error
		if f.Software, err = t.Software(ctx); err != nil {
			return f, err
		}
		if f.Free, err = t.FreeRoom(ctx); err != nil {
			return f, err
		}
		f.Preparation, err = t.Preparation(ctx)
		return f, err
	})
}
