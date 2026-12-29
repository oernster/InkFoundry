package window

import (
	"context"
	"errors"
	"fmt"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file is the way in: from the start (or a fresh look) to a connected tablet's first screen.

// opening looks for a tablet this computer knows, with a look at the published list meanwhile: a
// newer InkFoundry is offered before anything else, even to somebody without a tablet (FR-086).
func (s *Session) opening(ctx context.Context) screen {
	list := s.glance(ctx)
	next := s.finding(ctx)
	s.heed(<-list)
	if next == nil {
		return nil
	}
	if offer := s.renewal(next); offer != nil {
		return offer
	}
	return next
}

// finding is the search for the tablet (FR-001).
func (s *Session) finding(ctx context.Context) screen {
	s.drop()
	looking, stop := context.WithCancel(ctx)
	defer stop()
	useCable := map[string]func(){"cable": stop}
	last := ""
	visit, err := s.Finder.Begin(looking, func(at string, further bool) {
		last = at
		scene := Scene{Title: "Finding your tablet", Progress: &Progress{Status: lookingAt(at, further)}}
		if s.Scene().Title == scene.Title {
			s.amend(func(now *Scene) { now.Progress = scene.Progress })
			return
		}
		scene.Actions = []Action{action("cable", "Use the cable")}
		s.work(scene, useCable)
	})
	if looking.Err() != nil && visit.Link != nil {
		// It answered just as the search was called off.
		visit.Link.Close()
	}
	switch {
	case ctx.Err() != nil:
		return nil
	case looking.Err() != nil:
		return s.connect
	case err != nil:
		return s.trouble(err, s.opening)
	case visit.Link != nil:
		s.link = visit.Link
		return s.leadTo(visit.Route)
	case visit.Route == domain.RouteWelcome:
		return s.welcome
	}
	return s.away(last, visit.Problem)
}

func lookingAt(at string, further bool) string {
	switch {
	case at == "":
		return "Looking for it on your network"
	case further:
		return fmt.Sprintf("It was not at %s, so InkFoundry is looking for it on your network", at)
	}
	return "Looking for it at " + at
}

// away is a known tablet that was not reached.
func (s *Session) away(at string, why error) screen {
	cable, again := way{action("cable", "Use the cable"), s.connect}, way{goAhead("again", "Look again"), s.opening}
	switch {
	case errors.Is(why, application.ErrStranger):
		return func(ctx context.Context) screen {
			return s.ended(ctx, application.Verdict{
				Title: "This may not be your tablet",
				Lead: fmt.Sprintf("The device at %s does not have your tablet's identity. InkFoundry sent it nothing. "+
					"If you have reset the tablet, connect it with the cable.", at),
			}, s.quit(), again, way{goAhead("cable", "Use the cable"), s.connect})
		}
	case errors.Is(why, application.ErrNeedsPassword):
		return func(ctx context.Context) screen {
			return s.offer(ctx, Scene{
				Screen: screenPlain, Title: "The tablet no longer knows this computer",
				Lead: "It does not accept this computer's key any more. Connect it with the cable and type its password once more.",
			}, s.quit(), way{goAhead("cable", "Use the cable"), s.connect})
		}
	case errors.Is(why, application.ErrNotFound):
		return func(ctx context.Context) screen {
			return s.offer(ctx, Scene{
				Screen: screenPlain, Title: "The tablet did not answer",
				Lead: "It sleeps soon after the last touch. Press its power button once, check it is on the same Wi-Fi as this computer, then look again.",
			}, way{action("forget", "Forget it"), s.forgetHere}, cable, again)
		}
	}
	return s.trouble(why, s.opening)
}

// trouble says what went wrong where no screen of its own fits.
func (s *Session) trouble(err error, again screen) screen {
	return func(ctx context.Context) screen {
		s.Log.Line("trouble: " + err.Error())
		return s.ended(ctx, application.Problem(err), s.quit(), way{goAhead("again", "Try again"), again})
	}
}

// route reads the connected tablet afresh and goes where it leads.
func (s *Session) route(ctx context.Context) screen {
	route, err := read(ctx, s, application.RouteOf)
	if err != nil {
		return s.unread(err)
	}
	return s.leadTo(route)
}

func (s *Session) leadTo(route domain.Route) screen {
	switch route {
	case domain.RouteApps:
		return s.apps
	case domain.RouteRepair:
		return s.repair
	}
	return s.prepare
}

// published gives the catalogue, fetched the first time it is needed. When it cannot, it gives the
// screen that says so (FR-101).
func (s *Session) published(ctx context.Context, again screen) (domain.Catalogue, screen) {
	s.adopt()
	if s.catalogue == nil {
		if err := s.fetch(ctx); err != nil {
			return domain.Catalogue{}, s.offline(again)
		}
	}
	if offer := s.renewal(again); offer != nil {
		return domain.Catalogue{}, offer
	}
	return *s.catalogue, nil
}
