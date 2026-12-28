// Package machine is this computer: its clock and its local networks.
package machine

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"time"
)

// Clock is the real clock.
type Clock struct{}

// Now is the time.
func (Clock) Now() time.Time { return time.Now() }

// Sleep waits, giving the context's error when that ends first.
func (Clock) Sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Networks are the networks this computer has joined.
type Networks struct{}

// Own gives this computer's IPv4 address on each network that is up.
func (Networks) Own() ([]netip.Prefix, error) {
	cards, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("read this computer's networks: %w", err)
	}
	var own []netip.Prefix
	for _, card := range cards {
		if card.Flags&net.FlagUp == 0 || card.Flags&net.FlagLoopback != 0 {
			continue
		}
		// A card that goes away while it is read is not a fault of the others.
		addresses, _ := card.Addrs()
		for _, a := range addresses {
			if p, err := netip.ParsePrefix(a.String()); err == nil && p.Addr().Is4() {
				own = append(own, p)
			}
		}
	}
	return own, nil
}
