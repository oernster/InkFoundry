package application

import (
	"context"

	"inkfoundry/internal/domain"
)

// WiFiAddress reads the tablet's address from the tablet, so that nobody has to
// type one (FR-031); ErrNoWiFi when it has joined no network.
func (c Connector) WiFiAddress(ctx context.Context, l *Link) (string, error) {
	printed, err := ask(ctx, l, func(t Tablet) (string, error) { return t.WiFiAddress(ctx) })
	if err != nil {
		return "", err
	}
	address, found := domain.ReadAddress(printed)
	if !found {
		return "", ErrNoWiFi
	}
	return address, nil
}

// AllowWiFi turns on access over Wi-Fi, then proves it by logging in there with the
// key (FR-030, FR-033). The address is remembered once it has answered.
func (c Connector) AllowWiFi(ctx context.Context, l *Link) (string, error) {
	address, err := c.WiFiAddress(ctx, l)
	if err != nil {
		return "", err
	}
	if err := l.do(ctx, func(t Tablet) error { return t.AllowWiFi(ctx) }); err != nil {
		return address, err
	}
	tablet, err := c.Dialer.WithKey(ctx, address, l.Known.Identity, l.key)
	if err != nil {
		return address, err
	}
	tablet.Close()
	c.Log.Line("the tablet answered over Wi-Fi")
	return address, c.update(l, func(k *Known) { k.Address = address })
}
