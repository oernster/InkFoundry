package window

import (
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/standin"
)

const programFolder = `C:\Programs\InkFoundry`

// setupVisitOn is setup 1.8.0 on that computer, with a user at it.
func setupVisitOn(t *testing.T, c *standin.Computer, removal bool) *visit {
	v := newVisit(t)
	c.Now.Folder = programFolder
	if c.Fail == nil {
		c.Fail = map[string]error{}
	}
	v.session = NewSetup(SetupParts{
		Setup:   application.Setup{Computer: c, Log: v.log, Version: "1.8.0", Removal: removal},
		LogFile: `C:\Logs\InkFoundrySetup.log`, Data: `C:\Data\InkFoundry`, Newest: "https://example.com/newest",
		Show: func(s Scene) { v.bar.watch(v.t, s); v.shown <- s },
		Open: func(address string) error { v.opened = append(v.opened, address); return v.openErr },
		Quit: func() { close(v.quit) },
	})
	return v
}

func has(version string, extras application.Extras) *standin.Computer {
	return &standin.Computer{Now: application.Present{Version: version, Extras: extras}}
}

func did(t *testing.T, c *standin.Computer, want string) {
	t.Helper()
	same(t, "what was done", strings.Join(c.Journal(), " "), want)
}

const installed18 = "InkFoundry 1.8.0 is installed"

func TestAFirstInstall(t *testing.T) {
	t.Parallel()
	c := &standin.Computer{}
	v := setupVisitOn(t, c, false).begin().see("Install InkFoundry").keep("setupinstall").offers("Close", "Install")
	same(t, "the start menu to begin with", v.now.Ticks[0].On, true)
	same(t, "the desktop to begin with", v.now.Ticks[1].On, false)
	same(t, "it is setup's page", v.now.Setup, true)
	v.tick(desktopBox, true)
	did(t, c, "")
	v.press("Install").see("Installing InkFoundry").until("a step", func(s Scene) bool { return s.Progress.Percent > 1 }).offers().keep("setupworking")
	v.see(installed18).says("in the Start menu and on the desktop", "you can delete it").keep("setupdone").offers("Close", "Open InkFoundry")
	did(t, c, "PutProgram KeepSetup Enter SetExtras")
	same(t, "the shortcuts", c.Now.Extras, application.Extras{StartMenu: true, Desktop: true})
	v.press("Open InkFoundry").until("the page with its buttons gone", func(s Scene) bool { return s.Note == "InkFoundry is opening" }).offers()
	same(t, "no second bar", v.now.Progress == nil, true)
	v.closes()
}

func TestAnInstallWithoutShortcuts(t *testing.T) {
	t.Parallel()
	c := &standin.Computer{}
	setupVisitOn(t, c, false).begin().see("Install InkFoundry").tick(startMenuBox, false).press("Install").
		see(installed18).says("You find it in C:").press("Close").closes()
	c = &standin.Computer{Fail: map[string]error{"SetExtras": errBroken}}
	setupVisitOn(t, c, false).begin().see("Install InkFoundry").press("Install").see(installed18).says("could not be set")
}

func TestAnUpdateAndAStepBack(t *testing.T) {
	t.Parallel()
	for version, at := range map[string]struct{ title, button, name string }{
		"1.7.0": {"Update InkFoundry", "Update", "setupupdate"}, "1.9.0": {"Go back to an older InkFoundry", "Go back", "setupgoback"},
	} {
		c := has(version, application.Extras{Desktop: true})
		v := setupVisitOn(t, c, false).begin().see(at.title).keep(at.name).offers("Close", "Uninstall…", at.button)
		same(t, "both versions", *v.now.Change, Change{From: version, To: "1.8.0"})
		same(t, "the start menu as it is", v.now.Ticks[0].On, false)
		v.press(at.button).see(installed18).says("You find it on the desktop.")
		if strings.Contains(say(v.now), "you can delete it") {
			t.Error("an update speaks of a loose copy")
		}
	}
}

func TestManaging(t *testing.T) {
	t.Parallel()
	c := has("1.8.0", application.Extras{StartMenu: true})
	v := setupVisitOn(t, c, false).begin().see("InkFoundry is installed").keep("setupmanage").offers("Close", "Uninstall…", "Repair")
	v.tick(desktopBox, true)
	did(t, c, "SetExtras")
	same(t, "the shortcut there at once", c.Now.Desktop, true)
	c.Set(func(c *standin.Computer) { c.Fail["SetExtras"] = errBroken })
	v.tick(desktopBox, false).says("could not be changed")
	same(t, "the box put back", v.now.Ticks[1].On, true)
	c.Set(func(c *standin.Computer) { delete(c.Fail, "SetExtras") })
	v.press("Repair").see(installed18)
}

