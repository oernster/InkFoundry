package window

import (
	"context"
	"net/netip"
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

func TestALaterVisit(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("inkgem", "1.3.0")
	v.tablet.Give("curiovault", "1.1.0")
	v.tablet.Give("inkquirer", "1.1.2")
	v.tablet.Give("wildfolio", "9.0.0")
	const mb = 1_000_000
	v.tablet.Takes["curiovault"] = domain.Footprint{App: 17 * mb, Saved: 161 * mb, Own: 30_000}
	v.tablet.Takes["wildfolio"] = domain.Footprint{}
	v.begin().see("2 updates are ready").keep("appsreturn").says("1.3.0 → 1.3.1", "up to date", "newer than published")
	for id, state := range map[string]string{
		"inkboard": "absent: 11 MB, not installed", "inkgem": "update: 1.3.0 → 1.3.1, 24 MB · update",
		"curiovault": "update: 1.1.0 → 1.1.1, 179 MB · update",
		"inkquirer":  "installed: 1.1.2 · 24 MB, up to date", "wildfolio": "installed: 9.0.0, newer than published",
	} {
		same(t, "what the row says of "+id, v.row(id).Standing+": "+strings.Join(v.row(id).State, ", "), state)
	}
	same(t, "an app with an update is ticked", v.row("inkgem").On, true)
	same(t, "any other is clear", v.row("inkboard").On || v.row("inkquirer").On || v.row("wildfolio").On, false)
	v.offers("Tablet", "Remove 2 apps", "Update 2 apps").tick("inkboard", true).offers("Tablet", "Remove 2 apps", "Install").tick(EveryApp, false).says("Tick an app to install or remove it").offers("Tablet")
	v.tick("wildfolio", true).says("1 app ticked").offers("Tablet", "Remove WildFolio")
	v.tick(EveryApp, false).tick("curiovault", true).more("inkgem").see("InkGem 1.3.0").keep("oneapp").offers("Back", "Remove", "Clear what it saved", "Repair").press("Back")
	v.see("2 updates are ready").more("curiovault").see("CurioVault 1.1.0").keep("oneappgrown")
	v.says("*The app itself:* 17 MB.", "*What it has fetched and saved:* 161 MB.", "*Your notes and settings:* less than 1 MB.").press("Back").see("2 updates are ready")
	same(t, "the boxes are as they were left", v.row("curiovault").On && !v.row("inkgem").On, true)
	v.press("Update CurioVault").see("Your apps are on the tablet")
	same(t, "the app updated", v.tablet.Version("curiovault"), "1.1.1")
	same(t, "the app left out", v.tablet.Version("inkgem"), "1.3.0")
	v.press("Back to the apps").see("1 update is ready").more("wildfolio").see("WildFolio 9.0.0").offers("Back", "Remove")
	v.press("Back").see("1 update is ready").more("inkquirer").see("The Inkquirer 1.1.2").press("Repair").see("Your apps are on the tablet").says("1.1.2 installed again")
}

func TestRemovingAnApp(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("inkgem", "1.3.1")
	v.begin().see("Choose your apps").more("inkgem").see("InkGem 1.3.1").press("Remove")
	v.see("Remove InkGem?").keep("remove").press("Cancel").see("InkGem 1.3.1").press("Remove")
	v.see("Remove InkGem?").tick("notes", true).press("Remove InkGem")
	v.see("Delete your InkGem notes?").keep("removenotes").press("Cancel").see("Choose your apps").more("inkgem").see("InkGem 1.3.1").press("Remove")
	v.see("Remove InkGem?").tick("notes", true).press("Remove InkGem").see("Delete your InkGem notes?").press("Keep my notes")
	v.see("InkGem was removed").keep("removed").press("Back to the apps").see("Choose your apps")
	same(t, "the note", v.tablet.Notes["inkgem"], "a note in inkgem")

	v.tablet.Give("curiovault", "1.1.1")
	v.press("Tablet").see("Your tablet").press("Back to the apps").see("Choose your apps").more("curiovault").see("CurioVault 1.1.1").press("Remove")
	v.see("Remove CurioVault?").tick("notes", true).press("Remove CurioVault").see("Delete your CurioVault notes?").press("Delete them")
	v.see("CurioVault was removed")
	same(t, "the note deleted", v.tablet.Notes["curiovault"], "")
}

func TestAnAppThatIsOpen(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("inkgem", "1.3.0")
	v.tablet.Give("curiovault", "1.1.0")
	v.tablet.OpenApps["inkgem"] = true
	v.begin().see("2 updates are ready").press("Update 2 apps").see("InkGem is open on the tablet").keep("openapp").offers("Stop", "Skip InkGem", "I have closed it")
	v.press("I have closed it").see("InkGem is open on the tablet").press("Skip InkGem")
	v.see("1 of 2 apps was not installed").keep("verdictpart").offers("Close", "Back to the apps", "Try the rest again").press("Try the rest again")
	v.see("InkGem is open on the tablet").offers("Stop", "I have closed it").press("Stop").see("Nothing was installed").press("Back to the apps")
	v.see("1 update is ready").more("inkgem").see("InkGem 1.3.0").press("Remove").see("Remove InkGem?").press("Remove InkGem")
	v.see("InkGem is open on the tablet").offers("Stop", "I have closed it").press("Stop").see("InkGem was not removed")
	same(t, "the open app", v.tablet.Version("inkgem"), "1.3.0")
}

func TestStoppingAnInstall(t *testing.T) {
	t.Parallel()
	v := returning(t)
	held := make(chan struct{})
	v.downloads.Fetching = func(string) { <-held }
	v.begin().see("Choose your apps").tick("inkgem", true).tick("curiovault", true).press("Install").see("Installing 2 apps").offers("Stop").press("Stop")
	v.until("the word that it stops", func(s Scene) bool { return strings.HasPrefix(s.Note, "Stopping") }).offers()
	close(held)
	v.see("Nothing was installed").says("stopped before it was installed")
	same(t, "apps on the tablet", len(installed(v)), 0)
}

func TestSkippingThePlace(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps").tick("inkboard", true).tick("inkgem", true).press("Install")
	v.see("Where is InkBoard for?").press("Skip InkBoard").see("1 of 2 apps was not installed").says("waiting for a place").press("Try the rest again")
	v.see("Where is InkBoard for?").press("Skip InkBoard").see("Nothing was installed")
}

// TestTheRoomLeft says before an install what stays free, warning when that is little (FR-137).
func TestTheRoomLeft(t *testing.T) {
	t.Parallel()
	for free, want := range map[int64]string{
		45_000_000_000: "1 app: 40 MB to download. The apps themselves take 51 MB; 44 GB stay free.",
		551_000_000:    "1 app: 40 MB to download. The apps themselves take 51 MB; 500 MB stay free.",
		550_000_000:    "1 app: 40 MB to download. The apps themselves take 51 MB; 499 MB stay free. That is little: an app that saves what you read needs room for anything new.",
		150_000_000:    "1 app: not enough room on the tablet, 1 MB are missing.",
	} {
		v := returning(t)
		v.tablet.Free = free
		v.begin().see("Choose your apps").tick("inkgem", true)
		same(t, "the foot", v.now.Note, want)
	}
}

func TestNotEnoughRoom(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Free = 100_000_000
	v.begin().see("Choose your apps").tick(EveryApp, true).press("Install").see("Where is InkBoard for?").press("Skip InkBoard")
	v.see("There is not enough room on the tablet").says("284 MB are needed").keep("noroom").offers("Close", "Back to the apps").press("Back to the apps").see("Choose your apps")
}

func TestATabletThatSleeps(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.net.Put(wifiAddress, nil)
	v.begin().until("the wider search", func(s Scene) bool { return s.Progress != nil && strings.HasPrefix(s.Progress.Status, "It was not at") }).keep("finding").offers("Use the cable")
	v.see("The tablet did not answer").keep("notfound").offers("Forget it", "Use the cable", "Look again").press("Look again")
	v.see("The tablet did not answer").press("Use the cable").see("Connect the tablet").press("Back").see("Welcome")
	v.net.Put(domain.CableAddress, v.tablet)
	v.press("Developer mode is on").see("Choose your apps")
}

func TestLeavingTheSearchForTheCable(t *testing.T) {
	t.Parallel()
	v := returning(t)
	searching := make(chan struct{})
	v.net.Put(wifiAddress, nil)
	v.session.Finder.Networks = &slowNetworks{Network: v.net, held: searching}
	v.begin().see("Finding your tablet").until("the wider search", func(s Scene) bool { return strings.HasPrefix(s.Progress.Status, "It was not at") }).press("Use the cable")
	close(searching)
	v.see("Connect the tablet")
}

// TestAnAnswerAsTheSearchIsLeft closes a connection that comes too late.
func TestAnAnswerAsTheSearchIsLeft(t *testing.T) {
	t.Parallel()
	v := returning(t)
	reading, pressed := make(chan struct{}), make(chan struct{})
	v.tablet.Before["Preparation"] = func() error {
		close(reading)
		<-pressed
		return nil
	}
	v.begin().see("Finding your tablet")
	<-reading
	v.press("Use the cable")
	close(pressed)
	v.see("Connect the tablet")
	same(t, "connections", v.tablet.Connections(), 0)
}

// slowNetworks holds the search up, not the look for a cable that comes before it.
type slowNetworks struct {
	*standin.Network
	asked int
	held  chan struct{}
}

func (n *slowNetworks) Own() ([]netip.Prefix, error) {
	if n.asked++; n.asked > 1 {
		<-n.held
	}
	return n.Network.Own()
}

func TestAKeyTheTabletLost(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Keys = nil
	v.begin().see("The tablet no longer knows this computer").keep("keylost").press("Use the cable").see("Connect the tablet")
}

func TestForgetting(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps").press("Tablet").see("Your tablet").keep("tablet").offers("Back to the apps", "Forget…", "Put back…").press("Forget…")
	v.see("Forget this computer?").keep("forget").press("Cancel").see("Your tablet").press("Forget…").see("Forget this computer?").press("Forget this computer")
	v.see("This computer has forgotten the tablet").keep("forgotten")
	same(t, "keys on the tablet", len(v.tablet.Keys), 0)
	same(t, "the key here is wiped", v.keys.Wiped, true)
	v.press("Begin again").see("Welcome")
}

func TestForgettingOutOfReach(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps").press("Tablet").see("Your tablet").press("Forget…").see("Forget this computer?")
	v.tablet.Before["RemoveKey"] = always(errBroken)
	v.press("Forget this computer").see("The tablet could not be reached").says("still holds this computer's key").keep("forgethere")
	same(t, "tablets known", len(v.known.All), 1)
	v.press("Forget it here").see("This computer has forgotten the tablet")
	same(t, "tablets known afterwards", len(v.known.All), 0)

	v = returning(t)
	v.net.Put(wifiAddress, nil)
	v.begin().see("The tablet did not answer").press("Forget it").see("Forget 1 tablet on this computer?").press("Look again")
	v.see("The tablet did not answer").press("Forget it").see("Forget 1 tablet on this computer?").press("Forget it here").see("This computer has forgotten the tablet")
}

func TestPuttingTheTabletBack(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Give("inkgem", "1.3.1")
	v.tablet.Fails[application.StepRemoveXovi] = true
	v.begin().see("Choose your apps").press("Tablet").see("Your tablet").press("Put back…").see("Remove all the apps, AppLoad and xovi?").says("1 app, AppLoad", "that did not come from InkFoundry", "what the apps have saved").keep("putback")
	v.press("Cancel").see("Your tablet").press("Put back…").see("Remove all the apps, AppLoad and xovi?").press("Remove everything")
	v.see("Putting the tablet back").keep("puttingback").see("The tablet was not put back completely")
	delete(v.tablet.Fails, application.StepRemoveXovi)
	v.press("Try again").see("Remove all the apps, AppLoad and xovi?").press("Remove everything").see("The apps, AppLoad and xovi were removed").keep("putbackdone")
	same(t, "the note", v.tablet.Notes["inkgem"], "a note in inkgem")
	v.press("Tablet").see("Your tablet").says("Not on this tablet yet")
}

func TestStartingAppLoad(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Hooked = false
	v.begin().see("Choose your apps").says("not running").press("Tablet").see("Your tablet").press("Start AppLoad").see("AppLoad is running").keep("started").press("Go on")
	v.see("Your tablet").says("Running on this tablet")
}

// TestWithoutTheInternet is FR-101: what needs none is still offered.
func TestWithoutTheInternet(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = standin.Catalogue{Err: errBroken}
	v.tablet.Give("inkgem", "1.3.1")
	v.begin().see("The list of apps could not be fetched").keep("offline").offers("Tablet", "Try again").more("inkgem").see("inkgem 1.3.1").offers("Back", "Remove", "Clear what it saved")
	v.press("Back").see("The list of apps could not be fetched").more("inkgem").see("inkgem 1.3.1").press("Remove").see("Remove inkgem?").press("Remove inkgem").see("inkgem was removed")
	v.press("Back to the apps").see("The list of apps could not be fetched").press("Tablet").see("Your tablet").press("Back to the apps").see("The list of apps could not be fetched")
	same(t, "what is left", len(installed(v)), 0)
}

// TestALinkThatIsLost ends every page that reads the tablet in words, with a way on.
func TestALinkThatIsLost(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"Installed", "FreeRoom", "HasSettings", "WiFiAddress"} {
		v := newVisit(t)
		v.tablet.Prepared()
		v.begin().see("Welcome").press("Developer mode is on").see("Type the tablet's password")
		broken := func() { v.tablet.Before[method] = always(application.ErrLost) }
		if method == "WiFiAddress" {
			broken()
			v.enter("Connect", password).see("The tablet has gone quiet")
			delete(v.tablet.Before, method)
			continue
		}
		v.enter("Connect", password).see("Connected").press("Stay on the cable")
		v.see("Choose your apps").tick("inkboard", true)
		broken()
		if method == "HasSettings" {
			v.press("Install")
		} else {
			v.press("Tablet")
			if method == "Installed" {
				v.see("Your tablet").press("Put back…")
			}
		}
		v.see("The tablet has gone quiet").keep2(method == "Installed", "gonequiet")
		delete(v.tablet.Before, method)
		v.press("Try again")
	}
}

