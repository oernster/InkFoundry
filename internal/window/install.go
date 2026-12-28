package window

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file puts apps on the tablet: the place some of them need, the work and what an app that is
// open asks of the user.

// install asks for the places that are missing, then does the work.
func (s *Session) install(apps []domain.App, settings application.Settings) screen {
	return func(ctx context.Context) screen {
		waiting, err := read(ctx, s, func(ctx context.Context, l *application.Link) ([]domain.App, error) {
			return application.NeedPlace(ctx, l, apps)
		})
		if err != nil {
			return s.unread(err)
		}
		next := s.installing(apps, settings)
		for _, app := range slices.Backward(waiting) {
			if settings[app.ID] == nil {
				next = s.place(app, settings, "", nil, "", next)
			}
		}
		return next
	}
}

// place asks where an app is for (FR-090, FR-091). Skipping it leaves the app out (FR-092).
func (s *Session) place(app domain.App, settings application.Settings, typed string, found []application.Place, problem string, then screen) screen {
	return func(ctx context.Context) screen {
		chosen := 0
		scene := func() Scene {
			shown := Scene{
				Screen: screenPlace, Title: "Where is " + app.Name + " for?",
				Lead: app.Name + " shows the weather and warnings for one place.",
				Note: "The place is sent to a place lookup and stored on the tablet only",
				Field: &Field{
					Label: "Town or postcode", Value: typed, Problem: problem, Send: action("look", "Look up"),
					Hint: "A town; a postcode with its country, such as SW1A 1AA, UK.",
				},
				Actions: []Action{action("skip", "Skip "+app.Name)},
			}
			for i, p := range found {
				shown.Options = append(shown.Options, Tick{Name: strconv.Itoa(i), Label: p.Label, On: i == chosen})
			}
			if len(found) > 0 {
				shown.Actions = append(shown.Actions, goAhead("use", "Use this place"))
			}
			return shown
		}
		key, words := s.ask(ctx, scene(), func(name string, _ bool) Scene {
			if at, err := strconv.Atoi(name); err == nil && at >= 0 && at < len(found) {
				chosen = at
			}
			return scene()
		})
		switch key {
		case "use":
			settings[app.ID] = found[chosen].Settings
			return then
		case "skip":
			return then
		case "look":
			return s.lookUp(app, settings, words, then)
		}
		return s.left(key)
	}
}

func (s *Session) lookUp(app domain.App, settings application.Settings, typed string, then screen) screen {
	return func(ctx context.Context) screen {
		s.working("Looking up the place", "Asking the place lookup")
		found, err := application.FindPlace(ctx, s.Places, typed)
		problem := ""
		switch {
		case errors.Is(err, application.ErrNoPlace):
			problem = "No place of that name was found. Check the spelling or try the nearest town."
		case err != nil:
			s.Log.Line("a place lookup failed")
			problem = "The place could not be looked up: " + application.Words(err) + "."
		}
		return s.place(app, settings, typed, found, problem, then)
	}
}

func (s *Session) installing(apps []domain.App, settings application.Settings) screen {
	return func(ctx context.Context) screen {
		going, stop := context.WithCancel(ctx)
		defer stop()
		w := &watcher{session: s, ctx: ctx, apps: apps, stop: stop, far: map[string]far{}}
		w.show("")
		verdict := s.Installer.Install(going, s.link, apps, settings, w)
		back := way{goAhead("apps", "Back to the apps"), s.apps}
		var rest []domain.App
		for i, r := range verdict.Results {
			if !r.OK {
				rest = append(rest, apps[i])
			}
		}
		if len(rest) == 0 {
			return s.ended(ctx, verdict, s.quit(), back)
		}
		back.Action = action("apps", "Back to the apps")
		return s.ended(ctx, verdict, s.quit(), back, way{goAhead("rest", "Try the rest again"), s.install(rest, settings)})
	}
}

// watcher is what an install or a removal says and asks through the window.
type watcher struct {
	session *Session
	ctx     context.Context
	// apps are those being installed; none in a removal, which cannot be skipped.
	apps []domain.App
	stop context.CancelFunc
	far  map[string]far
	said string
}

// far is how much of an app was fetched, then copied, in hundredths.
type far struct{ fetched, copied int }

// show turns to the work, afresh or after a question.
func (w *watcher) show(at string) {
	title := "Installing " + count(len(w.apps), "app")
	if len(w.apps) == 1 {
		title = "Installing " + w.apps[0].Name
	}
	status := w.said
	if status == "" {
		status = "Reading the tablet"
	}
	w.session.work(Scene{Title: title, Progress: w.progress(at, status), Actions: []Action{action("stop", "Stop")}},
		map[string]func(){"stop": func() {
			w.session.amend(func(now *Scene) {
				now.Actions, now.Note = []Action{}, "Stopping once the app in hand is finished or undone"
			})
			w.stop()
		}})
}

// progress words the work with the app of that id under way. Bytes stand for time.
func (w *watcher) progress(at, status string) *Progress {
	p := &Progress{Status: status}
	var done, total int64
	for _, app := range w.apps {
		come := w.far[app.ID]
		done += app.Package.Size*int64(come.fetched)/100 + app.Room*int64(come.copied)/100
		total += app.Package.Size + app.Room
		stage := Stage{Words: app.Name + " " + app.Version}
		switch {
		case come.copied == 100:
			stage.State = stageDone
		case app.ID == at:
			stage.State = stageNow
		}
		p.Stages = append(p.Stages, stage)
	}
	p.Percent = percent(done, total)
	return p
}

// Progress shows how far an app has come. The page is told only when its words change.
func (w *watcher) Progress(p application.Progress) {
	come, doing := w.far[p.App.ID], "downloading"
	if p.Copying {
		come.copied, doing = percent(p.Done, p.Total), "copying to the tablet"
	} else {
		come.fetched = percent(p.Done, p.Total)
	}
	w.far[p.App.ID] = come
	status := fmt.Sprintf("%s: %s, %s of %s", p.App.Name, doing, application.Size(p.Done), application.Size(p.Total))
	if status == w.said && come.copied < 100 {
		return
	}
	w.said = status
	w.session.amend(func(now *Scene) { now.Progress = w.progress(p.App.ID, status) })
}

// AppIsOpen asks the user to close an app (FR-071). A page nobody answers stops the work.
func (w *watcher) AppIsOpen(app domain.App) application.Choice {
	scene := Scene{
		Screen: screenGuide, Title: app.Name + " is open on the tablet", Drawing: "openapp",
		Lead:    "An open app cannot be replaced or removed. Close it on the tablet, so nothing you are writing is lost:",
		Steps:   []string{"Tap the three bars at the bottom right.", "Tap *Close " + app.Name + "*."},
		Actions: []Action{action("stop", "Stop")},
	}
	if len(w.apps) > 1 {
		scene.Actions = append(scene.Actions, action("skip", "Skip "+app.Name))
	}
	scene.Actions = append(scene.Actions, goAhead("closed", "I have closed it"))
	key, _ := w.session.ask(w.ctx, scene, nil)
	if len(w.apps) > 0 {
		w.show(app.ID)
	} else {
		w.session.working("Removing "+app.Name, "Taking it off the tablet")
	}
	switch key {
	case "closed":
		return application.ChoiceClosed
	case "skip":
		return application.ChoiceSkip
	}
	return application.ChoiceStop
}
