package application

import (
	"context"

	"inkfoundry/internal/domain"
)

// WorthClearing tells whether an app has saved enough for clearing it to free room that shows. Below
// that there is little more than its log.
func WorthClearing(saved int64) bool { return saved >= bytesInMB }

// Clear deletes what one app has fetched and saved. The app stays, with its notes and settings
// (FR-138). It must be closed: an open app goes on writing there.
func (i Installer) Clear(ctx context.Context, l *Link, app domain.App, w Window) Verdict {
	_, err := closed(ctx, l, app, w)
	if err == nil {
		err = l.do(ctx, func(t Tablet) error { return t.RemoveSaved(ctx, app.ID) })
	}
	if err != nil {
		i.Log.Line(app.ID + ": what it saved was not cleared: " + Words(err))
		return Verdict{Title: "What " + app.Name + " has saved was not cleared", Lead: sentence(Words(err)) + " You can try again.", ShowLog: true}
	}
	i.Log.Line(app.ID + ": what it saved was cleared")
	return Verdict{
		Good: true, Title: "What " + app.Name + " had saved was cleared",
		Lead: "The app, your notes and your settings are still there. It fetches things again over Wi-Fi as you open them.",
	}
}
