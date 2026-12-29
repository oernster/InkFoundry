package window

import (
	"context"
	"errors"
	"strings"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file is the setup program's conversation. It uses the same session and the same page as
// InkFoundry's own; only its screens are here.

// SetupParts is everything a visit to setup works with.
type SetupParts struct {
	Setup application.Setup
	// LogFile is where the log is; empty when none is written.
	LogFile string
	// Data is the folder of what InkFoundry knows, which an uninstall leaves unless told otherwise.
	Data string
	// Newest is the web page that offers the newest setup.
	Newest string
	// Fault is what already went wrong before the window opened; nil when nothing did.
	Fault error
	Show  func(Scene)
	Open  func(address string) error
	Quit  func()
}

// setupVisit is one run of setup. now is this computer as it was last read, with the shortcuts
// as the boxes stand.
type setupVisit struct {
	*Session
	SetupParts
	now application.Present
}

// The names of the boxes.
const (
	startMenuBox = "startmenu"
	desktopBox   = "desktop"
	forgetBox    = "forget"
)

// NewSetup is a visit to setup that has not begun.
func NewSetup(p SetupParts) *Session {
	s := &Session{
		Parts: Parts{Log: p.Setup.Log, LogFile: p.LogFile, Fault: p.Fault, Show: p.Show, Open: p.Open, Quit: p.Quit,
			Preparer: application.Preparer{Work: &application.Work{}}},
		choices: make(chan choice, queue),
		scene:   Scene{Screen: screenOpening, Actions: []Action{}, Setup: true},
	}
	v := &setupVisit{Session: s, SetupParts: p}
	s.manner = manner{first: v.begin, keptOpen: "InkFoundry's files are being changed. Setup can close when that is done.", setup: true}
	return s
}

// begin reads the computer once and goes where that leads (FR-121).
func (v *setupVisit) begin(context.Context) screen {
	now, route, err := v.Setup.Look()
	if err != nil {
		return v.trouble(err, v.begin)
	}
	v.now = now
	switch route {
	case domain.SetupInstall:
		// The start menu is where a program is looked for, so a first install offers it ticked.
		v.now.StartMenu = true
		return v.offering(Scene{
			Title: "Install InkFoundry",
			Lead:  "Version " + v.Setup.Version + ", for your Windows account only, so no administrator is needed.",
			Boxes: v.where("It goes in"),
		}, goAhead("go", "Install"))
	case domain.SetupUpdate:
		return v.offering(Scene{
			Title: "Update InkFoundry", Lead: "It keeps your tablet and its key.",
			Change: &Change{From: now.Version, To: v.Setup.Version},
		}, goAhead("go", "Update"))
	case domain.SetupGoBack:
		return v.offering(Scene{
			Title:  "Go back to an older InkFoundry",
			Lead:   "The one on this computer is newer than the one in this setup. Going back keeps your tablet and its key.",
			Change: &Change{From: now.Version, To: v.Setup.Version},
		}, goAhead("go", "Go back"))
	case domain.SetupRemove:
		return v.uninstall(false)
	}
	return v.manage(route == domain.SetupOutrun)
}

// where names the folder, after a few words that lead to it.
func (v *setupVisit) where(words string) []Box { return []Box{{Title: words, Words: v.now.Folder}} }

// boxes are the shortcuts, as they stand.
func (v *setupVisit) boxes() []Tick {
	return []Tick{
		{Name: startMenuBox, Label: "In the Start menu", On: v.now.StartMenu},
		{Name: desktopBox, Label: "On the desktop", On: v.now.Desktop},
	}
}

func (v *setupVisit) ticked(name string, on bool) {
	switch name {
	case startMenuBox:
		v.now.StartMenu = on
	case desktopBox:
		v.now.Desktop = on
	}
}

// offering is a page that puts a version on this computer once its button is pressed.
func (v *setupVisit) offering(scene Scene, onward Action) screen {
	scene.Screen = screenPlain
	return func(ctx context.Context) screen {
		ways := []way{v.quit()}
		if v.now.Version != "" {
			ways = append(ways, v.wayOut())
		}
		ways = append(ways, way{onward, v.closed(v.offering(scene, onward), v.install)})
		return v.choosing(ctx, scene, func(name string, on bool) string {
			v.ticked(name, on)
			return ""
		}, ways...)
	}
}

// choosing is a page with the shortcuts' boxes; each tick goes to do, which gives what the page
// then says at its foot.
func (v *setupVisit) choosing(ctx context.Context, scene Scene, do func(string, bool) string, ways ...way) screen {
	for _, w := range ways {
		scene.Actions = append(scene.Actions, w.Action)
	}
	scene.Ticks = v.boxes()
	return v.follow(ctx, scene, func(name string, on bool) Scene {
		scene.Note = do(name, on)
		scene.Ticks = v.boxes()
		return scene
	}, ways...)
}

func (v *setupVisit) wayOut() way { return way{action("remove", "Uninstall…"), v.uninstall(false)} }

// manage is for an InkFoundry that needs nothing (FR-123). A box there acts at once. outrun is
// true when InkFoundry has updated itself past this copy of setup (FR-124).
func (v *setupVisit) manage(outrun bool) screen {
	return func(ctx context.Context) screen {
		scene := Scene{
			Screen: screenPlain, Title: "InkFoundry is installed", Boxes: v.where("It is in"),
			Lead: "Version " + v.now.Version + ". Repair puts its files back as they were and keeps your tablet and its key.",
		}
		last := way{goAhead("go", "Repair"), v.closed(v.manage(outrun), v.install)}
		if outrun {
			scene.Lead = "InkFoundry has updated itself to version " + v.now.Version + ". This setup still has " + v.Setup.Version +
				". To repair it, download the newest setup."
			last = way{goAhead("newest", "Open the download page"), v.newest}
		}
		return v.choosing(ctx, scene, v.applied, v.quit(), v.wayOut(), last)
	}
}

// applied changes a shortcut at once. One that could not be changed has its box put back.
func (v *setupVisit) applied(name string, on bool) string {
	v.ticked(name, on)
	if err := v.Setup.Computer.SetExtras(v.now.Extras); err != nil {
		v.Setup.Log.Line("a shortcut was not changed: " + err.Error())
		v.ticked(name, !on)
		return "That shortcut could not be changed."
	}
	return ""
}

func (v *setupVisit) newest(context.Context) screen {
	if err := v.SetupParts.Open(v.Newest); err != nil {
		return v.trouble(err, v.begin)
	}
	return v.begin
}

// closed goes on once no InkFoundry is open (FR-125): it is asked to close, never ended, since it
// may be in the middle of changing a tablet.
func (v *setupVisit) closed(back, onward screen) screen {
	return func(ctx context.Context) screen {
		open, err := v.Setup.Computer.Running()
		if err != nil {
			return v.trouble(err, v.begin)
		}
		if !open {
			return onward
		}
		return v.offer(ctx, Scene{
			Screen: screenPlain, Title: "InkFoundry is open", Lead: "It has to close first, which setup can ask it to do.",
		}, way{action("back", "Back"), back}, way{goAhead("close", "Close it and go on"), v.closing(back, onward)})
	}
}

func (v *setupVisit) closing(back, onward screen) screen {
	return func(ctx context.Context) screen {
		// The bar of the work that follows starts here, so it does not begin twice.
		v.work(Scene{Title: "Closing InkFoundry", Progress: &Progress{Status: "Waiting for it to close", Measured: true}}, nil)
		err := v.Setup.Computer.AskToClose(ctx)
		switch {
		case errors.Is(err, application.ErrStaysOpen):
			return v.offer(ctx, Scene{
				Screen: screenPlain, Title: "InkFoundry has not closed",
				Lead: "It may be working on the tablet, which must not be cut short. Look at its window, let it finish, then try again.",
			}, way{action("back", "Back"), back}, way{goAhead("again", "Try again"), v.closed(back, onward)})
		case err != nil:
			return v.trouble(err, v.begin)
		}
		return onward
	}
}

// change does work that must not be cut short, on a screen of its own (FR-110).
func (v *setupVisit) change(title string, do func(application.Told) error) error {
	defer v.Preparer.Work.Changing()()
	v.work(Scene{Title: title, Progress: &Progress{Status: "Starting", Measured: true}}, nil)
	return do(func(percent int, words string) {
		v.amend(func(now *Scene) { now.Progress = &Progress{Percent: percent, Measured: true, Status: words} })
	})
}

func (v *setupVisit) install(ctx context.Context) screen {
	err := v.change("Installing InkFoundry", func(told application.Told) error { return v.Setup.Install(v.now.Extras, told) })
	lead := v.found()
	switch {
	case errors.Is(err, application.ErrNoShortcuts):
		lead = "Its shortcuts could not be set. It is in " + v.now.Folder + "."
	case err != nil:
		return v.trouble(err, v.begin)
	case v.now.Version == "":
		lead += " A copy of InkFoundry.exe that you downloaded before is no longer needed: you can delete it."
	}
	return v.ended(ctx, application.Verdict{Good: true, Title: "InkFoundry " + v.Setup.Version + " is installed", Lead: lead},
		v.quit(), way{goAhead("open", "Open InkFoundry"), v.opened})
}

// found says where InkFoundry can be opened from.
func (v *setupVisit) found() string {
	var places []string
	if v.now.StartMenu {
		places = append(places, "in the Start menu")
	}
	if v.now.Desktop {
		places = append(places, "on the desktop")
	}
	if places == nil {
		return "You find it in " + v.now.Folder + "."
	}
	return "You find it " + strings.Join(places, " and ") + "."
}

// opened starts InkFoundry; setup ends once its window is there. The page stays: InkFoundry shows
// a bar of its own as it opens, so one here would make two (FR-135).
func (v *setupVisit) opened(ctx context.Context) screen {
	v.amend(func(now *Scene) { now.Actions, now.Note = []Action{}, "InkFoundry is opening" })
	if err := v.Setup.Computer.Open(ctx); err != nil {
		return v.trouble(err, v.begin)
	}
	return nil
}

// uninstall asks before it removes anything (FR-126).
func (v *setupVisit) uninstall(forget bool) screen {
	return func(ctx context.Context) screen {
		back, onward := way{action("back", "Back"), v.begin}, risky("uninstall", "Uninstall")
		if v.Setup.Removal {
			back = v.quit()
		}
		scene := func() Scene {
			return Scene{
				Screen: screenPlain, Title: "Uninstall InkFoundry?",
				Lead: "It removes the program and its shortcuts from this computer. The apps on your tablet stay as they are.",
				Boxes: []Box{{
					Title: "What it knows of your tablet stays, unless you tick the box",
					Words: "The tablet itself goes on accepting this computer. To end that too, open InkFoundry first, press Tablet, then Forget.",
				}},
				Ticks:   []Tick{{Name: forgetBox, Label: "Also delete this computer's key, the tablets it knows and the log", On: forget}},
				Actions: []Action{back.Action, onward},
			}
		}
		// What is done follows the box as it was when the button was pressed.
		return v.follow(ctx, scene(), func(_ string, on bool) Scene {
			forget = on
			return scene()
		}, back, way{onward, func(ctx context.Context) screen {
			return v.closed(v.uninstall(forget), v.remove(forget))(ctx)
		}})
	}
}

func (v *setupVisit) remove(forget bool) screen {
	return func(ctx context.Context) screen {
		err := v.change("Uninstalling InkFoundry", func(told application.Told) error { return v.Setup.Remove(forget, told) })
		if err != nil {
			return v.trouble(err, v.begin)
		}
		lead := "The key and the tablets it knows are still in " + v.Data + ", for another time."
		if forget {
			lead = "Its key, the tablets it knew and its log are deleted as well."
		}
		return v.ended(ctx, application.Verdict{Good: true, Title: "InkFoundry is uninstalled", Lead: lead}, v.quit())
	}
}
