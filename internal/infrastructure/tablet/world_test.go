package tablet

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"inkfoundry/internal/application"
)

const (
	password = "sample-pass"
	software = "3.29.1.0"
)

// systemctl answers for the interface and for the steps' own units. The interface is a number
// in the file pid; it holds xovi's libraries when it was started while the file hooked exists.
const systemctl = `#!/bin/bash
echo "$*" >> "$FAKE/calls"
launch() {
    n=$(( $(cat "$FAKE/pid") + 1 ))
    echo "$n" > "$FAKE/pid"
    mkdir -p "$FAKE/proc/$n"
    echo /usr/bin/xochitl > "$FAKE/proc/$n/maps"
    if [ -f "$FAKE/hooked" ]; then
        echo /home/root/xovi/xovi.so >> "$FAKE/proc/$n/maps"
        if [ -f "$FAKE/home/xovi/extensions.d/appload.so" ]; then echo /home/root/xovi/extensions.d/appload.so >> "$FAKE/proc/$n/maps"; fi
    fi
    echo active > "$FAKE/state"
}
case "$*" in
'show xochitl --property=MainPID --value') cat "$FAKE/pid" ;;
'show xochitl --property=MainPID --property'*)
    printf 'MainPID=%s\nExecMainStartTimestampMonotonic=1%s\nActiveState=%s\n' "$(cat "$FAKE/pid")" "$(cat "$FAKE/pid")" "$(cat "$FAKE/state")" ;;
'is-active --quiet xochitl') [ "$(cat "$FAKE/state")" = active ] ;;
'is-active --quiet inkfoundry-'*) kill -0 "$(cat "$FAKE/units/$3")" 2>/dev/null ;;
'stop inkfoundry-'*)
    kill -TERM "$(cat "$FAKE/units/$2")"
    while kill -0 "$(cat "$FAKE/units/$2")" 2>/dev/null; do sleep 0.05; done ;;
'stop xochitl') echo inactive > "$FAKE/state" ;;
'start xochitl') [ "$(cat "$FAKE/state")" = active ] || launch ;;
'restart xochitl') launch ;;
esac
`

// systemdRun runs a unit on its own.
const systemdRun = `#!/bin/bash
unit=${1#--unit=}
shift 2
"$@" < /dev/null > /dev/null 2>&1 &
echo $! > "$FAKE/units/$unit"
`

// interfaceProgram is the interface run for its table: it writes it, then stays up.
const interfaceProgram = `#!/bin/bash
if [ -f "$FAKE/table-dies" ]; then exit 1; fi
if [ ! -f "$FAKE/table-hangs" ]; then
    echo table > "$QMLDIFF_HASHTAB_CREATE"
    echo "[qmldiff]: Hashtab saved to $QMLDIFF_HASHTAB_CREATE"
fi
exec sleep 20
`

const (
	journal    = "Loaded external AppLoad hooks in main UI\n"
	startXovi  = "#!/bin/bash\ntouch \"$FAKE/hooked\"\nsystemctl restart xochitl\n"
	stockXovi  = "#!/bin/bash\nrm -f \"$FAKE/hooked\"\nsystemctl restart xochitl\n"
	allowsWiFi = "#!/bin/bash\necho \"$*\" > \"$FAKE/wifi\"\n"
	address    = "#!/bin/bash\necho '    inet 192.168.1.50/24 brd 192.168.1.255 scope global wlan0'\n"
)

// records is a log that is read while others write to it.
type records struct {
	mu    sync.Mutex
	lines []string
}

func (r *records) Line(words string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, words)
}

func (r *records) all() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.lines, "\n")
}

// world is a server laid out as a Paper Pro fresh from developer mode, with a dialer to it.
type world struct {
	*server
	dialer *Dialer
	log    *records
}

