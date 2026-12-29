package application

import (
	"context"

	"inkfoundry/internal/domain"
)

// WorthClearing tells whether an app has saved enough for clearing it to free room that shows. Below
// that there is little more than its log.
func WorthClearing(saved int64) bool { return saved >= bytesInMB }

// Saved words what clearing an app takes away, what it leaves and how the app gets it back.
type Saved struct{ Goes, Stays, Afterwards string }

// SavedBy tells apart an app that fetches what it saves, one that writes it out of itself (FR-140) and
// one of which the list says neither or which is on no list.
func SavedBy(app domain.App) Saved {
	switch {
	case app.Grows:
		return Saved{
			Goes:       "what it has fetched to show you, such as articles and pictures, with its log.",
			Stays:      "the app, your handwritten notes, your bookmarks and your settings.",
			Afterwards: "it needs Wi-Fi to show those things again. It fetches them as they are then, which may differ from what you read before.",
		}
	case app.FirstUse > 0:
		return Saved{
			Goes:       "what it wrote for itself when it was first used, with its log.",
			Stays:      "the app and all that is yours: what you saved, your handwritten notes and your settings.",
			Afterwards: "it writes the same again when it next needs it, which takes the same room. It needs no Wi-Fi for that.",
		}
	}
	return Saved{
		Goes:       "what it has saved for itself, with its log.",
		Stays:      "the app, your handwritten notes and your settings.",
		Afterwards: "it saves again what it needs. If it had fetched that, it needs Wi-Fi to do so and it may differ from what you saw before.",
	}
}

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
		Lead: "The app, your notes and your settings are still there. From now on " + SavedBy(app).Afterwards,
	}
}
