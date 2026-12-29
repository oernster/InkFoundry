// Package window is the conversation InkFoundry has with its user: which screen comes next, what
// it says and what each button leads to. It draws nothing. The page is handed one Scene at a time
// and says which button was pressed, so every path of a visit runs in a test with no window.
package window

// Scene is one screen, whole: everything the page needs to draw it. A part that is absent is not
// on that screen. In its texts, words between asterisks are the tablet's own.
type Scene struct {
	// Serial rises with every change, so the page can drop one that arrives late.
	Serial int `json:"serial"`
	// Page stays the same while one screen only changes what it shows, as does work that follows
	// on other work.
	Page int `json:"page"`
	// Screen names the layout.
	Screen string `json:"screen"`
	Title  string `json:"title"`
	Lead   string `json:"lead"`
	// Note stands at the foot, beside the buttons.
	Note    string   `json:"note"`
	Actions []Action `json:"actions"`
	// Wait says why the window stays open, once the user tried to close it when it must not (FR-113).
	Wait string `json:"wait"`
	// Setup is true in the setup program, whose header offers the licence and no more.
	Setup bool `json:"setup"`

	Guide   *Guide   `json:"guide,omitempty"`
	Choices []Box    `json:"choices,omitempty"`
	Steps   []string `json:"steps,omitempty"`
	Drawing string   `json:"drawing,omitempty"`
	Field   *Field   `json:"field,omitempty"`
	Boxes   []Box    `json:"boxes,omitempty"`
	Change  *Change  `json:"change,omitempty"`
	List    *List    `json:"list,omitempty"`
	Tick    *Tick    `json:"tick,omitempty"`
	// Options are boxes of which one is chosen; Ticks are boxes of which any may be.
	Options  []Tick    `json:"options,omitempty"`
	Ticks    []Tick    `json:"ticks,omitempty"`
	Progress *Progress `json:"progress,omitempty"`
	Verdict  *Verdict  `json:"verdict,omitempty"`
	Facts    []Fact    `json:"facts,omitempty"`
	Icon     string    `json:"icon,omitempty"`
	// Update stands in the header of every screen.
	Update Update `json:"update"`
}

// Update is how InkFoundry and the apps on the tablet stand to the published ones (FR-116).
type Update struct {
	Running string `json:"running"`
	// State is one of the update states; Words says it, empty before the first look.
	State string `json:"state"`
	Words string `json:"words"`
	// Apps says how the apps stand, empty until that can be told.
	Apps string `json:"apps"`
	// Check is the button that looks again and Renew the one that updates InkFoundry; each is
	// empty while it cannot be asked for.
	Check string `json:"check"`
	Renew string `json:"renew"`
}

// Action is a button. The page hands its key back when it is pressed.
type Action struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	// Kind is primary, danger or empty.
	Kind string `json:"kind"`
}

// Guide is where a page of the guide to developer mode stands.
type Guide struct {
	Step int `json:"step"`
	Of   int `json:"of"`
}

// Field is a place to type in.
type Field struct {
	Label string `json:"label"`
	// Value is what was typed before; never a password.
	Value string `json:"value"`
	// Secret is true of the password: the page neither keeps it nor lets it be suggested.
	Secret bool `json:"secret"`
	// Send is the button that hands over what was typed, as Enter does.
	Send Action `json:"send"`
	// Hint says what may be typed; Problem says what was wrong with the last try.
	Hint    string `json:"hint"`
	Problem string `json:"problem"`
}

// Box is a framed part of a screen, with a button of its own when Action is there.
type Box struct {
	Title  string   `json:"title"`
	Words  string   `json:"words"`
	Lines  []string `json:"lines,omitempty"`
	Action *Action  `json:"action,omitempty"`
	// Big is true of the one thing to read on the screen, such as an address.
	Big  bool `json:"big"`
	Warn bool `json:"warn"`
}

// Change is one version giving way to another.
type Change struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Tick is a box to tick.
type Tick struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	On    bool   `json:"on"`
	// Warning, when there, is said in a red frame round the box.
	Warning string `json:"warning"`
}

// List is the list of apps.
type List struct {
	Rows []Row `json:"rows,omitempty"`
	// News is what a check brought, said beside the title.
	News string `json:"news"`
	// Prepared is what the row of the tablet's preparation says.
	Prepared string `json:"prepared"`
	// Ready is there when AppLoad needs starting (FR-050) or preparing.
	Ready *Action `json:"ready,omitempty"`
}

// Row is one app.
type Row struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Line string `json:"line"`
	Icon string `json:"icon"`
	// State is what stands at the right. Standing gives the row its colour, which never says
	// anything that State does not say in words.
	State    []string `json:"state,omitempty"`
	Standing string   `json:"standing"`
	On       bool     `json:"on"`
	// More is there for an app on the tablet.
	More *Action `json:"more,omitempty"`
}

// How an app stands on the tablet, as the page colours it.
const (
	standsAbsent    = "absent"
	standsInstalled = "installed"
	standsUpdate    = "update"
)

// Progress is work under way.
type Progress struct {
	Percent int `json:"percent"`
	// Measured says that Percent is known from the start to the end, so the bar goes one way. Without
	// it the bar only shows that something goes on.
	Measured bool    `json:"measured"`
	Status   string  `json:"status"`
	Stages   []Stage `json:"stages,omitempty"`
}

// Stage is one line of the work: done, now, bad or still to come (empty).
type Stage struct {
	Words string `json:"words"`
	State string `json:"state"`
}

// Verdict is how something ended.
type Verdict struct {
	Good    bool     `json:"good"`
	Results []Result `json:"results,omitempty"`
	// Log is the file that tells more; empty when there is nothing more to tell.
	Log string `json:"log"`
}

// Result is one line of a verdict.
type Result struct {
	Name  string `json:"name"`
	Words string `json:"words"`
	OK    bool   `json:"ok"`
}

// Fact is one line about the tablet.
type Fact struct {
	Name   string  `json:"name"`
	Value  string  `json:"value"`
	Action *Action `json:"action,omitempty"`
}

// The layouts.
const (
	screenOpening  = "opening"
	screenWelcome  = "welcome"
	screenGuide    = "guide"
	screenPassword = "password"
	screenPlain    = "plain"
	screenApps     = "apps"
	screenPlace    = "place"
	screenProgress = "progress"
	screenVerdict  = "verdict"
	screenTablet   = "tablet"
)

const (
	primary = "primary"
	danger  = "danger"
)

// The states of a stage.
const (
	stageDone = "done"
	stageNow  = "now"
	stageBad  = "bad"
)

func action(key, label string) Action  { return Action{Key: key, Label: label} }
func goAhead(key, label string) Action { return Action{Key: key, Label: label, Kind: primary} }
func risky(key, label string) Action   { return Action{Key: key, Label: label, Kind: danger} }