func (v *visit) keep2(yes bool, name string) {
	if yes {
		v.keep(name)
	}
}

// TestNobodyThere lets the tablet sleep when nothing is done for long.
func TestNobodyThere(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps").tick("inkgem", true)
	v.idle <- struct{}{}
	v.idle <- struct{}{}
	v.see("The tablet may sleep now").keep("asleep")
	same(t, "connections", v.tablet.Connections(), 0)
	v.press("Go on").see("Choose your apps")
}

func TestAFaultOfItsOwn(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.session.Catalogue = faulty{}
	v.begin().see("Something went wrong inside InkFoundry").keep("broken")
	same(t, "the log it names", v.now.Verdict.Log, v.session.LogFile)
	if !strings.Contains(strings.Join(v.log.Lines, "\n"), "a planted fault") {
		t.Error("the log does not hold the fault")
	}
	v.press("Begin again").see("Something went wrong inside InkFoundry").press("Close").closes()
}

type faulty struct{}

func (faulty) Fetch(context.Context) (domain.Catalogue, error) { panic("a planted fault") }

// TestClosingTheWindow is FR-113, seen from the window.
func TestClosingTheWindow(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps")
	same(t, "with nothing under way", v.session.MayClose(), true)
	ended := v.session.Preparer.Work.Changing()
	same(t, "while the interface changes", v.session.MayClose(), false)
	v.until("the word to wait", func(s Scene) bool { return s.Wait != "" })
	ended()
	same(t, "afterwards", v.session.MayClose(), true)
}

// TestASecondPress shows that a button counts once and only on its own page.
func TestASecondPress(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.begin().see("Choose your apps")
	first := v.now
	v.press("Tablet").press("Tablet").see("Your tablet")
	v.session.Choose(first.Page, "tablet", "")
	v.session.Tick(first.Page, "inkgem", true)
	v.press("Back to the apps").see("Choose your apps")
	same(t, "the page as the page asks for it", v.session.Scene().Title, "Choose your apps")
}
