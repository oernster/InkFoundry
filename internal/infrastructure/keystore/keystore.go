// Package keystore keeps this computer's own key to its tablets, sealed so that only
// the signed-in user's account can open it (FR-020, FR-022).
package keystore

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"

	"inkfoundry/internal/application"
	"inkfoundry/internal/infrastructure/files"
)

// comment ends the line a tablet keeps, so its owner can tell what the key is for.
const comment = "InkFoundry"

// Store is the sealed key's file.
type Store struct{ Path string }

// Load opens the key. A file this account cannot open, as after a move from another
// computer, counts as no key: the tablet's password is asked for and a new key made.
func (s Store) Load() (application.Key, bool, error) {
	sealed, found, err := files.Read(s.Path)
	if err != nil || !found {
		return application.Key{}, false, err
	}
	private, err := open(sealed)
	if err != nil {
		return application.Key{}, false, nil
	}
	key, err := keyOf(private)
	if err != nil {
		return application.Key{}, false, nil
	}
	return key, true, nil
}

// Create makes a new Ed25519 key and keeps it.
func (s Store) Create() (application.Key, error) {
	_, secret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return application.Key{}, fmt.Errorf("make a key: %w", err)
	}
	block, err := ssh.MarshalPrivateKey(secret, comment)
	if err != nil {
		return application.Key{}, fmt.Errorf("write the key: %w", err)
	}
	private := pem.EncodeToMemory(block)
	key, err := keyOf(private)
	if err != nil {
		return application.Key{}, err
	}
	sealed, err := seal(private)
	if err != nil {
		return application.Key{}, fmt.Errorf("protect the key: %w", err)
	}
	return key, files.Write(s.Path, sealed)
}

// Delete wipes the key.
func (s Store) Delete() error { return files.Delete(s.Path) }

func keyOf(private []byte) (application.Key, error) {
	signer, err := ssh.ParsePrivateKey(private)
	if err != nil {
		return application.Key{}, fmt.Errorf("read the key: %w", err)
	}
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
	return application.Key{Public: line + " " + comment, Private: private}, nil
}
