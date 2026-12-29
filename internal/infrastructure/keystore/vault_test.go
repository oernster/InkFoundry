package keystore

import (
	"bytes"
	"errors"
	"testing"
)

var errLocked = errors.New("locked")

// pocket is a vault in memory. It can be locked; it can also lose what it is given.
type pocket struct {
	secret []byte
	locked bool
	loses  bool
}

func (p *pocket) get() ([]byte, error) {
	if p.locked {
		return nil, errLocked
	}
	if p.secret == nil {
		return nil, errNoSecret
	}
	return p.secret, nil
}

func (p *pocket) set(secret []byte) error {
	if !p.loses {
		p.secret = bytes.Clone(secret)
	}
	return nil
}

// TestAVaultSealsAKey is FR-022 where the system keeps a secret for the user.
func TestAVaultSealsAKey(t *testing.T) {
	t.Parallel()
	private := []byte("the private half of a key")
	mine := &pocket{}
	sealed, err := sealWith(mine, private)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, private) || bytes.Contains(sealed, mine.secret) {
		t.Error("the sealed key can be read")
	}
	secret := bytes.Clone(mine.secret)
	if _, err := sealWith(mine, private); err != nil || !bytes.Equal(secret, mine.secret) {
		t.Errorf("a second key changed the secret of the first (%v)", err)
	}
	if got, err := openWith(mine, sealed); err != nil || !bytes.Equal(got, private) {
		t.Errorf("got %q, %v", got, err)
	}

	other := &pocket{}
	if _, err := sealWith(other, private); err != nil {
		t.Fatal(err)
	}
	if _, err := openWith(other, sealed); err == nil {
		t.Error("another user's vault opened it")
	}
	sealed[len(sealed)-1]++
	if _, err := openWith(mine, sealed); err == nil {
		t.Error("an altered key was opened")
	}
}

func TestAVaultThatFails(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		vault *pocket
		data  string
		want  error
	}{
		"nothing to seal":            {&pocket{}, "", errEmpty},
		"a locked vault":             {&pocket{locked: true}, "key", errLocked},
		"a vault that keeps nothing": {&pocket{loses: true}, "key", errNoSecret},
	} {
		if sealed, err := sealWith(c.vault, []byte(c.data)); sealed != nil || !errors.Is(err, c.want) {
			t.Errorf("%s: got %q, %v", name, sealed, err)
		}
	}
	if _, err := sealWith(&pocket{secret: []byte("short")}, []byte("key")); err == nil {
		t.Error("a secret of another length was used")
	}
	if _, err := openWith(&pocket{}, []byte("sealed")); !errors.Is(err, errNoSecret) {
		t.Errorf("got %v", err)
	}
}
