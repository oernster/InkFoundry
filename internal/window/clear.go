package window

import (
	"context"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file clears what one app has fetched and saved, which its notes and settings are no part of.

// clear asks before anything goes (FR-138).
func (s *Session) clear(app domain.App, saved int64, back screen) screen {
	return func(ctx context.Context) screen {
		return s.offer(ctx, Scene{
			Screen: screenPlain, Title: "Clear what " + app.Name + " has saved?",
			Lead: "This frees " + application.Taken(saved) + " on the tablet.",
			Boxes: []Box{{Lines: []string{
				"*Goes:* what it has fetched to show you, such as articles and pictures, with its log.",
				"*Stays:* the app, your handwritten notes, your bookmarks and your settings.",
				"*Afterwards:* it needs Wi-Fi to show those things again. It fetches them as they are then, which may differ from what you read before.",
			}}},
		}, way{action("cancel", "Cancel"), back}, way{risky("clear", "Clear it"), s.clearing(app)})
	}
}

func (s *Session) clearing(app domain.App) screen {
	return func(ctx context.Context) screen {
		w := clearer{session: s, ctx: ctx, app: app}
		w.show()
		verdict := s.Installer.Clear(ctx, s.link, app, w)
		back := way{goAhead("apps", "Back to the apps"), s.apps}
		if verdict.Good {
			return s.ended(ctx, verdict, s.quit(), back)
		}
		back.Action = action("apps", "Back to the apps")
		return s.ended(ctx, verdict, s.quit(), back, way{goAhead("again", "Try again"), s.clearing(app)})
	}
}

// clearer is what clearing says and asks through the window. It is one step, so there is no part done to show.
type clearer struct {
	session *Session
	ctx     context.Context
	app     domain.App
}

func (c clearer) show() {
	c.session.work(Scene{Title: "Clearing what " + c.app.Name + " has saved", Progress: &Progress{Status: "Deleting it from the tablet"}}, nil)
}

func (clearer) Progress(application.Progress) {}

// AppIsOpen asks the user to close the app, then turns back to the work.
func (c clearer) AppIsOpen(app domain.App) application.Choice {
	choice := c.session.askToClose(c.ctx, app, false)
	c.show()
	return choice
}
