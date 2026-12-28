package structural

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// These tests hold the source to what REQUIREMENTS.md says of the network (NFR-SEC-001,
// NFR-PRIV-001). They read this repository alone: what a library does by itself is not seen.

// reachers are the folders that may open a connection, each with what it is for.
var reachers = map[string]string{
	"internal/infrastructure/tablet":  "the tablet, over SSH",
	"internal/infrastructure/web":     "the catalogue, the downloads and the place lookup, over HTTPS",
	"internal/infrastructure/machine": "this computer's own addresses, read and never dialled",
}

// roots are the packages that open connections; names are those below them that only read a form.
var (
	roots = []string{"net", "crypto/tls", "golang.org/x/crypto/ssh", "golang.org/x/net", "remarkablepro-common/infrastructure"}
	names = map[string]bool{"net/url": true, "net/netip": true}
	// keysOnly may use the SSH library for the form of a key.
	keysOnly = "internal/infrastructure/keystore"
)

func folderOf(t *testing.T, file string) string {
	t.Helper()
	rel, err := filepath.Rel(root, filepath.Dir(file))
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(rel)
}

func TestWhoMayReachTheNetwork(t *testing.T) {
	t.Parallel()
	for _, f := range sources(t, ".") {
		folder := folderOf(t, f)
		if reachers[folder] != "" {
			continue
		}
		for _, p := range imports(t, f) {
			for _, r := range roots {
				if (p == r || strings.HasPrefix(p, r+"/")) && !names[p] && (folder != keysOnly || p != "golang.org/x/crypto/ssh") {
					t.Errorf("%s imports %s; only %d folders may reach the network", f, p, len(reachers))
				}
			}
		}
	}
}

func TestNothingListensNorTrustsAnyone(t *testing.T) {
	t.Parallel()
	never := regexp.MustCompile(`\.Listen(TCP|UDP|Packet|Config|AndServe\w*|Unix)?\b|InsecureIgnoreHostKey|InsecureSkipVerify|ssh\.Dial\(`)
	for _, f := range sources(t, ".") {
		if found := never.FindString(contents(t, f)); found != "" {
			t.Errorf("%s uses %s", f, found)
		}
	}
	dials := regexp.MustCompile(`ssh\.Dial\(|DialContext\(|DialTimeout\(`)
	for _, f := range sources(t, "internal/infrastructure/machine") {
		if found := dials.FindString(contents(t, f)); found != "" {
			t.Errorf("%s uses %s", f, found)
		}
	}
}

// TestTheAutostartIsTheSharedOne compares the copy InkFoundry carries with its home in
// reMarkablePro-common, where that repository is beside this one.
func TestTheAutostartIsTheSharedOne(t *testing.T) {
	t.Parallel()
	home := filepath.Join(root, "..", "reMarkablePro-common", "autostart")
	if _, err := os.Stat(home); err != nil {
		t.Skip("reMarkablePro-common is not beside this repository")
	}
	for _, name := range []string{"install.sh", "start.sh", "xovi-autostart.service"} {
		var texts [][]byte
		for _, folder := range []string{home, filepath.Join(root, "internal", "infrastructure", "tablet", "autostart")} {
			text, err := os.ReadFile(filepath.Join(folder, name))
			if err != nil {
				t.Fatal(err)
			}
			texts = append(texts, bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n")))
		}
		if !bytes.Equal(texts[0], texts[1]) {
			t.Errorf("%s differs from the one in reMarkablePro-common", name)
		}
	}
}
