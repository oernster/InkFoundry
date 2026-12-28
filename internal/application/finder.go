package application

import (
	"context"
	"errors"
	"sync"

	"inkfoundry/internal/domain"
)

// askers is how many addresses are asked at once: enough for 254 of them to be
// done well within ten seconds when each takes up to a second to give up.
const askers = 64

// Finder reaches a known tablet over Wi-Fi.
type Finder struct {
	Connector
	Networks Networks
}

// Find connects to a known tablet at its last address. When it is not there, it looks
// wherever on the local networks its identity shows (FR-034). It calls searching
// before it looks further. ErrNotFound when no address shows the identity;
// ErrStranger when, besides, another device sits at the last address (FR-025).
func (f Finder) Find(ctx context.Context, known Known, searching func()) (*Link, error) {
	missing := ErrNotFound
	if known.Address != "" {
		identity, err := f.Dialer.Identity(ctx, known.Address)
		if err == nil && identity == known.Identity {
			return f.open(ctx, known, known.Address)
		}
		if err == nil {
			missing = ErrStranger
		}
	}
	searching()
	address, err := f.search(ctx, known.Identity)
	if err != nil {
		return nil, err
	}
	if address == "" {
		return nil, missing
	}
	return f.open(ctx, known, address)
}

func (f Finder) open(ctx context.Context, known Known, address string) (*Link, error) {
	key, found, err := f.Keys.Load()
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrNeedsPassword
	}
	tablet, err := f.Dialer.WithKey(ctx, address, known.Identity, key)
	if errors.Is(err, ErrRefused) {
		return nil, ErrNeedsPassword
	}
	if err != nil {
		return nil, err
	}
	l := &Link{Known: known, at: address, key: key, dialer: f.Dialer, clock: f.Clock, tablet: tablet}
	if err := f.update(l, func(k *Known) { k.Address = address }); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

// search asks every neighbour for its identity; empty when none shows it.
func (f Finder) search(ctx context.Context, identity string) (string, error) {
	own, err := f.Networks.Own()
	if err != nil {
		return "", err
	}
	looking, done := context.WithCancel(ctx)
	defer done()
	addresses := make(chan string)
	go func() {
		defer close(addresses)
		for _, network := range own {
			for _, a := range domain.Neighbours(network) {
				// Begin has asked the cable; its address is never a Wi-Fi one.
				if a.String() == domain.CableAddress {
					continue
				}
				select {
				case addresses <- a.String():
				case <-looking.Done():
					return
				}
			}
		}
	}()
	var (
		all   sync.WaitGroup
		once  sync.Once
		where string
	)
	for range askers {
		all.Go(func() {
			for a := range addresses {
				if shown, err := f.Dialer.Identity(looking, a); err == nil && shown == identity {
					once.Do(func() { where = a; done() })
				}
			}
		})
	}
	all.Wait()
	if where == "" {
		// The user giving up is not the tablet being away.
		return "", ctx.Err()
	}
	return where, nil
}
