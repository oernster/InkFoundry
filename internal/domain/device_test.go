package domain

import (
	"net/netip"
	"testing"
)

func TestOnlyThePaperPro(t *testing.T) {
	t.Parallel()
	for model, want := range map[string]bool{
		"reMarkable Ferrari": true,
		"reMarkable 2.0":     false,
		"reMarkable Chiappa": false,
		"":                   false,
	} {
		if got := IsPaperPro(model); got != want {
			t.Errorf("IsPaperPro(%q) = %v, want %v", model, got, want)
		}
	}
}

func TestReadingTheAddress(t *testing.T) {
	t.Parallel()
	const printed = `3: wlan0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc mq state UP group default qlen 1000
    inet 192.168.1.50/24 brd 192.168.1.255 scope global dynamic wlan0
       valid_lft 85912sec preferred_lft 85912sec`
	for name, c := range map[string]struct {
		printed, want string
		found         bool
	}{
		"joined":       {printed, "192.168.1.50", true},
		"not joined":   {"3: wlan0: <NO-CARRIER> mtu 1500", "", false},
		"nothing":      {"", "", false},
		"cut short":    {"3: wlan0: inet", "", false},
		"not a number": {"inet somewhere/24", "", false},
		"the newer":    {"inet fe80::1/64", "", false},
	} {
		got, found := ReadAddress(c.printed)
		if got != c.want || found != c.found {
			t.Errorf("%s: got %q, %v", name, got, found)
		}
	}
}

func TestTheNeighbours(t *testing.T) {
	t.Parallel()
	for own, want := range map[string]int{
		"192.168.1.7/24": 253,
		"10.4.3.2/8":     253,
		"192.168.1.9/29": 5,
		"192.168.1.9/32": 0,
		"127.0.0.1/8":    0,
		"169.254.1.1/16": 0,
		"fe80::1/64":     0,
	} {
		found := Neighbours(netip.MustParsePrefix(own))
		if len(found) != want {
			t.Errorf("%s has %d neighbours, want %d", own, len(found), want)
		}
		for _, a := range found {
			if a == netip.MustParsePrefix(own).Addr() {
				t.Errorf("%s is its own neighbour", own)
			}
		}
	}
	found := Neighbours(netip.MustParsePrefix("192.168.1.7/24"))
	if first, last := found[0].String(), found[len(found)-1].String(); first != "192.168.1.1" || last != "192.168.1.254" {
		t.Errorf("the neighbours run from %s to %s", first, last)
	}
}

// TestAnAddressSomebodyTyped is FR-133: nothing but a home network's address is taken.
func TestAnAddressSomebodyTyped(t *testing.T) {
	t.Parallel()
	for typed, want := range map[string]string{
		"192.168.1.50": "192.168.1.50", "  10.0.0.7 ": "10.0.0.7", "172.16.4.4": "172.16.4.4",
		"8.8.8.8": "", "192.168.1": "", "192.168.1.500": "", "127.0.0.1": "", "fd00::1": "", "tablet": "", "": "",
	} {
		if got, good := HomeAddress(typed); got != want || good != (want != "") {
			t.Errorf("%q gave %q, %v; want %q", typed, got, good, want)
		}
	}
}

func TestTheCablesNetwork(t *testing.T) {
	t.Parallel()
	for own, want := range map[string]bool{"10.11.99.2/27": true, "192.168.1.7/24": false, "10.0.0.5/8": false} {
		if got := HoldsCable(netip.MustParsePrefix(own)); got != want {
			t.Errorf("%s: got %v, want %v", own, got, want)
		}
	}
}
