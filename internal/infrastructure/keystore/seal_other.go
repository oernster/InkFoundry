//go:build !windows && !darwin

package keystore

import "errors"

// errNoSeal stops a key from ever being kept unprotected: InkFoundry runs on
// Windows and macOS only so far.
var errNoSeal = errors.New("this system's protection for keys is not supported yet")

func seal([]byte) ([]byte, error) { return nil, errNoSeal }
func open([]byte) ([]byte, error) { return nil, errNoSeal }
