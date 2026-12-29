package keystore

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

// This file seals a key where the system keeps a small secret for the signed-in user rather than
// encrypting for them: the key's file is encrypted with the secret, which never leaves the vault
// otherwise.

// secretSize makes the encryption AES-256.
const secretSize = 32

var (
	errEmpty = errors.New("there is nothing to protect or to open")
	// errNoSecret is a vault that holds none yet.
	errNoSecret = errors.New("the vault holds no secret of InkFoundry's")
)

// vault keeps one secret for the signed-in user.
type vault interface {
	// get gives the secret; errNoSecret when there is none.
	get() ([]byte, error)
	set(secret []byte) error
}

// sealWith encrypts data with the vault's secret, which it makes first when there is none.
func sealWith(v vault, data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errEmpty
	}
	secret, err := v.get()
	if errors.Is(err, errNoSecret) {
		secret, err = newSecret(v)
	}
	if err != nil {
		return nil, err
	}
	box, err := boxOf(secret)
	if err != nil {
		return nil, err
	}
	return box.Seal(nil, nil, data, nil), nil
}

// openWith undoes sealWith, with the same vault only.
func openWith(v vault, sealed []byte) ([]byte, error) {
	secret, err := v.get()
	if err != nil {
		return nil, err
	}
	box, err := boxOf(secret)
	if err != nil {
		return nil, err
	}
	return box.Open(nil, nil, sealed, nil)
}

// newSecret reads the secret back once it is kept: a key sealed with one that was lost could
// never be opened again.
func newSecret(v vault) ([]byte, error) {
	secret := make([]byte, secretSize)
	if _, err := rand.Read(secret); err != nil {
		return nil, fmt.Errorf("make a secret: %w", err)
	}
	if err := v.set(secret); err != nil {
		return nil, err
	}
	return v.get()
}

func boxOf(secret []byte) (cipher.AEAD, error) {
	if len(secret) != secretSize {
		return nil, fmt.Errorf("the vault's secret has %d bytes, not %d", len(secret), secretSize)
	}
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}
