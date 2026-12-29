package window

import (
	"context"
	"errors"
	"fmt"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file is the list of apps and the screens of one app.

// EveryApp is the name that ticks or clears all the boxes of the list at once (FR-063).
const EveryApp = ""

// apps reads the tablet and shows the list (FR-060).
func (s *Session) apps(context.Context) screen { return s.list("", domain.Selection{}) }

// list is that screen with what a check brought (if there was one) and with the boxes as they were before.
func (s *Session) list(news string, before domain.Selection) screen {
	return func(ctx context.Context) screen {
		catalogue, instead := s.published(ctx, s.list(news, before))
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
		return s.choose(selection.Keeping(before), facts, news)
	}
}

func (s *Session) choose(selection domain.Selection, facts application.Facts, news string) screen {
	return func(ctx context.Context) screen {
		s.tell(selection)
		// The boxes as they stand when it is come back to.
		here := func(context.Context) screen { return s.choose(selection, facts, news) }
		title := chooseTitle(selection)
		ways := []way{{action("tablet", "Tablet"), s.tablet}, {action(relisting, ""), s.relisted(&selection)}}
		scene := func() Scene {
			shown := Scene{
				Screen: screenApps, Title: title, Note: totalsNote(selection, facts.Free, "Tick an app to install or remove it"),
				Actions: []Action{ways[0].Action},
			}
			shown.Actions = append(shown.Actions, removeTicked(selection)...)
			if len(selection.ToInstall()) > 0 {
				shown.Actions = append(shown.Actions, goAhead("install", installWords(selection)))
			}
			shown.List = &List{News: news}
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
		// Which apps are meant is read when the button is pressed, not when the page was made.
		install := func(ctx context.Context) screen { return s.install(selection.ToInstall(), application.Settings{}) }
		ways = append(ways, way{action("install", ""), install}, way{action("ready", ""), s.readied(facts, s.apps)},
			s.removal(&selection, here))
		return s.follow(ctx, scene(), func(name string, on bool) Scene {
			selection = ticking(selection, name, on)
			return scene()
		}, ways...)
	}
}

// installWords names what the button does: Update, with what, when nothing else is ticked (FR-080).
func installWords(selection domain.Selection) string {
	for _, r := range selection.Rows() {
		if r.Ticked && r.State == domain.NotInstalled {
			return "Install"
		}
	}
	return "Update " + named(selection.ToInstall())
}

// removeTicked is the button that removes the ticked apps the tablet holds, if there are any
// (FR-087).
func removeTicked(selection domain.Selection) []Action {
	going := selection.ToRemove()
	if len(going) == 0 {
		return nil
	}
	return []Action{risky("remove", "Remove "+named(going))}
}

// removal is where that button leads. The boxes are read when it is pressed.
func (s *Session) removal(selection *domain.Selection, here screen) way {
	return way{action("remove", ""), func(context.Context) screen { return s.remove(selection.ToRemove(), here, here) }}
}

// ticking is a selection after a box was pressed, which may be the one for all.
func ticking(selection domain.Selection, name string, on bool) domain.Selection {
	switch {
	case name != EveryApp:
		return selection.Tick(name, on)
	case on:
		return selection.All()
	}
	return selection.None()
}

func chooseTitle(selection domain.Selection) string {
	switch ready := selection.Count(domain.UpdateReady); ready {
	case 0:
		return "Choose your apps"
	case 1:
		return "1 update is ready"
	default:
		return fmt.Sprintf("%d updates are ready", ready)
	}
}

// totalsNote says what the ticked apps take (FR-065), also once they are used (FR-140). It says what that
// leaves free (FR-137), with idle for when no box is ticked.
func totalsNote(selection domain.Selection, free int64, idle string) string {
	chosen := selection.ToInstall()
	if len(chosen) == 0 {
		if going := selection.ToRemove(); len(going) > 0 {
			return count(len(going), "app") + " ticked"
		}
		return idle
	}
	download, room, used := domain.Totals(chosen)
	short := application.NoRoom{}
	if errors.As(application.Fits(free, chosen), &short) {
		return fmt.Sprintf("%s: not enough room on the tablet, %s are missing.", count(len(chosen), "app"), application.Size(short.Short()))
	}
	left := selection.Leaves(free)
	takes, then := application.Size(room), ""
	if used > room {
		takes, then = onceUsed(room, used), " after that"
	}
	note := fmt.Sprintf("%s: %s to download. The apps themselves take %s; %s stay free%s.",
		count(len(chosen), "app"), application.Size(download), takes, application.Spare(left), then)
	if application.IsLittle(left) {
		note += " That is little: an app that saves what you read needs room for anything new."
	}
	return note
}

// onceUsed words what an app takes when it is installed and what it takes for good.
func onceUsed(room, used int64) string {
	return application.Size(room) + ", " + application.Size(used) + " once used"
}

func count(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

// appRow words one app. Its size is all it takes on the tablet, as it was measured there (FR-136).
// One that is not there has only its published size, which for some is no more than the start.
func appRow(r domain.Row) Row {
	row := Row{ID: r.App.ID, Name: r.App.Name, Line: r.App.Line, Icon: r.App.Icon, On: r.Ticked, Standing: standsInstalled}
	switch r.State {
	case domain.NotInstalled:
		size := application.Size(r.App.Room)
		if r.App.FirstUse > 0 {
			size = onceUsed(r.App.Room, r.App.Room+r.App.FirstUse)
		}
		if r.App.Grows {
			size += ", grows with use"
		}
		row.State, row.Standing = []string{size, "not installed"}, standsAbsent
		return row
	case domain.UpToDate:
		row.State = []string{held(r), "up to date"}
	case domain.UpdateReady:
		row.State, row.Standing = []string{r.Have + " → " + r.App.Version, "update"}, standsUpdate
		if r.Takes.Total() > 0 {
			row.State[1] = application.Size(r.Takes.Total()) + " · update"
		}
	case domain.NewerOnTablet:
		row.State = []string{held(r), "newer than published"}
	}
	more := action("more "+r.App.ID, "More")
	row.More = &more
	return row
}

// held is the version on the tablet with what the app takes there, if that could be measured.
func held(r domain.Row) string {
	if r.Takes.Total() == 0 {
		return r.Have
	}
	return r.Have + " · " + application.Size(r.Takes.Total())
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
		apps, err := read(ctx, s, application.OnTablet)
		if err != nil {
			return s.unread(err)
		}
		takes, err := read(ctx, s, application.Footprints)
		if err != nil {
			return s.unread(err)
		}
		facts, err := read(ctx, s, application.ReadFacts)
		if err != nil {
			return s.unread(err)
		}
		versions := map[string]string{}
		for _, app := range apps {
			versions[app.ID] = app.Version
		}
		return s.unlisted(domain.Select(apps, versions).Taking(takes), facts, again)
	}
}

// unlisted is the list of what is on the tablet, for want of the published one.
func (s *Session) unlisted(selection domain.Selection, facts application.Facts, again screen) screen {
	return func(ctx context.Context) screen {
		s.tell(selection)
		// The boxes as they stand when it is come back to.
		here := func(context.Context) screen { return s.unlisted(selection, facts, again) }
		ways := []way{
			{action("tablet", "Tablet"), s.tablet}, {goAhead("again", "Try again"), again},
			{action("ready", ""), s.readied(facts, s.apps)}, s.removal(&selection, here), {action(relisting, ""), again},
		}
		scene := func() Scene {
			shown := Scene{
				Screen: screenApps, Title: "The list of apps could not be fetched",
				Lead: "This computer needs the internet to add or update apps. " +
					"You can still remove apps, start AppLoad and look after the tablet.",
				Actions: []Action{ways[0].Action}, List: &List{},
			}
			shown.Actions = append(append(shown.Actions, removeTicked(selection)...), ways[1].Action)
			s.preparedRow(shown.List, facts)
			for _, r := range selection.Rows() {
				row := appRow(r)
				row.State = []string{held(r)}
				shown.List.Rows = append(shown.List.Rows, row)
			}
			if len(shown.List.Rows) > 0 {
				shown.Note = totalsNote(selection, facts.Free, "Tick an app to remove it")
			}
			return shown
		}
		for _, r := range selection.Rows() {
			more := *appRow(r).More
			// Without the catalogue nothing can be put back, so it stands as one that is newer.
			r.State = domain.NewerOnTablet
			ways = append(ways, way{more, s.oneApp(r, here)})
		}
		return s.follow(ctx, scene(), func(name string, on bool) Scene {
			selection = ticking(selection, name, on)
			return scene()
		}, ways...)
	}
}

// oneApp shows an app that is on the tablet.
func (s *Session) oneApp(r domain.Row, back screen) screen {
	return func(ctx context.Context) screen {
		scene := Scene{Screen: screenPlain, Title: r.App.Name + " " + r.Have, Icon: r.App.Icon}
		if r.App.Line != "" {
			scene.Lead = r.App.Line + "."
		}
		ways := []way{{action("back", "Back"), back}, {risky("remove", "Remove"), s.remove([]domain.App{r.App}, s.oneApp(r, back), back)}}
		words := []string{"*Remove* takes the app off the tablet. It asks first."}
		if application.WorthClearing(r.Takes.Saved) {
			words = append(words, "*Clear what it saved* frees the room of what it keeps for itself. The app, your notes and your settings stay. It asks first.")
			ways = append(ways, way{risky("clear", "Clear what it saved"), s.clear(r.App, r.Takes.Saved, s.oneApp(r, back))})
		}
		if r.State != domain.NewerOnTablet {
			if r.State == domain.UpdateReady {
				scene.Lead += " Version " + r.App.Version + " is ready."
			}
			words = append([]string{"*Repair* installs the app again and leaves your notes alone."}, words...)
			ways = append(ways, way{goAhead("repair", "Repair"), s.install([]domain.App{r.Coming()}, application.Settings{})})
		}
		scene.Boxes = []Box{{Lines: words}}
		if r.Takes.Total() > 0 {
			takes := []string{
				"*The app itself:* " + application.Taken(r.Takes.App) + ".",
				"*What it has saved:* " + application.Taken(r.Takes.Saved) + ".",
				"*Your notes and settings:* " + application.Taken(r.Takes.Own) + ".",
			}
			if more := r.Coming().FirstUse; more > 0 {
				takes = append(takes, "*Still to come:* "+application.Size(more)+", which it writes when it first needs it.")
			}
			scene.Boxes = append(scene.Boxes, Box{Title: "What it takes on the tablet", Lines: takes})
		}
		return s.offer(ctx, scene, ways...)
	}
}
