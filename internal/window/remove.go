package window

import (
	"context"
	"strings"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file takes apps off the tablet: those that are ticked in the list, else one from its own screen.

// remove asks before apps go (FR-083). Cancel leads to cancelled, a second thought about the notes
// to back.
func (s *Session) remove(apps []domain.App, cancelled, back screen) screen {
	return func(ctx context.Context) screen {
		notes := false
		scene := func() Scene {
			shown := Scene{
				Screen: screenPlain, Title: "Remove " + named(apps) + "?",
				Lead:    "The app goes. Your notes, your settings and what it has saved stay on the tablet, so they are there if you install it again.",
				Tick:    &Tick{Name: "notes", On: notes, Label: "Delete my notes, my settings and all that was saved for " + named(apps) + " as well"},
				Actions: []Action{action("cancel", "Cancel"), risky("remove", "Remove "+named(apps))},
			}
			if len(apps) > 1 {
				shown.Lead = "These apps go. Your notes, your settings and what they have saved stay on the tablet, so they are there if you install them again."
				shown.Boxes = []Box{{Words: names(apps)}}
			}
			return shown
		}
		yes := func(context.Context) screen {
			if notes {
				return s.removeNotes(apps, back)
			}
			return s.removing(apps, application.Removal{})
		}
		return s.follow(ctx, scene(), func(_ string, on bool) Scene { notes = on; return scene() },
			way{action("cancel", ""), cancelled}, way{action("remove", ""), yes})
	}
}

// removeNotes is the second question, which names what is lost (FR-084).
func (s *Session) removeNotes(apps []domain.App, back screen) screen {
	return func(ctx context.Context) screen {
		title := "Delete your " + named(apps) + " notes?"
		if len(apps) > 1 {
			title = "Delete your notes in " + named(apps) + "?"
		}
		return s.offer(ctx, Scene{
			Screen: screenPlain, Title: title,
			Boxes: []Box{{Warn: true, Words: "This deletes your handwritten notes, your bookmarks, your settings and " +
				"everything else kept in " + names(apps) + ". *It cannot be undone.* Copies you had an app save elsewhere on the tablet stay."}},
		}, way{action("cancel", "Cancel"), back},
			way{risky("delete", "Delete them"), s.removing(apps, application.Removal{Notes: true, NotesAgain: true})},
			way{goAhead("keep", "Keep my notes"), s.removing(apps, application.Removal{})})
	}
}

func (s *Session) removing(apps []domain.App, agreed application.Removal) screen {
	return func(ctx context.Context) screen {
		w := &remover{session: s, ctx: ctx, apps: apps, gone: map[string]bool{}}
		w.show("")
		s.unknow()
		verdict, err := s.Installer.Remove(ctx, s.link, apps, agreed, w)
		if err != nil {
			return s.trouble(err, s.apps)
		}
		back := way{goAhead("apps", "Back to the apps"), s.apps}
		rest := missed(apps, verdict)
		if len(apps) == 1 || len(rest) == 0 {
			return s.ended(ctx, verdict, s.quit(), back)
		}
		back.Action = action("apps", "Back to the apps")
		return s.ended(ctx, verdict, s.quit(), back, way{goAhead("rest", "Try the rest again"), s.removing(rest, agreed)})
	}
}

// remover is what a removal says and asks through the window.
type remover struct {
	session *Session
	ctx     context.Context
	apps    []domain.App
	gone    map[string]bool
}

// show turns to the work with the app of that id under way.
func (r *remover) show(at string) {
	r.session.work(Scene{Title: "Removing " + named(r.apps), Progress: r.progress(at)}, nil)
}

func (r *remover) progress(at string) *Progress {
	p := &Progress{Status: "Taking " + named(r.apps) + " off the tablet"}
	// One app goes in one step, which has no part done to show.
	if len(r.apps) == 1 {
		return p
	}
	p.Measured, p.Percent = true, percent(int64(len(r.gone)), int64(len(r.apps)))
	for _, app := range r.apps {
		stage := Stage{Words: app.Name}
		switch {
		case r.gone[app.ID]:
			stage.State = stageDone
		case app.ID == at:
			stage.State = stageNow
		}
		p.Stages = append(p.Stages, stage)
	}
	return p
}

// Progress shows which app is going and which have gone.
func (r *remover) Progress(p application.Progress) {
	if p.Done == p.Total {
		r.gone[p.App.ID] = true
	}
	r.session.amend(func(now *Scene) { now.Progress = r.progress(p.App.ID) })
}

// AppIsOpen asks the user to close an app, then turns back to the work.
func (r *remover) AppIsOpen(app domain.App) application.Choice {
	choice := r.session.askToClose(r.ctx, app, len(r.apps) > 1)
	r.show(app.ID)
	return choice
}

// named is one app by its name, several by how many they are.
func named(apps []domain.App) string {
	if len(apps) == 1 {
		return apps[0].Name
	}
	return count(len(apps), "app")
}

// names lists apps as a sentence does.
func names(apps []domain.App) string {
	all := make([]string, len(apps))
	for i, app := range apps {
		all[i] = app.Name
	}
	last := len(all) - 1
	if last < 1 {
		return strings.Join(all, "")
	}
	return strings.Join(all[:last], ", ") + " and " + all[last]
}