func newWorld(t *testing.T) *world {
	t.Helper()
	s := &server{t: t, root: t.TempDir(), shell: bash(t), signer: newSigner(t), password: password, lines: map[net.Conn]bool{}}
	w := &world{server: s, log: &records{}}
	for name, body := range map[string]string{
		"bin/systemctl": systemctl, "bin/systemd-run": systemdRun, "bin/rm-ssh-over-wlan": allowsWiFi, "bin/ip": address,
		"bin/journalctl": "#!/bin/bash\ncat \"$FAKE/journal\"\n", "xochitl": interfaceProgram, "journal": journal,
		"pid": "100\n", "state": "active\n", "proc/100/maps": "/usr/bin/xochitl\n",
		"proc/device-tree/model": "reMarkable Ferrari\x00", "os-release": "NAME=\"Sample\"\nIMG_VERSION=\"" + software + "\"\n",
		"power/wake_lock": "", "power/wake_unlock": "", "home/kept": "", "units/none": "", "etc/none": "",
	} {
		w.put(name, body)
	}
	at := inShell(s.root)
	l := layout{
		home: at + "/home", work: at + "/work", etc: at + "/etc", proc: at + "/proc", power: at + "/power", runUnits: at + "/run",
		osRelease: at + "/os-release", xochitl: at + "/xochitl", tick: "0.05", tableLooks: 40, watchLooks: 3,
	}
	w.dialer = &Dialer{log: w.log, layout: l, pulse: steady(), reach: s.listen()}
	return w
}

func (w *world) path(name string) string { return filepath.Join(w.root, filepath.FromSlash(name)) }

func (w *world) put(name, body string) {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(w.path(name)), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(w.path(name), []byte(body), 0o755); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) read(name string) string {
	body, _ := os.ReadFile(w.path(name))
	return string(body)
}

func (w *world) has(name string) bool {
	_, err := os.Stat(w.path(name))
	return err == nil
}

// open logs in with the password.
func (w *world) open() application.Tablet {
	w.t.Helper()
	tablet, err := w.dialer.WithPassword(w.t.Context(), "tablet", w.identity(), password)
	if err != nil {
		w.t.Fatalf("logging in: %v", err)
	}
	w.t.Cleanup(tablet.Close)
	return tablet
}

func newKey(t *testing.T) application.Key {
	t.Helper()
	secret := newSecret(t)
	block, err := ssh.MarshalPrivateKey(secret, "")
	must(t, err)
	signer, err := ssh.NewSignerFromKey(secret)
	must(t, err)
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
	return application.Key{Public: line + " InkFoundry", Private: pem.EncodeToMemory(block)}
}

// archive packs files, given as name to contents. It gives the archive's path.
func archive(t *testing.T, files map[string]string) string {
	t.Helper()
	var packed bytes.Buffer
	squeeze := gzip.NewWriter(&packed)
	w := tar.NewWriter(squeeze)
	for name, body := range files {
		must(t, w.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(body))}))
		_, err := w.Write([]byte(body))
		must(t, err)
	}
	must(t, w.Close())
	must(t, squeeze.Close())
	return local(t, packed.String())
}

// local saves a file on this computer.
func local(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file")
	must(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func xoviArchive(t *testing.T) string {
	return archive(t, map[string]string{
		"xovi/xovi.so": "xovi", "xovi/start": startXovi, "xovi/stock": stockXovi,
		"xovi/extensions.d/qt-resource-rebuilder.so": "rebuilder", "xovi/inactive-extensions/xovi-message-broker.so": "broker",
	})
}

func apploadArchive(t *testing.T) string {
	return archive(t, map[string]string{"appload.so": "appload", "shims/qtfb-shim.so": "shim"})
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// patience is long: a step is hundreds of small programs, slow to start while the computer is busy.
const patience = time.Minute

// eventually waits for something that another goroutine brings about.
func eventually(t *testing.T, what string, so func() bool) {
	t.Helper()
	for end := time.Now().Add(patience); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if so() {
			return
		}
	}
	t.Fatalf("it never came about that %s", what)
}
