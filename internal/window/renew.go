package window

import (
	"context"
	"errors"
	"fmt"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file offers a newer InkFoundry and puts it in place of the one that runs.

// glanceTime is how long the look at the list may hold up the first screen after the search.
const glanceTime = 3 * time.Second

// glanced is what a look at the list brought.
type glanced struct {
	list *domain.Catalogue
	err  error
}

// glance fetches the list beside the search for the tablet, unless it is there already.
func (s *Session) glance(ctx context.Context) <-chan glanced {
	seen := make(chan glanced, 1)
	if s.catalogue != nil {
		seen <- glanced{}
		return seen
	}
	source := s.Catalogue
	go func() {
		look := glanced{}
		defer func() {
			if fault := recover(); fault != nil {
				look = glanced{err: fmt.Errorf("a fault while the list was fetched: %v", fault)}
			}
			seen <- look
		}()
		ctx, stop := context.WithTimeout(ctx, glanceTime)
		defer stop()
		c, err := application.LoadCatalogue(ctx, source)
		if look.err = err; err == nil {
			look.list = &c
		}
	}()
	return seen
}

// heed keeps what a glance brought. A failure is only logged: the list is fetched again when it is
// needed, which then says so.
func (s *Session) heed(look glanced) {
	if look.err != nil {
		s.Log.Line("no catalogue yet: " + look.err.Error())
	}
	if look.list != nil {
		s.catalogue = look.list
	}
}

// renewal is the offer of a newer InkFoundry (FR-086), nil when there is none or it was made.
func (s *Session) renewal(then screen) screen {
	if s.catalogue == nil || s.toldNewer {
		return nil
	}
	release, newer := s.catalogue.NewerThan(s.Version)
	if !newer {
		return nil
	}
	s.toldNewer = true
	return s.newer(release, then)
}

func (s *Session) newer(release domain.Release, then screen) screen {
	lead := "Download it and run it in place of this one. It keeps your tablet and its key."
	ahead := s.downloadPage(release, then)
	if release.ReplacesItself() {
		lead = "InkFoundry downloads it (" + application.Size(release.Program.Size) + "), puts it in place of this one and opens again. " +
			"It keeps your tablet and its key."
		ahead = way{goAhead("renew", "Update now"), s.renew(release, then)}
	}
	return func(ctx context.Context) screen {
		return s.offer(ctx, Scene{
			Screen: screenPlain, Title: "A newer InkFoundry is ready", Lead: lead,
			Change: &Change{From: s.Version, To: release.Version},
		}, way{action("later", "Not now"), then}, ahead)
	}
}

// downloadPage leaves the download to the user.
func (s *Session) downloadPage(release domain.Release, then screen) way {
	return way{goAhead("download", "Open the download page"), func(context.Context) screen {
		if err := s.Open(release.Page); err != nil {
			return s.trouble(fmt.Errorf("the page %s could not be opened: %w", release.Page, err), then)
		}
		return then
	}}
}

// renew updates InkFoundry itself (FR-089). When it has, the program ends: the new one waits for that.
func (s *Session) renew(release domain.Release, then screen) screen {
	return func(ctx context.Context) screen {
		going, stop := context.WithCancel(ctx)
		defer stop()
		size, said := release.Program.Size, ""
		s.work(Scene{
			Title: "Updating InkFoundry", Progress: &Progress{Status: "Asking for InkFoundry " + release.Version},
			Actions: []Action{action("stop", "Stop")},
		}, map[string]func(){"stop": stop})
		err := s.Renewer.Renew(going, release.Program, func(got int64) {
			status := fmt.Sprintf("Downloading, %s of %s", application.Size(got), application.Size(size))
			if status == said {
				return
			}
			said = status
			s.amend(func(now *Scene) { now.Progress = &Progress{Status: status, Percent: percent(got, size)} })
		})
		switch {
		case err == nil:
			s.Log.Line("InkFoundry " + release.Version + " is in place and opens")
			return nil
		case errors.Is(err, context.Canceled):
			return then
		}
		s.Log.Line("InkFoundry was not updated: " + err.Error())
		if errors.Is(err, application.ErrNotReopened) {
			return s.ended(ctx, application.Verdict{
				Good: true, Title: "InkFoundry " + release.Version + " is in place",
				Lead: "It could not be opened from here. Close this window, then open InkFoundry as you always do.",
			}, s.quit())
		}
		v := application.Problem(err)
		v.Title = "InkFoundry was not updated"
		v.Lead += " Nothing was changed: this InkFoundry works as before."
		return s.ended(ctx, v, way{action("on", "Go on without it"), then}, s.downloadPage(release, then))
	}
}
