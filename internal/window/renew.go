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

// ByHandOn is what the user does with a newer InkFoundry on a system, by Go's name for it. It is
// empty on Windows, where InkFoundry puts it in place itself. On macOS it is one file of a signed
// app, which would no longer open; on Linux the program cannot write to its own package.
func ByHandOn(system string) string {
	switch system {
	case "windows":
		return ""
	case "darwin":
		return "Download it, close this one, then drag the new one to Applications in its place."
	default:
		return "Download it, close this one, then run flatpak install --user InkFoundry.flatpak in the folder it was saved to."
	}
}

// glance fetches the list beside the search for the tablet, unless it is there already.
func (s *Session) glance(ctx context.Context) <-chan glanced {
	s.adopt()
	seen := make(chan glanced, 1)
	if s.catalogue != nil {
		seen <- glanced{list: s.catalogue}
		return seen
	}
	s.standing(updateChecking)
	source := s.Catalogue
	go func() { seen <- look(ctx, source, glanceTime) }()
	return seen
}

// heed keeps what a glance brought. A failure stops nobody: the list is fetched again when it is
// needed, which then says so.
func (s *Session) heed(seen glanced) {
	if seen.err != nil {
		s.Log.Line("no catalogue yet: " + seen.err.Error())
	} else {
		s.catalogue = seen.list
	}
	s.learn(seen)
}

// newerIn gives the InkFoundry on the list when it is newer than this one. Where the user puts it in
// place, the setup program is of no use, so it is left out.
func (s *Session) newerIn(list domain.Catalogue) (domain.Release, bool) {
	release, newer := list.NewerThan(s.Version)
	if s.ByHand != "" {
		release.Setup = domain.File{}
	}
	return release, newer
}

// renewal is the offer of a newer InkFoundry (FR-086), nil when there is none or it was made.
func (s *Session) renewal(then screen) screen {
	if s.catalogue == nil || s.toldNewer {
		return nil
	}
	release, newer := s.newerIn(*s.catalogue)
	if !newer {
		return nil
	}
	s.toldNewer = true
	return s.newer(release, then)
}

func (s *Session) newer(release domain.Release, then screen) screen {
	lead := "Download it and run it in place of this one. It keeps your tablet and its key."
	if release.ReplacesItself() {
		lead = "InkFoundry downloads it (" + application.Size(release.Setup.Size) + "), puts it in place of this one and opens again. " +
			"It keeps your tablet and its key."
	}
	if s.ByHand != "" {
		lead = s.ByHand + " It keeps your tablet and its key."
	}
	return func(ctx context.Context) screen {
		return s.offer(ctx, Scene{
			Screen: screenPlain, Title: "A newer InkFoundry is ready", Lead: lead,
			Change: &Change{From: s.Version, To: release.Version},
		}, way{action("later", "Not now"), then}, s.onward(release, then))
	}
}

// onward is how a release is come by: InkFoundry fetches it, else the user does.
func (s *Session) onward(release domain.Release, then screen) way {
	if release.ReplacesItself() {
		return way{goAhead("renew", "Update now"), s.renew(release, then)}
	}
	return s.downloadPage(release, then)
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
		size, said := release.Setup.Size, ""
		s.standing(updateUnderWay)
		s.work(Scene{
			Title: "Updating InkFoundry", Progress: &Progress{Status: "Asking for InkFoundry " + release.Version, Measured: true},
			Actions: []Action{action("stop", "Stop")},
		}, map[string]func(){"stop": stop})
		err := s.Renewer.Renew(going, release.Setup, func(got int64) {
			status := fmt.Sprintf("Downloading, %s of %s", application.Size(got), application.Size(size))
			if status == said {
				return
			}
			said = status
			s.amend(func(now *Scene) {
				now.Progress = &Progress{Status: status, Percent: percent(got, size), Measured: true}
			})
		})
		switch {
		case err == nil:
			s.Log.Line("InkFoundry " + release.Version + " is in place and opens")
			return nil
		case errors.Is(err, context.Canceled):
			s.standing(updateNewer)
			return then
		}
		s.Log.Line("InkFoundry was not updated: " + err.Error())
		if errors.Is(err, application.ErrNotReopened) {
			return s.ended(ctx, application.Verdict{
				Good: true, Title: "InkFoundry " + release.Version + " is in place",
				Lead: "It could not be opened from here. Close this window, then open InkFoundry as you always do.",
			}, s.quit())
		}
		s.standing(updateNewer)
		v := application.Problem(err)
		v.Title = "InkFoundry was not updated"
		v.Lead += " Nothing was changed: this InkFoundry works as before."
		return s.ended(ctx, v, way{action("on", "Go on without it"), then}, s.downloadPage(release, then))
	}
}
