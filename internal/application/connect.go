package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"inkfoundry/internal/domain"
)

const (
	// cableLook is how often the cable is looked at; cablePatience is how long
	// before the user is told what to check (FR-010, FR-011).
	cableLook     = 2 * time.Second
	cablePatience = 30 * time.Second
	// knocks is how often an address is tried before nobody is taken to be there: a tablet
	// that sleeps needs a moment to wake.
	knocks = 4
)

// Connector meets tablets and remembers them.
type Connector struct {
	Dialer Dialer
	Keys   KeyStore
	Known  KnownStore
	Clock  Clock
	Log    Log
}

// News is what a look for a tablet found.
type News struct {
	// Check is true once nothing has answered for long enough that the user
	// should look at the cable, the tablet and developer mode.
	Check bool
	// Address and Identity are the device's, once one answers.
	Address  string
	Identity string
	// Unrecorded is true of a device this computer has not met though it knows
	// another: a new tablet or a reset one (FR-026).
	Unrecorded bool
}

// WatchCable looks for a tablet on the cable until one answers, telling the
// window after each look.
func (c Connector) WatchCable(ctx context.Context, tell func(News)) (News, error) {
	began := c.Clock.Now()
	for {
		identity, err := c.Dialer.Identity(ctx, domain.CableAddress)
		if err == nil {
			news, err := c.introduce(domain.CableAddress, identity)
			if err == nil {
				tell(news)
			}
			return news, err
		}
		tell(News{Check: c.Clock.Now().Sub(began) >= cablePatience})
		if err := c.Clock.Sleep(ctx, cableLook); err != nil {
			return News{}, err
		}
	}
}

// Knock looks for a tablet at an address on Wi-Fi; ErrNoAnswer when nobody is there (FR-132).
func (c Connector) Knock(ctx context.Context, address string) (News, error) {
	for try := 1; ; try++ {
		identity, err := c.Dialer.Identity(ctx, address)
		if err == nil {
			return c.introduce(address, identity)
		}
		if try == knocks || !away(err) {
			return News{}, err
		}
		if err := c.Clock.Sleep(ctx, cableLook); err != nil {
			return News{}, err
		}
	}
}

// introduce says whether a device that answered is one this computer has met.
func (c Connector) introduce(address, identity string) (News, error) {
	known, err := c.Known.Load()
	if err != nil {
		return News{}, err
	}
	return News{Address: address, Identity: identity, Unrecorded: len(known) > 0 && indexOf(known, identity) < 0}, nil
}

// OpenWithKey connects to the tablet at an address with this computer's key;
// ErrNeedsPassword when it does not hold one the tablet accepts.
func (c Connector) OpenWithKey(ctx context.Context, address, identity string) (*Link, error) {
	key, found, err := c.Keys.Load()
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrNeedsPassword
	}
	tablet, err := c.Dialer.WithKey(ctx, address, identity, key)
	if errors.Is(err, ErrRefused) {
		return nil, ErrNeedsPassword
	}
	if err != nil {
		return nil, err
	}
	return c.accept(ctx, tablet, address, identity, key)
}

// OpenWithPassword connects to the tablet at an address, gives it this computer's
// key and proves the key by itself (FR-012 to FR-023). The password is used for
// this one connection; nothing keeps it.
func (c Connector) OpenWithPassword(ctx context.Context, address, identity, password string) (*Link, error) {
	tablet, err := c.Dialer.WithPassword(ctx, address, identity, password)
	if err != nil {
		return nil, err
	}
	defer tablet.Close()
	// Which device it is comes before the first change to it.
	if err := onlyPaperPro(ctx, tablet); err != nil {
		return nil, err
	}
	key, found, err := c.Keys.Load()
	if err == nil && !found {
		key, err = c.Keys.Create()
	}
	if err != nil {
		return nil, err
	}
	if err := tablet.AddKey(ctx, key.Public); err != nil {
		return nil, err
	}
	proved, err := c.Dialer.WithKey(ctx, address, identity, key)
	if err != nil {
		return nil, fmt.Errorf("the key was added; logging in with it failed: %w", err)
	}
	c.Log.Line("the tablet accepted this computer's key")
	return c.accept(ctx, proved, address, identity, key)
}

// accept checks the device and hands the connection over. It records the identity; the address
// too when it is one on Wi-Fi.
func (c Connector) accept(ctx context.Context, tablet Tablet, address, identity string, key Key) (*Link, error) {
	known, err := Known{}, onlyPaperPro(ctx, tablet)
	if err == nil {
		known, err = c.remember(identity, func(k *Known) {
			if address != domain.CableAddress {
				k.Address = address
			}
		})
	}
	if err != nil {
		tablet.Close()
		return nil, err
	}
	return &Link{Known: known, at: address, key: key, dialer: c.Dialer, clock: c.Clock, tablet: tablet}, nil
}

func onlyPaperPro(ctx context.Context, tablet Tablet) error {
	model, err := tablet.Model(ctx)
	if err != nil {
		return err
	}
	if !domain.IsPaperPro(model) {
		return WrongDevice{Model: model}
	}
	return nil
}

// remember changes what is kept of a tablet, adding it when it is new; it then goes
// first in the list (FR-024).
func (c Connector) remember(identity string, change func(*Known)) (Known, error) {
	all, err := c.Known.Load()
	if err != nil {
		return Known{}, err
	}
	one := Known{Identity: identity}
	if i := indexOf(all, identity); i >= 0 {
		one = all[i]
		all = slices.Delete(all, i, i+1)
	}
	change(&one)
	return one, c.Known.Save(append([]Known{one}, all...))
}

// update remembers a change to the tablet a link leads to.
func (c Connector) update(l *Link, change func(*Known)) error {
	known, err := c.remember(l.Known.Identity, change)
	if err == nil {
		l.Known = known
	}
	return err
}

func indexOf(known []Known, identity string) int {
	return slices.IndexFunc(known, func(k Known) bool { return k.Identity == identity })
}
