package window

import (
	"context"
	"fmt"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file is the list of apps and the screens of one app.

// EveryApp is the name that ticks or clears all the boxes of the list at once (FR-063).
const EveryApp = ""

// apps reads the tablet and shows the list (FR-060).
func (s *Session) apps(context.Context) screen { return s.list("") }

// list is that screen with what a refresh brought, if there was one.
func (s *Session) list(news string) screen {
	return func(ctx context.Context) screen {
		catalogue, instead := s.published(ctx, s.list(news))
		if instead != nil {
			return instead
		}
		selection, err := read(ctx, s, func(ctx context.Context, l *application.Link) (domain.Selection, error) {
			return application.ListApps(ctx, l, catalogue.Apps)
		})
		if err != nil {
			return s.unread(err)
		}
		facts, err := read(ctx, s, application.ReadFacts)
		if err != nil {
			return s.unread(err)
		}
		return s.choose(selection, facts, news)
	}
}

func (s *Session) choose(selection domain.Selection, facts application.Facts, news string) screen {
	return func(ctx context.Context) screen {
		// The boxes as they stand when it is come back to.
		here := func(context.Context) screen { return s.choose(selection, facts, news) }
		title := chooseTitle(selection)
		ways := []way{{action("tablet", "Tablet"), s.tablet}, {action("refresh", "Refresh"), s.refresh}}
		scene := func() Scene {
			shown := Scene{
				Screen: screenApps, Title: title, Lead: news, Note: totalsNote(selection),
				Actions: []Action{ways[0].Action, ways[1].Action},
			}
			if len(selection.ToInstall()) > 0 {
				shown.Actions = append(shown.Actions, goAhead("install", "Install"))
			}
			shown.List = &List{Choosing: true}
			for _, r := range selection.Rows() {
				shown.List.Rows = append(shown.List.Rows, appRow(r))
			}
			s.preparedRow(shown.List, facts)
			return shown
		}
		for _, r := range selection.Rows() {
			if more := appRow(r).More; more != nil {
				ways = append(ways, way{*more, s.oneApp(r, here)})
			}
		}
		// Which apps are installed is read when the button is pressed, not when the page was made.
		install := func(ctx context.Context) screen { return s.install(selection.ToInstall(), application.Settings{}) }
		ways = append(ways, way{action("install", ""), install}, way{action("ready", ""), s.readied(facts, s.apps)})
		return s.follow(ctx, scene(), func(name string, on bool) Scene {
			switch {
			case name != EveryApp:
				selection = selection.Tick(name, on)
			case on:
				selection = selection.All()
			default:
				selection = selection.None()
			}
			return scene()
		}, ways...)
	}
}

func chooseTitle(selection domain.Selection) string {
	ready := 0
	for _, r := range selection.Rows() {
		if r.State == domain.UpdateReady {
			ready++
		}
	}
	switch ready {
	case 0:
		return "Choose your apps"
	case 1:
		return "1 update is ready"
	}
	return fmt.Sprintf("%d updates are ready", ready)
}

// totalsNote says what the ticked apps take (FR-065).
func totalsNote(selection domain.Selection) string {
	chosen := selection.ToInstall()
	if len(chosen) == 0 {
		return "Tick an app to install it"
	}
	download, room := domain.Totals(chosen)
	return fmt.Sprintf("%s: %s to download, %s on the tablet", count(len(chosen), "app"), application.Size(download), application.Size(room))
}

func count(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

func appRow(r domain.Row) Row {
	row := Row{ID: r.App.ID, Name: r.App.Name, Line: r.App.Line, Icon: r.App.Icon, On: r.Ticked}
	size := application.Size(r.App.Package.Size)
	switch r.State {
	case domain.NotInstalled:
		row.State = []string{size}
		return row
	case domain.UpToDate:
		row.State = []string{r.Have, "up to date"}
	case domain.UpdateReady:
		row.State, row.New = []string{r.Have + " → " + r.App.Version, size}, true
	case domain.NewerOnTablet:
		row.State, row.Fixed = []string{r.Have, "newer than published"}, true
	}
	more := action("more "+r.App.ID, "More")
	row.More = &more
	return row
}

// preparedRow words the row of the tablet's preparation, with a button when it needs one.
func (s *Session) preparedRow(l *List, facts application.Facts) {
	words, button := s.prepared(facts)
	l.Prepared = "Needed by every app. " + words + "."
	l.Ready = button
}

// prepared says how AppLoad stands on the tablet and gives the button that helps, if one does.
func (s *Session) prepared(facts application.Facts) (words string, button *Action) {
	p := facts.Preparation
	switch {
	case !p.Installed:
		prepare := action("ready", "Prepare…")
		return "Not on this tablet yet", &prepare
	case p.Running:
		return "Running on this tablet", nil
	case p.Ready(facts.Software, s.link.Known.PreparedFor):
		start := action("ready", "Start AppLoad")
		return "In place on this tablet, not running", &start
	}
	prepare := action("ready", "Prepare…")
	return "Not ready for this tablet's software", &prepare
}

// readied is where that button leads.
func (s *Session) readied(facts application.Facts, back screen) screen {
	if facts.Preparation.Ready(facts.Software, s.link.Known.PreparedFor) {
		return s.startAppLoad(back)
	}
	return s.route
}

// offline says that the list could not be fetched and still offers what needs no internet
// (FR-101).
func (s *Session) offline(again screen) screen {
	return func(ctx context.Context) screen {
		held, err := read(ctx, s, application.OnTablet)
		if err != nil {
			return s.unread(err)
		}
		facts, err := read(ctx, s, application.ReadFacts)
		if err != nil {
			return s.unread(err)
		}
		return s.held(held, facts, again)
	}
}

// held is the list of what is on the tablet, for want of the published one.
func (s *Session) held(held []domain.App, facts application.Facts, again screen) screen {
	return func(ctx context.Context) screen {
		here := func(context.Context) screen { return s.held(held, facts, again) }
		scene := Scene{
			Screen: screenApps, Title: "The list of apps could not be fetched",
			Lead: "This computer needs the internet to add or update apps. " +
				"You can still remove apps, start AppLoad and look after the tablet.",
			List: &List{},
		}
		s.preparedRow(scene.List, facts)
		ways := []way{{action("tablet", "Tablet"), s.tablet}, {goAhead("again", "Try again"), again}}
		scene.Actions = []Action{ways[0].Action, ways[1].Action}
		ways = append(ways, way{action("ready", ""), s.readied(facts, s.apps)})
		for _, app := range held {
			// Without the catalogue nothing can be put back, so it stands as one that is newer.
			r := domain.Row{App: app, Have: app.Version, State: domain.NewerOnTablet}
			row := appRow(r)
			row.State = []string{app.Version}
			scene.List.Rows = append(scene.List.Rows, row)
			ways = append(ways, way{*row.More, s.oneApp(r, here)})
		}
		return s.follow(ctx, scene, nil, ways...)
	}
}

// oneApp shows an app that is on the tablet.
func (s *Session) oneApp(r domain.Row, back screen) screen {
	return func(ctx context.Context) screen {
		scene := Scene{Screen: screenPlain, Title: r.App.Name + " " + r.Have, Icon: r.App.Icon}
		if r.App.Line != "" {
			scene.Lead = r.App.Line + "."
		}
		ways := []way{{action("back", "Back"), back}, {risky("remove", "Remove"), s.remove(r, back)}}
		words := []string{"*Remove* takes the app off the tablet. It asks first."}
		if r.State != domain.NewerOnTablet {
			if r.State == domain.UpdateReady {
				scene.Lead += " Version " + r.App.Version + " is ready."
			}
			words = append([]string{"*Repair* installs the app again and leaves your notes alone."}, words...)
			ways = append(ways, way{goAhead("repair", "Repair"), s.install([]domain.App{r.App}, application.Settings{})})
		}
		scene.Boxes = []Box{{Lines: words}}
		return s.offer(ctx, scene, ways...)
	}
}

// remove asks before an app goes (FR-083).
func (s *Session) remove(r domain.Row, back screen) screen {
	return func(ctx context.Context) screen {
		notes := false
		scene := func() Scene {
			return Scene{
				Screen: screenPlain, Title: "Remove " + r.App.Name + "?",
				Lead:    "The app goes. Your notes and settings stay on the tablet, so they are there if you install it again.",
				Tick:    &Tick{Name: "notes", On: notes, Label: "Delete my notes and settings for " + r.App.Name + " as well"},
				Actions: []Action{action("cancel", "Cancel"), risky("remove", "Remove "+r.App.Name)},
			}
		}
		yes := func(context.Context) screen {
			if notes {
				return s.removeNotes(r, back)
			}
			return s.removing(r.App, application.Removal{})
		}
		return s.follow(ctx, scene(), func(_ string, on bool) Scene { notes = on; return scene() },
			way{action("cancel", ""), s.oneApp(r, back)}, way{action("remove", ""), yes})
	}
}

// removeNotes is the second question, which names what is lost (FR-084).
func (s *Session) removeNotes(r domain.Row, back screen) screen {
	return func(ctx context.Context) screen {
		return s.offer(ctx, Scene{
			Screen: screenPlain, Title: "Delete your " + r.App.Name + " notes?",
			Boxes: []Box{{Warn: true, Words: "This deletes your handwritten notes, your bookmarks, your settings and " +
				"everything else you have kept in " + r.App.Name + ". *It cannot be undone.*"}},
		}, way{action("cancel", "Cancel"), back},
			way{risky("delete", "Delete them"), s.removing(r.App, application.Removal{Notes: true, NotesAgain: true})},
			way{goAhead("keep", "Keep my notes"), s.removing(r.App, application.Removal{})})
	}
}

func (s *Session) removing(app domain.App, agreed application.Removal) screen {
	return func(ctx context.Context) screen {
		s.work(Scene{Title: "Removing " + app.Name, Progress: &Progress{Status: "Taking it off the tablet"}}, nil)
		verdict, err := s.Installer.Remove(ctx, s.link, app, agreed, &watcher{session: s, ctx: ctx})
		if err != nil {
			return s.trouble(err, s.apps)
		}
		return s.ended(ctx, verdict, s.quit(), way{goAhead("apps", "Back to the apps"), s.apps})
	}
}