// TestASetupThatInkFoundryOutran is FR-124.
func TestASetupThatInkFoundryOutran(t *testing.T) {
	t.Parallel()
	c := has("1.9.0", application.Extras{})
	c.Now.Resident = true
	v := setupVisitOn(t, c, false).begin().see("InkFoundry is installed").says("1.9.0", "has updated itself").keep("setupoutrun")
	v.offers("Close", "Uninstall…", "Open the download page").press("Open the download page").see("InkFoundry is installed")
	same(t, "the page that opened", strings.Join(v.opened, " "), "https://example.com/newest")
	v.openErr = errBroken
	v.press("Open the download page").see("That did not work").press("Try again").see("InkFoundry is installed").press("Close").closes()
}

// TestInkFoundryIsAskedToClose is FR-125: nothing is touched while it stays open.
func TestInkFoundryIsAskedToClose(t *testing.T) {
	t.Parallel()
	c := has("1.7.0", application.Extras{})
	c.IsOpen, c.Busy = true, true
	v := setupVisitOn(t, c, false).begin().see("Update InkFoundry").press("Update")
	v.see("InkFoundry is open").keep("setupopen").press("Back").see("Update InkFoundry").press("Update").see("InkFoundry is open")
	v.press("Close it and go on").see("Closing InkFoundry").see("InkFoundry has not closed").keep("setupbusy")
	did(t, c, "AskToClose")
	v.press("Back").see("Update InkFoundry").press("Update").see("InkFoundry is open").press("Close it and go on").see("InkFoundry has not closed")
	c.Set(func(c *standin.Computer) { c.Busy = false })
	v.press("Try again").see("InkFoundry is open").press("Close it and go on").see(installed18)
}

func TestUninstalling(t *testing.T) {
	t.Parallel()
	c := has("1.8.0", application.Extras{StartMenu: true})
	v := setupVisitOn(t, c, true).begin().see("Uninstall InkFoundry?").keep("setupremove").offers("Close", "Uninstall")
	same(t, "forgetting the tablet to begin with", v.now.Ticks[0].On, false)
	v.press("Uninstall").see("Uninstalling InkFoundry").see("InkFoundry is uninstalled").says(`C:\\Data\\InkFoundry`).keep("setupremoved").press("Close").closes()
	did(t, c, "SetExtras DeleteProgram Strike")

	c = has("1.8.0", application.Extras{})
	v = setupVisitOn(t, c, false).begin().see("InkFoundry is installed").press("Uninstall…").see("Uninstall InkFoundry?")
	v.press("Back").see("InkFoundry is installed").press("Uninstall…").see("Uninstall InkFoundry?")
	v.tick(forgetBox, true).press("Uninstall").see("InkFoundry is uninstalled").says("deleted as well")
	did(t, c, "SetExtras DeleteData DeleteProgram Strike")

	setupVisitOn(t, has("1.8.0", application.Extras{}), true).begin().see("Uninstall InkFoundry?").press("Close").closes()
}

// TestEverySetupFailureIsSaid breaks one thing at a time; each can be tried again.
func TestEverySetupFailureIsSaid(t *testing.T) {
	t.Parallel()
	const failed = "That did not work"
	for name, at := range map[string]func(*visit){
		"Look":       func(*visit) {},
		"Running":    func(v *visit) { v.see("Update InkFoundry").press("Update") },
		"PutProgram": func(v *visit) { v.see("Update InkFoundry").press("Update") },
		"Open":       func(v *visit) { v.see("Update InkFoundry").press("Update").see(installed18).press("Open InkFoundry") },
		"Strike": func(v *visit) {
			v.see("Update InkFoundry").press("Uninstall…").see("Uninstall InkFoundry?").press("Uninstall")
		},
	} {
		c := has("1.7.0", application.Extras{})
		c.Fail = map[string]error{name: errBroken}
		v := setupVisitOn(t, c, false).begin()
		at(v)
		v.see(failed).says("It broke.", "InkFoundrySetup.log").offers("Close", "Try again")
	}
	c := has("1.7.0", application.Extras{})
	c.IsOpen, c.Fail = true, map[string]error{"AskToClose": errBroken}
	setupVisitOn(t, c, false).begin().see("Update InkFoundry").press("Update").see("InkFoundry is open").press("Close it and go on").see(failed)
}

// TestSetupStaysOpenWhileItWorks is FR-113 for setup.
func TestSetupStaysOpenWhileItWorks(t *testing.T) {
	t.Parallel()
	v := setupVisitOn(t, &standin.Computer{}, false)
	setup := setupVisit{Session: v.session}
	err := setup.change("Installing InkFoundry", func(application.Told) error {
		same(t, "closing in the middle", v.session.MayClose(), false)
		return nil
	})
	same(t, "the error", err, nil)
	v.until("why it stays", func(s Scene) bool { return strings.Contains(s.Wait, "Setup can close") })
	same(t, "closing afterwards", v.session.MayClose(), true)
}
