package tablet

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strconv"
	"strings"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/infrastructure/pack"
)

// This file holds what is only read. The tablet's shell is BusyBox: no command here uses an
// option of the larger tools.

func (c *conn) Model(ctx context.Context) (string, error) {
	return c.line(ctx, fill(`tr -d '\000' < {model}`, "model", path.Join(c.layout.proc, "device-tree", "model")))
}

func (c *conn) Software(ctx context.Context) (string, error) {
	return c.line(ctx, fill(`sed -n 's/^IMG_VERSION="\(.*\)"$/\1/p' {release}`, "release", c.layout.osRelease))
}

func (c *conn) line(ctx context.Context, command string) (string, error) {
	said, err := c.ask(ctx, command)
	return strings.TrimSpace(said), err
}

// blockSize is the unit df and du count in with -k.
const blockSize = 1024

// FreeRoom reads the fourth column of df's last line.
func (c *conn) FreeRoom(ctx context.Context) (int64, error) {
	said, err := c.line(ctx, fill(`df -P -k {home}`, "home", c.layout.home))
	if err != nil {
		return 0, err
	}
	words := strings.Fields(said[strings.LastIndex(said, "\n")+1:])
	const available = 3
	if len(words) > available {
		if free, err := strconv.ParseInt(words[available], 10, 64); err == nil {
			return free * blockSize, nil
		}
	}
	return 0, fmt.Errorf("the tablet's free room cannot be read from %q", said)
}

// WiFiAddress gives nothing for a tablet whose wireless card is off.
func (c *conn) WiFiAddress(ctx context.Context) (string, error) {
	return c.ask(ctx, `ip -4 addr show wlan0 2>/dev/null || true`)
}

// facts reads lines of the form name=value.
func (c *conn) facts(ctx context.Context, command string) (map[string]string, error) {
	said, err := c.ask(ctx, command)
	found := map[string]string{}
	for line := range strings.Lines(said) {
		if name, value, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			found[name] = value
		}
	}
	return found, err
}

const (
	yes = "yes"
	// loaded says whether AppLoad is in the interface that runs now.
	loaded = `
pid=$(systemctl show xochitl --property=MainPID --value)
if grep -qF /appload.so {proc}/"$pid"/maps 2>/dev/null; then echo AppLoad=yes; fi
`
)

func (c *conn) Preparation(ctx context.Context) (domain.Preparation, error) {
	found, err := c.facts(ctx, fill(loaded+`
if [ -s {xovi} ] && [ -x {start} ] && [ -s {appload} ] && [ -s {table} ]; then echo installed=yes; fi
if [ -f {unit} ] && [ -f {version} ]; then echo "autostart=$(cat {version})"; fi
`, "proc", c.layout.proc,
		"xovi", c.layout.xovi("xovi.so"), "start", c.layout.xovi("start"),
		"appload", c.layout.xovi("extensions.d", "appload.so"),
		"table", c.layout.xovi("exthome", "qt-resource-rebuilder", "hashtab"),
		"unit", path.Join(c.layout.etc, "systemd", "system", "xovi-autostart.service"),
		"version", path.Join(c.layout.home, "xovi-autostart", "version")))
	return domain.Preparation{Installed: found["installed"] == yes, Running: found["AppLoad"] == yes, AutostartFor: found["autostart"]}, err
}

// Interface tells one start from the next by the process and when it began.
func (c *conn) Interface(ctx context.Context) (domain.Interface, error) {
	found, err := c.facts(ctx, fill(loaded+`
systemctl show xochitl --property=MainPID --property=ActiveState --property=ExecMainStartTimestampMonotonic
`, "proc", c.layout.proc))
	return domain.Interface{
		Start:   found["MainPID"] + "@" + found["ExecMainStartTimestampMonotonic"],
		Up:      found["ActiveState"] == "active",
		AppLoad: found["AppLoad"] == yes,
	}, err
}

// Installed reads every app's manifest. Each comes after a zero byte and its folder's name,
// neither of which a manifest can hold.
func (c *conn) Installed(ctx context.Context) (map[string]string, error) {
	said, err := c.ask(ctx, fill(`
for m in {apps}/*/`+pack.Manifest+`; do
    [ -f "$m" ] || continue
    d=${m%/*}
    printf '\000%s\n' "${d##*/}"
    cat "$m"
done`, "apps", c.layout.apps()))
	if err != nil {
		return nil, err
	}
	have := map[string]string{}
	for _, one := range strings.Split(said, "\x00")[1:] {
		id, text, _ := strings.Cut(one, "\n")
		var manifest struct {
			Version string `json:"version"`
		}
		// An app whose manifest cannot be read is there all the same, in no known version.
		_ = json.Unmarshal([]byte(text), &manifest)
		have[id] = manifest.Version
	}
	return have, nil
}

// Footprints has du add up an app's three folders. Each line holds their sizes, then the app's id; a
// line of any other form is of an app that was not measured.
func (c *conn) Footprints(ctx context.Context) (map[string]domain.Footprint, error) {
	said, err := c.ask(ctx, fill(`
for m in {apps}/*/`+pack.Manifest+`; do
    [ -f "$m" ] || continue
    d=${m%/*}
    id=${d##*/}
    for f in "$d" {saved}/"$id" {notes}/"$id"; do
        if [ -d "$f" ]; then du -sk "$f" 2>/dev/null | cut -f 1; else echo 0; fi
    done | tr '\n' ' '
    echo "$id"
done`, "apps", c.layout.apps(), "saved", c.layout.saved(), "notes", c.layout.notes()))
	takes := map[string]domain.Footprint{}
	for line := range strings.Lines(said) {
		var f domain.Footprint
		var id, more string
		if n, _ := fmt.Sscan(line, &f.App, &f.Saved, &f.Own, &id, &more); n == 4 {
			takes[id] = domain.Footprint{App: f.App * blockSize, Saved: f.Saved * blockSize, Own: f.Own * blockSize}
		}
	}
	return takes, err
}

// Open looks for a process that runs the app's own program.
func (c *conn) Open(ctx context.Context, id string) (bool, error) {
	if err := checkID(id); err != nil {
		return false, err
	}
	said, err := c.line(ctx, fill(`
for p in {proc}/[0-9]*; do
    if [ {program} -ef "$p/exe" ]; then echo yes; break; fi
done`, "proc", c.layout.proc, "program", c.layout.apps(id, id)))
	return said == yes, err
}

func (c *conn) Held(ctx context.Context, id string) (map[string]string, error) {
	if err := checkID(id); err != nil {
		return nil, err
	}
	said, err := c.ask(ctx, fill(`cd {held} 2>/dev/null && sha256sum ./* || true`, "held", c.layout.held(id, "new")))
	sums := map[string]string{}
	for line := range strings.Lines(said) {
		if sum, name, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			// A * before the name says that the file was read as it is.
			sums[path.Base(strings.TrimLeft(name, " *"))] = sum
		}
	}
	return sums, err
}

func (c *conn) HasSettings(ctx context.Context, id string) (bool, error) {
	if err := checkID(id); err != nil {
		return false, err
	}
	said, err := c.line(ctx, fill(`if [ -s {settings} ]; then echo yes; fi`, "settings", c.layout.settings(id)))
	return said == yes, err
}

// checkID keeps any word that is not an app's id out of a command: some of them delete.
func checkID(id string) error {
	if !domain.IsID(id) {
		return fmt.Errorf("%q cannot name an app", id)
	}
	return nil
}
