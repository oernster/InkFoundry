package keystore

import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// systemVault is the keyring of the signed-in user's desktop, asked over the Secret Service that
// GNOME, KDE and others offer. A desktop without one keeps no key, which is said.
type systemVault struct{}

func (systemVault) get() ([]byte, error) {
	kept, err := keyring.Get(comment, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil, errNoSecret
	}
	if err != nil {
		return nil, fmt.Errorf("read the keyring of your desktop: %w", err)
	}
	return hex.DecodeString(kept)
}

func (systemVault) set(secret []byte) error {
	if err := keyring.Set(comment, account, hex.EncodeToString(secret)); err != nil {
		return fmt.Errorf("write to the keyring of your desktop: %w", err)
	}
	return nil
}
