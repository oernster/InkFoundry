package tablet

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path"

	"inkfoundry/internal/application"
)

// This file holds what changes the tablet's keys, its access and its apps. Every command may
// be run twice: a connection that is lost leaves it unknown whether the first was carried out.

// AddKey adds a line of its own, even after a last line without an end.
func (c *conn) AddKey(ctx context.Context, public string) error {
	return c.do(ctx, fill(`
set -e
umask 077
mkdir -p {folder}
touch {keys}
if ! grep -qxF -e {key} {keys}; then
    if [ -n "$(tail -c 1 {keys})" ]; then echo >> {keys}; fi
    echo {key} >> {keys}
fi`, "folder", path.Dir(c.layout.keys()), "keys", c.layout.keys(), "key", public))
}

// RemoveKey writes the list anew without the line, beside the old one, then moves it there.
func (c *conn) RemoveKey(ctx context.Context, public string) error {
	return c.do(ctx, fill(`
umask 077
[ -f {keys} ] || exit 0
grep -vxF -e {key} {keys} > {keys}.new
[ $? -le 1 ] && mv {keys}.new {keys}`, "keys", c.layout.keys(), "key", public))
}

// AllowWiFi uses reMarkable's own command for it.
func (c *conn) AllowWiFi(ctx context.Context) error { return c.do(ctx, `rm-ssh-over-wlan on`) }

// push copies a file of this computer to the tablet.
func (c *conn) push(ctx context.Context, from, to string, progress func(sent int64)) error {
	file, err := os.Open(from)
	if err != nil {
		return fmt.Errorf("read what is to be copied: %w", err)
	}
	defer func() { _ = file.Close() }()
	return c.pour(ctx, &counted{from: file, tell: progress}, to)
}

// pour writes what it reads to a file on the tablet. A copy takes as long as it must: a
// tablet that stops answering is noticed by its pulse.
func (c *conn) pour(ctx context.Context, from io.Reader, to string) error {
	const noLimit = 0
	_, err := c.run(ctx, noLimit, fill(`mkdir -p {folder} && cat > {file}`, "folder", path.Dir(to), "file", to), from)
	return err
}

type counted struct {
	from io.Reader
	sent int64
	tell func(int64)
}

func (r *counted) Read(p []byte) (int, error) {
	n, err := r.from.Read(p)
	r.sent += int64(n)
	r.tell(r.sent)
	return n, err
}

func (c *conn) Hold(ctx context.Context, id string, piece application.Piece, progress func(sent int64)) error {
	if err := checkID(id); err != nil {
		return err
	}
	return c.push(ctx, piece.Path, c.layout.held(id, "new", path.Base(piece.Name)), progress)
}

// putBack returns an app that was moved out of its place when no other took it.
const putBack = `if [ -d {held}/old ] && [ ! -e {app} ]; then mkdir -p {apps} && mv {held}/old {app}; fi`

// letGo deletes what is left of holding one app, with the folder of all held ones once it is empty.
const letGo = `
rm -rf {held} || exit 1
rmdir {holding} 2>/dev/null || true`

// Swap moves the app in place aside, the new one in, then deletes the old. The tablet does it
// in one command, which a lost connection does not stop; done again it goes on from there.
func (c *conn) Swap(ctx context.Context, id string) error {
	return c.onApp(ctx, id, `
if [ ! -d {held}/new ]; then
    `+putBack+`
    [ -d {app} ] || exit 1
    `+letGo+`
    exit 0
fi
chmod 755 {held}/new/{id} || exit 1
sync
if [ -e {app} ]; then
    rm -rf {held}/old
    mv {app} {held}/old || exit 1
fi
mkdir -p {apps}
if ! mv {held}/new {app}; then
    `+putBack+`
    exit 1
fi
sync`+letGo)
}

func (c *conn) DropHeld(ctx context.Context, id string) error {
	return c.onApp(ctx, id, putBack+` || exit 1`+letGo)
}

func (c *conn) RemoveApp(ctx context.Context, id string) error {
	return c.onApp(ctx, id, `rm -rf {app}`)
}

func (c *conn) RemoveNotes(ctx context.Context, id string) error {
	return c.onApp(ctx, id, `rm -rf {notes} {cache}`)
}

func (c *conn) RemoveSaved(ctx context.Context, id string) error {
	return c.onApp(ctx, id, `rm -rf {cache}`)
}

// onApp runs a command on the folders of one app.
func (c *conn) onApp(ctx context.Context, id, command string) error {
	if err := checkID(id); err != nil {
		return err
	}
	return c.do(ctx, fill(command, "id", id, "apps", c.layout.apps(), "app", c.layout.apps(id), "held", c.layout.held(id), "holding", c.layout.held(),
		"notes", c.layout.notes(id), "cache", c.layout.saved(id)))
}

// WriteSettings never replaces settings that are there (FR-093).
func (c *conn) WriteSettings(ctx context.Context, id string, settings []byte) error {
	has, err := c.HasSettings(ctx, id)
	if err != nil || has {
		return err
	}
	half := c.layout.settings(id) + ".new"
	if err := c.pour(ctx, bytes.NewReader(settings), half); err != nil {
		return err
	}
	return c.do(ctx, fill(`mv {half} {settings}`, "half", half, "settings", c.layout.settings(id)))
}
