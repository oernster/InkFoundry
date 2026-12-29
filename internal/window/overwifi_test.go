package window

import (
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// uncabled is a computer that knows no tablet, while one is on Wi-Fi with access there on.
func uncabled(t *testing.T) *visit {
	v := newVisit(t)
	v.tablet.WiFiOn = true
	v.net.Put(domain.CableAddress, nil)
	return v
}

// TestAFirstVisitWithoutACable is FR-132: from Welcome to the tablet with the cable never in.
func TestAFirstVisitWithoutACable(t *testing.T) {
	t.Parallel()
	v := uncabled(t)
	v.begin().see("Welcome").press("Developer mode is on")
	v.see("Connect the tablet").offers("Back", "Connect over Wi-Fi").press("Connect over Wi-Fi")
	v.see("Connect over Wi-Fi").keep("overwifi").offers("Back", "Connect").enter("Connect", wifiAddress)
	v.see("Connecting").see("Type the tablet's password").says("only to "+wifiAddress).keep("wifipassword").enter("Connect", "wrong")
	v.see("Connecting").see("Type the tablet's password").says("did not accept").enter("Connect", password)
	// Access over Wi-Fi is on already, so it is not offered.
	v.see("Prepare the tablet").press("Not now").see("Your tablet").says(wifiAddress+", over Wi-Fi", `"On"`)
	for _, login := range v.net.Journal() {
		if !strings.HasSuffix(login, wifiAddress) {
			t.Errorf("logged in elsewhere: %s", login)
		}
	}
}

// TestWiFiFromTheListOfChecks: the way there stays once nothing has answered on the cable.
func TestWiFiFromTheListOfChecks(t *testing.T) {
	t.Parallel()
	v := uncabled(t)
	v.begin().see("Welcome").press("Developer mode is on").see("No tablet has answered yet").offers("Back", "Connect over Wi-Fi")
	v.press("Connect over Wi-Fi").see("Connect over Wi-Fi").press("Back").see("Connect the tablet")
	// The visit ends here, which closes the program on this page.
	v.press("Connect over Wi-Fi").see("Connect over Wi-Fi")
}

func TestAnAddressThatLeadsNowhere(t *testing.T) {
	t.Parallel()
	v := uncabled(t)
	v.begin().see("Welcome").press("Developer mode is on").see("Connect the tablet").press("Connect over Wi-Fi")
	v.see("Connect over Wi-Fi").enter("Connect", "8.8.8.8").see("Connect over Wi-Fi").says("not an address on a home network", "8.8.8.8")
	v.enter("Connect", "192.168.1.99").see("Connecting").see("Connect over Wi-Fi").says("Nothing answered there", "use the cable this once").keep("wifinobody")
	same(t, "logins tried", len(v.net.Journal()), 0)
	v.enter("Connect", wifiAddress).see("Type the tablet's password").press("Back").see("Connect over Wi-Fi").says(wifiAddress)
	v.net.Fail["Identity"] = errBroken
	v.enter("Connect", wifiAddress).see("That did not work").press("Try again").see("Connect over Wi-Fi").says(wifiAddress)
}

// TestTheKeyIsLostOverWiFi: the tablet is where it was, so its password is enough.
func TestTheKeyIsLostOverWiFi(t *testing.T) {
	t.Parallel()
	v := returning(t)
	v.tablet.Keys = nil
	v.begin().see("The tablet no longer knows this computer").offers("Close", "Use the cable", "Connect over Wi-Fi").press("Connect over Wi-Fi")
	v.see("Connect over Wi-Fi").says(wifiAddress).enter("Connect", wifiAddress)
	v.see("Type the tablet's password").enter("Connect", password).see("Choose your apps")
}

// TestAResetTabletOverWiFi is FR-026 there: it is said before anything is tried on it.
func TestAResetTabletOverWiFi(t *testing.T) {
	t.Parallel()
	v := uncabled(t)
	v.known.All = []application.Known{{Identity: "SHA256:before", Address: "192.168.1.98"}}
	v.begin().see("The tablet did not answer").press("Use the cable").see("Connect the tablet").press("Connect over Wi-Fi")
	v.see("Connect over Wi-Fi").enter("Connect", wifiAddress).see("This is a new or reset tablet")
	same(t, "logins tried", len(v.net.Journal()), 0)
	v.enter("Connect", password).see("Prepare the tablet")
}
