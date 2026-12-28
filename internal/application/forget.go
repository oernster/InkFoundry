package application

import (
	"context"
	"errors"
)

// Forget takes this computer's key off a tablet, then drops what is kept of the
// tablet (FR-027). The key itself is deleted with the last tablet that uses it.
// When the tablet cannot be reached nothing is dropped, so the window can say that
// the tablet still holds the key and offer ForgetHere (FR-028).
func (c Connector) Forget(ctx context.Context, l *Link) error {
	err := l.do(ctx, func(t Tablet) error { return t.RemoveKey(ctx, l.key.Public) })
	// A connection lost just after the key went cannot be made again with it: the
	// tablet refusing the key is what was wanted.
	if err != nil && !errors.Is(err, ErrRefused) {
		return err
	}
	l.Close()
	return c.ForgetHere(l.Known.Identity)
}

// ForgetHere drops this computer's half alone.
func (c Connector) ForgetHere(identity string) error {
	all, err := c.Known.Load()
	if err != nil {
		return err
	}
	if i := indexOf(all, identity); i >= 0 {
		all = append(all[:i:i], all[i+1:]...)
	}
	err = c.Known.Save(all)
	if len(all) == 0 {
		err = errors.Join(err, c.Keys.Delete())
	}
	c.Log.Line("a tablet was forgotten")
	return err
}
