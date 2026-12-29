package window

import (
	"context"
	"fmt"
	"runtime/debug"
	"sync"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// Parts is everything a session works with.
type Parts struct {
	Finder    application.Finder
	Preparer  application.Preparer
	Installer application.Installer
	Renewer   application.Renewer
	Catalogue application.CatalogueSource
	Places    application.Places
	Log       application.Log
	// LogFile is where the log is; empty when none is written.
	LogFile string
	// Version is the InkFoundry that is running.
	Version string
	// ByHand says how the user puts a newer InkFoundry in place; empty where InkFoundry does it itself.
	ByHand string
	// Fault is what already went wrong before the window opened; nil when nothing did.
	Fault error
	// Idle waits as long as a tablet may be held awake with nobody doing anything.
	Idle func(ctx context.Context) error
	// Slow waits as long as the tablet may take to answer before the page says that it does.
	Slow func(ctx context.Context) error
	// Show hands a scene to the page, Open opens an address in the browser and Quit ends the
	// program.
	Show func(Scene)
	Open func(address string) error
	Quit func()
}

// queue is how many ticks may wait to be read. More only make the page wait.
const queue = 64

// Session is one visit. Run holds the conversation on one goroutine, which alone uses the tablet;
// the page's calls only hand it what was pressed.
type Session struct {
	Parts
	link *application.Link
	// catalogue is the published one, once it has been fetched.
	catalogue *domain.Catalogue
	// toldNewer is true once a newer InkFoundry was offered or a check has said it in the header.
	toldNewer bool

	choices chan choice

	mu    sync.Mutex
	scene Scene
	// live is true while the scene shown takes a button; now holds what a button does at once,
	// while work goes on.
	live bool
	now  map[string]func()
	// touched counts what the user did.
	touched int
	header
	manner
}

// manner is in what the two programs that hold a conversation differ.
type manner struct {
	// first is the screen a visit begins with, also after a fault.
	first screen
	// keptOpen is said when the window must stay open for a while.
	keptOpen string
	// setup is true in the setup program.
	setup bool
}

// choice is what the user did on a page.
type choice struct {
	page int
	key  string
	// text is what was typed; name and on are of a box that was ticked.
	text string
	name string
	on   bool
}

// ticked is the key of a choice that is a box, not a button.
const ticked = "ticked"

// NewSession is a visit that has not begun.
func NewSession(p Parts) *Session {
	update := Update{Running: p.Version, State: updateNone, Check: checkWords}
	s := &Session{Parts: p, choices: make(chan choice, queue), header: header{update: update},
		scene: Scene{Screen: screenOpening, Actions: []Action{}, Update: update}}
	s.manner = manner{first: s.opening, keptOpen: "The tablet's screen is being changed. InkFoundry can close when that is done."}
	return s
}

// screen shows itself, waits for its end and gives the one that follows; nil ends the program.
type screen func(ctx context.Context) screen

// Run holds the conversation until it ends or ctx does. A fault in InkFoundry itself is said on a
// screen of its own, from where the visit can begin again.
func (s *Session) Run(ctx context.Context) {
	defer s.drop()
	next := s.first
	if s.Fault != nil {
		next = s.cannotStart
	}
	for next != nil && ctx.Err() == nil {
		next = s.guarded(ctx, next)
	}
	if ctx.Err() == nil {
		s.Quit()
	}
}

func (s *Session) guarded(ctx context.Context, run screen) (next screen) {
	defer func() {
		if fault := recover(); fault != nil {
			s.Log.Line(fmt.Sprintf("a fault in InkFoundry: %v\n%s", fault, debug.Stack()))
			next = s.broken
		}
	}()
	return run(ctx)
}

// cannotStart carries a failure from before the window into it: nobody would see it elsewhere.
func (s *Session) cannotStart(ctx context.Context) screen {
	return s.ended(ctx, application.Problem(s.Fault), s.quit())
}

func (s *Session) broken(ctx context.Context) screen {
	s.drop()
	return s.ended(ctx, application.Verdict{
		Title: "Something went wrong inside InkFoundry", ShowLog: true,
		Lead: "It is a fault of InkFoundry itself, not of anything you did. You can begin again.",
	}, s.quit(), way{goAhead("again", "Begin again"), s.first})
}

// drop ends the connection, which lets the tablet sleep.
func (s *Session) drop() {
	if s.link != nil {
		s.link.Close()
		s.link = nil
		s.unknow()
	}
}

// Scene is what the page should be showing.
func (s *Session) Scene() Scene {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scene
}

// Choose is a button pressed on a page. One of a page that has gone is passed over, as is a second
// press.
func (s *Session) Choose(page int, key, text string) {
	s.mu.Lock()
	if page != s.scene.Page {
		s.mu.Unlock()
		return
	}
	s.touched++
	if do := s.now[key]; do != nil {
		delete(s.now, key)
		s.mu.Unlock()
		do()
		return
	}
	if !s.live {
		s.mu.Unlock()
		return
	}
	s.live = false
	s.mu.Unlock()
	s.choices <- choice{page: page, key: key, text: text}
}

// Tick is a box ticked or cleared on a page.
func (s *Session) Tick(page int, name string, on bool) {
	s.mu.Lock()
	taken := s.live && page == s.scene.Page
	s.touched++
	s.mu.Unlock()
	if taken {
		s.choices <- choice{page: page, key: ticked, name: name, on: on}
	}
}

// MayClose tells whether the window may close now. When it may not, the page says why (FR-113).
func (s *Session) MayClose() bool {
	if s.Preparer.Work.MayClose() {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scene.Wait = s.keptOpen
	s.hand()
	return false
}

// hand gives the scene to the page; s.mu is held, so scenes leave in the order they were made.
func (s *Session) hand() {
	s.scene.Serial++
	s.scene.Update = s.heading()
	s.Show(s.scene)
}

// turnTo shows a new page.
func (s *Session) turnTo(scene Scene, now map[string]func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	scene.Page, scene.Serial = s.scene.Page+1, s.scene.Serial
	s.set(scene, now)
}

// set puts a scene in place of the one shown; s.mu is held.
func (s *Session) set(scene Scene, now map[string]func()) {
	if scene.Actions == nil {
		scene.Actions = []Action{}
	}
	scene.Setup = s.setup
	s.scene, s.now = scene, now
	s.live = now == nil
	s.hand()
}

// work shows the progress of something under way. A button there acts at once, by now. Work that
// follows on other work stays on its page, so one bar runs through all of it (FR-135).
func (s *Session) work(scene Scene, now map[string]func()) {
	scene.Screen = screenProgress
	if now == nil {
		now = map[string]func(){}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	scene.Page, scene.Serial = s.scene.Page, s.scene.Serial
	if !s.goesOn(scene.Progress) {
		scene.Page++
	}
	s.set(scene, now)
}

// goesOn tells whether work carries on the bar that is shown; s.mu is held. A bar that measured
// something cannot turn into one that does not: that work was broken off.
func (s *Session) goesOn(next *Progress) bool {
	return s.scene.Screen == screenProgress && (next.Measured || !s.scene.Progress.Measured)
}

// working is work that offers nothing and has no stages to show. In the middle of other work the
// title stays, so that only the words under the bar change.
func (s *Session) working(title, status string) {
	next := &Progress{Status: status}
	s.mu.Lock()
	if s.goesOn(next) && s.scene.Title != slowTitle {
		title = s.scene.Title
	}
	s.mu.Unlock()
	s.work(Scene{Title: title, Progress: next}, nil)
}

// amend changes what the page shows without turning it.
func (s *Session) amend(change func(*Scene)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change(&s.scene)
	s.hand()
}

// ask turns to a page and waits for a button. Boxes go to tick, which gives the page as it is with
// that box changed; a page without boxes passes nil.
func (s *Session) ask(ctx context.Context, scene Scene, tick func(name string, on bool) Scene) (key, text string) {
	s.turnTo(scene, nil)
	if s.outdated() {
		return relisting, ""
	}
	resting := s.rest(ctx)
	defer resting.stop()
	for {
		select {
		case <-ctx.Done():
			return "", ""
		case <-resting.over:
			return rested, ""
		case c := <-s.choices:
			switch {
			case c.page != s.Scene().Page:
			case c.key != ticked:
				return c.key, c.text
			case tick != nil:
				again := tick(c.name, c.on)
				s.mu.Lock()
				again.Page, again.Serial = s.scene.Page, s.scene.Serial
				live := s.live
				s.set(again, nil)
				// A button pressed meanwhile is on its way: no second one is taken.
				s.live = live
				s.mu.Unlock()
			}
		}
	}
}

// way is a button with the screen it leads to.
type way struct {
	Action
	to screen
}

// offer turns to a page whose buttons each lead somewhere.
func (s *Session) offer(ctx context.Context, scene Scene, ways ...way) screen {
	for _, w := range ways {
		scene.Actions = append(scene.Actions, w.Action)
	}
	return s.follow(ctx, scene, nil, ways...)
}

// follow is offer for a page whose buttons stand elsewhere than at its foot.
func (s *Session) follow(ctx context.Context, scene Scene, tick func(string, bool) Scene, ways ...way) screen {
	key, _ := s.ask(ctx, scene, tick)
	if key == renewing {
		// Whatever comes of it, the page is come back to as it was left.
		shown := s.Scene()
		return s.renewed(func(ctx context.Context) screen { return s.follow(ctx, shown, tick, ways...) })
	}
	for _, w := range ways {
		if w.Key == key {
			return w.to
		}
	}
	return s.left(key)
}

// left is where a page leads that no button ended: nobody was there or the program is closing.
func (s *Session) left(key string) screen {
	switch key {
	case rested:
		return s.asleep
	case renewing:
		return s.renewed(s.opening)
	case "":
		return nil
	}
	panic("no way leads on from " + key)
}

// ended is the screen every operation ends in (FR-111).
func (s *Session) ended(ctx context.Context, v application.Verdict, ways ...way) screen {
	shown := &Verdict{Good: v.Good}
	for _, r := range v.Results {
		shown.Results = append(shown.Results, Result{Name: r.Name, Words: r.Words, OK: r.OK})
	}
	if v.ShowLog {
		shown.Log = s.LogFile
	}
	s.Log.Line("told the user: " + v.Title)
	return s.offer(ctx, Scene{Screen: screenVerdict, Title: v.Title, Lead: v.Lead, Verdict: shown}, ways...)
}

// quit is the way out of the program.
func (s *Session) quit() way { return way{action("close", "Close"), nil} }
