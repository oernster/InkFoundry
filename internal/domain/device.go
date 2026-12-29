// Package domain holds InkFoundry's rules: which tablet it works with, which
// software it has been tried on, what is out of date and which conversation a
// visit is. It reads no file, clock or network.
package domain

import (
	"net/netip"
	"strings"
)

// CableAddress is where the tablet answers over its USB cable, always.
const CableAddress = "10.11.99.1"

// paperPro is the word reMarkable's device tree uses for the Paper Pro.
const paperPro = "Ferrari"

// IsPaperPro tells whether a device's model is the reMarkable Paper Pro, the
// one tablet the apps are drawn for (FR-015).
func IsPaperPro(model string) bool { return strings.Contains(model, paperPro) }

// ReadAddress finds the IPv4 address in what `ip -4 addr show wlan0` prints
// (FR-031); false when the tablet has none.
func ReadAddress(printed string) (string, bool) {
	words := strings.Fields(printed)
	for i, w := range words {
		if w != "inet" || i+1 == len(words) {
			continue
		}
		if prefix, err := netip.ParsePrefix(words[i+1]); err == nil && prefix.Addr().Is4() {
			return prefix.Addr().String(), true
		}
	}
	return "", false
}

// HomeAddress reads a tablet's address as somebody typed it; false for anything but an IPv4 address
// of a private network. The password is sent there, so it must never leave for the internet.
func HomeAddress(typed string) (string, bool) {
	address, err := netip.ParseAddr(strings.TrimSpace(typed))
	if err != nil || !address.Is4() || !address.IsPrivate() {
		return "", false
	}
	return address.String(), true
}

// widest is the largest network searched: 254 addresses, so that a company's
// network of thousands is never swept (FR-034).
const widest = 24

func nearby(own netip.Prefix) netip.Prefix {
	return netip.PrefixFrom(own.Addr(), max(own.Bits(), widest)).Masked()
}

// HoldsCable tells whether own is this computer's address on the tablet's cable.
func HoldsCable(own netip.Prefix) bool {
	return nearby(own).Contains(netip.MustParseAddr(CableAddress))
}

// Neighbours are the addresses that share a local network with own, itself
// left out: at most 254, however large the network is.
func Neighbours(own netip.Prefix) []netip.Addr {
	if !own.Addr().Is4() || own.Addr().IsLoopback() || own.Addr().IsLinkLocalUnicast() {
		return nil
	}
	near := nearby(own)
	var found []netip.Addr
	// The first address names the network and the last one reaches everybody.
	for a := near.Addr().Next(); near.Contains(a.Next()); a = a.Next() {
		if a != own.Addr() {
			found = append(found, a)
		}
	}
	return found
}
