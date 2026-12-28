package keystore

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func newStore(t *testing.T) Store {
	t.Helper()
	return Store{Path: filepath.Join(t.TempDir(), "key")}
}

func TestTheKeyComesBack(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	if _, found, err := s.Load(); found || err != nil {
		t.Fatalf("a store with no key gave %v, %v", found, err)
	}
	made, err := s.Create()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(made.Public, "ssh-ed25519 ") || strings.Contains(made.Public, "\n") {
		t.Errorf("the public half is not one Ed25519 line: %q", made.Public)
	}
	if _, _, _, _, err := ssh.ParseAuthorizedKey([]byte(made.Public)); err != nil {
		t.Errorf("a tablet could not read the line: %v", err)
	}
	kept, found, err := s.Load()
	if err != nil || !found || kept.Public != made.Public || !bytes.Equal(kept.Private, made.Private) {
		t.Errorf("another key came back (%v, %v)", found, err)
	}
	if err := s.Delete(); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := s.Load(); found {
		t.Error("the key outlived its deletion")
	}
}

// TestTheKeyIsNotReadable is FR-022: the file holds nothing of the private key.
func TestTheKeyIsNotReadable(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	made, err := s.Create()
	if err != nil {
		t.Fatal(err)
	}
	kept, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range bytes.Split(bytes.TrimSpace(made.Private), []byte("\n")) {
		if bytes.Contains(kept, line) {
			t.Fatalf("the file holds a line of the private key")
		}
	}
	if _, err := ssh.ParsePrivateKey(kept); err == nil {
		t.Error("the file can be used as a key")
	}
}

func TestAKeyThatCannotBeOpenedIsNoKey(t *testing.T) {
	t.Parallel()
	notAKey, err := seal([]byte("not a key"))
	if err != nil {
		t.Fatal(err)
	}
	for name, kept := range map[string][]byte{"empty": {}, "from another computer": []byte("sealed elsewhere"), "not a key": notAKey} {
		s := newStore(t)
		if err := os.WriteFile(s.Path, kept, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, found, err := s.Load(); found || err != nil {
			t.Errorf("%s: got %v, %v", name, found, err)
		}
	}
}
