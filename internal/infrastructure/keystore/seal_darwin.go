package keystore

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const (
	// securityTool is the part of macOS that works on the user's keychain.
	securityTool = "/usr/bin/security"
	account      = "tablet key"
	// notFound is what the tool ends with when the keychain holds no such item.
	notFound = 44
)

// keychain is the login keychain of the signed-in user.
type keychain struct{}

func (keychain) get() ([]byte, error) {
	said, err := exec.Command(securityTool, "find-generic-password", "-s", comment, "-a", account, "-w").Output()
	var ended *exec.ExitError
	if errors.As(err, &ended) && ended.ExitCode() == notFound {
		return nil, errNoSecret
	}
	if err != nil {
		return nil, fmt.Errorf("read the keychain: %w", err)
	}
	return hex.DecodeString(strings.TrimSpace(string(said)))
}

// set hands the secret over on the tool's input: any program can read another's arguments.
func (keychain) set(secret []byte) error {
	add := exec.Command(securityTool, "-i")
	add.Stdin = strings.NewReader(fmt.Sprintf("add-generic-password -U -s %q -a %q -w %s\n", comment, account, hex.EncodeToString(secret)))
	if said, err := add.CombinedOutput(); err != nil {
		return fmt.Errorf("write to the keychain: %w: %s", err, strings.TrimSpace(string(said)))
	}
	return nil
}

func seal(data []byte) ([]byte, error)   { return sealWith(keychain{}, data) }
func open(sealed []byte) ([]byte, error) { return openWith(keychain{}, sealed) }
