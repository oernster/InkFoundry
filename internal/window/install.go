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
				Note: "The place is sent to a place lookup, then stored on the tablet. " + app.Name + " asks its weather and warning services about it.",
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
			return s.useplace(app, settings, words, found, chosen, then)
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
		s.lookingUp()
		found, err := application.FindPlace(ctx, s.Places, typed)
		return s.place(app, settings, typed, found, s.placeless(err), then)
	}
}

// useplace makes the settings of the place that was picked.
func (s *Session) useplace(app domain.App, settings application.Settings, typed string, found []application.Place, chosen int, then screen) screen {
	return func(ctx context.Context) screen {
		s.lookingUp()
		made, err := found[chosen].Settings(ctx)
		if err != nil {
			return s.place(app, settings, typed, found, s.placeless(err), then)
		}
		settings[app.ID] = made
		return then
	}
}

func (s *Session) lookingUp() { s.working("Looking up the place", "Asking the place lookup") }

// placeless says why a lookup gave nothing. The log is not told the place.
func (s *Session) placeless(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, application.ErrNoPlace):
		return "No place of that name was found. Check the spelling or try the nearest town."
	}
	s.Log.Line("a place lookup failed")
	return "The place could not be looked up: " + application.Words(err) + "."
}

func (s *Session) installing(apps []domain.App, settings application.Settings) screen {
	return func(ctx context.Context) screen {
		going, stop := context.WithCancel(ctx)
		defer stop()
		w := &watcher{session: s, ctx: ctx, apps: apps, stop: stop, far: map[string]far{}}
		w.show("")
		s.unknow()
		verdict := s.Installer.Install(going, s.link, apps, settings, w)
		back := way{goAhead("apps", "Back to the apps"), s.apps}
		rest := missed(apps, verdict)
		if len(rest) == 0 {
			return s.ended(ctx, verdict, s.quit(), back)
		}
		back.Action = action("apps", "Back to the apps")
		return s.ended(ctx, verdict, s.quit(), back, way{goAhead("rest", "Try the rest again"), s.install(rest, settings)})
	}
}

// missed are the apps that a verdict, which has a line for each, says did not work.
func missed(apps []domain.App, verdict application.Verdict) []domain.App {
	var rest []domain.App
	for i, r := range verdict.Results {
		if !r.OK {
			rest = append(rest, apps[i])
		}
	}
	return rest
}

// watcher is what an install says and asks through the window.
type watcher struct {
	session *Session
	ctx     context.Context
	apps    []domain.App
	stop    context.CancelFunc
	far     map[string]far
	said    string
}

// far is how much of an app was fetched, then copied, in hundredths.
type far struct{ fetched, copied int }

// show turns to the work, afresh or after a question.
func (w *watcher) show(at string) {
	status := w.said
	if status == "" {
		status = "Reading the tablet"
	}
	w.session.work(Scene{Title: "Installing " + named(w.apps), Progress: w.progress(at, status), Actions: []Action{action("stop", "Stop")}},
		map[string]func(){"stop": func() {
			w.session.amend(func(now *Scene) {
				now.Actions, now.Note = []Action{}, "Stopping once the app in hand is finished or undone"
			})
			w.stop()
		}})
}

// progress words the work with the app of that id under way. Bytes stand for time.
func (w *watcher) progress(at, status string) *Progress {
	p := &Progress{Status: status, Measured: true}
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

// Progress shows how far an app has come. The page is told only when its words change. A copy that
// begins again after a lost connection does not take the bar back.
func (w *watcher) Progress(p application.Progress) {
	come, doing := w.far[p.App.ID], "downloading"
	if p.Copying {
		come.copied, doing = max(come.copied, percent(p.Done, p.Total)), "copying to the tablet"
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

// AppIsOpen asks the user to close an app, then turns back to the work.
func (w *watcher) AppIsOpen(app domain.App) application.Choice {
	choice := w.session.askToClose(w.ctx, app, len(w.apps) > 1)
	w.show(app.ID)
	return choice
}

// askToClose asks for an app that is open to be closed (FR-071). It can be skipped when it is one of
// several. A page nobody answers stops the work.
func (s *Session) askToClose(ctx context.Context, app domain.App, several bool) application.Choice {
	scene := Scene{
		Screen: screenGuide, Title: app.Name + " is open on the tablet", Drawing: "openapp",
		Lead:    "An open app cannot be replaced, cleared or removed. Close it on the tablet, so nothing you are writing is lost:",
		Steps:   []string{"Tap the three bars at the bottom right.", "Tap *Close " + app.Name + "*."},
		Actions: []Action{action("stop", "Stop")},
	}
	if several {
		scene.Actions = append(scene.Actions, action("skip", "Skip "+app.Name))
	}
	scene.Actions = append(scene.Actions, goAhead("closed", "I have closed it"))
	s.occupy(true)
	defer s.occupy(false)
	key, _ := s.ask(ctx, scene, nil)
	switch key {
	case "closed":
		return application.ChoiceClosed
	case "skip":
		return application.ChoiceSkip
	}
	return application.ChoiceStop
}
