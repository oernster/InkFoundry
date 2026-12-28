package window

import (
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

// TestAFirstVisit goes from a tablet fresh from developer mode to its apps, over the cable.
func TestAFirstVisit(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.places["Springfield"] = []application.Place{
		standin.Place("Springfield, Missouri, United States", "", errBroken),
		standin.Place("Springfield, Illinois, United States", "illinois", nil),
	}
	v.begin().see("Welcome").keep("welcome").press("Developer mode is on")
	v.see("Type the tablet's password").keep("password").enter("Connect", "wrong")
	v.see("Connecting").see("Type the tablet's password").keep("wrongpassword").enter("Connect", password)
	v.see("Connected").keep("connected").press("Turn on Wi-Fi access")
	v.see("Wi-Fi works").keep("wifiworks").press("Go on")
	v.see("Prepare the tablet").keep("prepare").press("Prepare the tablet")
	v.until("the table", func(s Scene) bool {
		return s.Progress != nil && strings.HasPrefix(s.Progress.Status, string(application.StageTable))
	}).keep("preparing").offers()
	v.see("The tablet is ready").keep("prepared").press("Choose apps")
	v.see("Choose your apps").keep("apps").offers("Tablet", "Refresh")
	v.tick("inkboard", true).tick("inkgem", true).keep("appschosen").offers("Tablet", "Refresh", "Install")
	same(t, "the total", v.now.Note, "2 apps: 46 MB to download, 62 MB on the tablet")
	v.press("Install").see("Where is InkBoard for?").keep("place").enter("Look up", "Nowhere")
	v.see("Looking up the place").see("Where is InkBoard for?").keep("placenotfound").enter("Look up", "Springfield")
	v.see("Looking up the place").see("Where is InkBoard for?").press("Use this place")
	v.see("Looking up the place").see("Where is InkBoard for?").says("could not be looked up").tick("1", true)
	v.enter("Look up", "Springfield").see("Looking up the place").see("Where is InkBoard for?").tick("1", true).keep("placefound").press("Use this place")
	v.until("the copy", func(s Scene) bool {
		return s.Progress != nil && strings.HasPrefix(s.Progress.Status, "InkGem: copying")
	}).keep("installing")
	v.see("Your apps are on the tablet").keep("verdict").offers("Close", "Back to the apps")
	same(t, "the settings", v.tablet.Settings["inkboard"], "illinois")
	same(t, "what is installed", strings.Join(installed(v), " "), "inkboard inkgem")
	if strings.Contains(strings.Join(v.log.Lines, "\n"), "Springfield") || strings.Contains(strings.Join(v.log.Lines, "\n"), password) {
		t.Error("the log holds the place or the password")
	}
	v.press("Close").closes()
}

func TestTheGuide(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.begin().see("Welcome").press("It is new or I am not sure")
	v.see("Sync your documents").keep("guide1").press("Back").see("Welcome").press("It is new or I am not sure")
	v.see("Sync your documents").press("Next").see("Check they arrived").keep("guide2").offers("Back")
	v.tick("agree", true).offers("Back", "Next").tick("agree", false).offers("Back").tick("agree", true).press("Next")
	for _, at := range []struct{ title, name string }{
		{"Open Settings", "guide3"}, {"Find the software page", "guide4"}, {"Open Developer Mode", "guide5"},
		{"Turn it on", "guide6"}, {"Set the tablet up again", "guide7"},
	} {
		v.see(at.title).keep(at.name).press("Next")
	}
	v.see("Plug in the cable").keep("guide8").press("Back").see("Set the tablet up again").press("Next")
	v.see("Plug in the cable").press("Connect").see("Type the tablet's password").press("Back").see("Type the tablet's password")
}

func TestNothingOnTheCable(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.net.Put(domain.CableAddress, nil)
	v.begin().see("Welcome").press("Developer mode is on")
	v.see("Connect the tablet").keep("connect").see("No tablet has answered yet").keep("noanswer").press("Back").see("Welcome").press("Close").closes()
}

func TestAnotherDevice(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.tablet.Model = "reMarkable 2.0"
	v.begin().see("Welcome").press("Developer mode is on").see("Type the tablet's password").enter("Connect", password)
	v.see("This is not a reMarkable Paper Pro").says("reMarkable 2.0").keep("wrongdevice")
	same(t, "changes to it", len(v.tablet.Journal()), 0)
	v.press("Look again").see("Type the tablet's password")
}

func TestATabletWithNoWiFi(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.tablet.WiFiPrinted = "3: wlan0: <DOWN>"
	v.begin().see("Welcome").press("Developer mode is on").see("Type the tablet's password").enter("Connect", password)
	v.see("The tablet is not on Wi-Fi").keep("nowifi").press("Look again").see("The tablet is not on Wi-Fi").press("Go on with the cable")
	v.see("Prepare the tablet").press("Not now").see("Your tablet").says("on the cable", "Not on this tablet yet")
	v.offers("Back to the apps", "Forget…", "Prepare…", "Turn on…").keep("tabletnew").press("Prepare…").see("Prepare the tablet")
}

func TestWiFiThatDoesNotAnswer(t *testing.T) {
	t.Parallel()
	v := newVisit(t)
	v.net.Put(wifiAddress, nil)
	v.begin().see("Welcome").press("Developer mode is on").see("Type the tablet's password").enter("Connect", password)
	v.see("Connected").press("Turn on Wi-Fi access").see("The tablet did not answer over Wi-Fi").keep("wifisilent").press("Try again")
	v.see("The tablet did not answer over Wi-Fi").press("Go on with the cable").see("Prepare the tablet")
}

// TestAResetTablet is FR-026: it is said before anything is tried on it.
func TestAResetTablet(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Identity = "SHA256:reset"
	v.net.Put(domain.CableAddress, v.tablet)
	v.begin().see("This may not be your tablet").says(wifiAddress).keep("stranger").press("Use the cable")
	v.see("This is a new or reset tablet").keep("reset")
	same(t, "logins tried", len(v.net.Journal()), 0)
	v.enter("Connect", password).see("Connected").press("Stay on the cable")
	v.see("Choose your apps")
}

func TestPreparingThatFails(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.known.All[0].PreparedFor = ""
	v.tablet.Xovi, v.tablet.AppLoad, v.tablet.Hooked, v.tablet.Autostart = false, false, false, ""
	v.tablet.Fails[application.StepTable] = true
	v.begin().see("Prepare the tablet").press("Prepare the tablet")
	v.until("the way back", func(s Scene) bool { return s.Progress != nil && strings.HasPrefix(s.Progress.Status, "A step failed") }).keep("undoing")
	same(t, "the note over Wi-Fi", v.now.Note, "Leave the tablet alone")
	v.see("The tablet could not be prepared").keep("preparefailed")
	same(t, "the log it names", v.now.Verdict.Log, v.session.LogFile)
	delete(v.tablet.Fails, application.StepTable)
	v.press("Try again").see("Prepare the tablet").press("Prepare the tablet").see("The tablet is ready")
}

func TestATabletUpdatedSince(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Software, v.tablet.Hooked = "3.29.2.0", false
	v.tablet.Give("inkgem", "1.3.1")
	v.begin().see("The tablet's software has been updated").says("3.29.1.0", "3.29.2.0").keep("repair").press("Not now")
	v.see("Choose your apps").offers("Tablet", "Refresh", "Remove apps…", "Prepare…").press("Prepare…")
	v.see("The tablet's software has been updated").press("Prepare it again").see("The tablet is ready").press("Choose apps")
	v.see("Choose your apps").says("Running on this tablet")
}

// TestPreparedByAnother is a tablet whose AppLoad and autostart suit its new software already.
func TestPreparedByAnother(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.known.All[0].PreparedFor = "3.28.0.1"
	v.begin().see("Choose your apps")
	same(t, "what is noted", v.known.All[0].PreparedFor, v.tablet.Software)
	same(t, "changes to the tablet", len(v.tablet.Journal()), 0)
}

func TestSoftwareNotCovered(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Software, v.tablet.Hooked = "3.30.0.1", false
	v.begin().see("This tablet's software is not covered yet").says("3.30.0.1", "3.29").keep("untested")
	same(t, "changes to the tablet", len(v.tablet.Journal()), 0)
	v.press("Tablet").see("Your tablet").press("Back to the apps").see("This tablet's software is not covered yet").press("Close").closes()
}
