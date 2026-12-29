// Package standin holds a tablet, a network and the stores of a computer that exist only in
// memory. They keep state and refuse what a real one would refuse, so a service that does
// things in the wrong order fails here before it meets a tablet. Only tests use it.
package standin

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// StepTime is how long each step takes on the stand-in's clock.
const StepTime = 10 * time.Second

// ErrOrder is a step or a call whose ground was not laid.
var ErrOrder = errors.New("the stand-in was asked out of order")

// Tablet is the device itself. Connections to it come and go.
type Tablet struct {
	mu    sync.Mutex
	clock *Clock

	Identity string
	Model    string
	Software string
	Password string
	Keys     []string

	WiFiOn      bool
	WiFiPrinted string
	Free        int64

	// Xovi, AppLoad and Table are the files of a preparation; Autostart is the
	// software the service was set up for.
	Xovi, AppLoad, Table bool
	Autostart            string
	// Hooked is true while AppLoad is loaded in the interface; Start counts its starts.
	Hooked bool
	Down   bool
	Start  int

	// Apps, Held, Notes and Settings go by the app's id. An app is its files, name to sum.
	Apps     map[string]map[string]string
	HeldApps map[string]map[string]string
	Notes    map[string]string
	Settings map[string]string
	OpenApps map[string]bool
	// Takes is what an app takes, by its id; one that is not named takes Usual.
	Takes map[string]domain.Footprint

	// Fails and Hangs name steps that end badly or never.
	Fails map[application.Step]bool
	Hangs map[application.Step]bool
	// CrashAfter, when set, restarts the interface that long after AppLoad was started.
	CrashAfter time.Duration

	// Before and After are called round a method by its name. An error from one is the
	// method's; ErrLost ends the connection, before the method's effect or after it.
	Before, After map[string]func() error

	sent    map[application.Part]string
	steps   map[string]*running
	started time.Time
	journal []string
	open    int
}

type running struct {
	step application.Step
	ends time.Time
	so   application.Outcome
}

// NewTablet is a Paper Pro fresh from developer mode.
func NewTablet(clock *Clock) *Tablet {
	return &Tablet{
		clock: clock, Identity: "SHA256:tablet", Model: "reMarkable Ferrari", Software: "3.29.1.0", Password: "sample-pass",
		WiFiPrinted: "3: wlan0: <UP>\n    inet 192.168.1.50/24 brd 192.168.1.255 scope global wlan0",
		Free:        45_000_000_000,
		Apps:        map[string]map[string]string{}, HeldApps: map[string]map[string]string{},
		Notes: map[string]string{}, Settings: map[string]string{}, OpenApps: map[string]bool{}, Takes: map[string]domain.Footprint{},
		Fails: map[application.Step]bool{}, Hangs: map[application.Step]bool{},
		Before: map[string]func() error{}, After: map[string]func() error{},
		sent: map[application.Part]string{}, steps: map[string]*running{},
	}
}

// Prepared makes it a tablet that was prepared before, with AppLoad running.
func (d *Tablet) Prepared() *Tablet {
	d.Xovi, d.AppLoad, d.Table, d.Hooked, d.Autostart = true, true, true, true, d.Software
	return d
}

// Give puts an app on the tablet, open to nobody, with a note.
func (d *Tablet) Give(id, version string) {
	d.Apps[id] = Files(id, version)
	d.Notes[id] = "a note in " + id
}

// Journal is everything that changed the tablet, in order.
func (d *Tablet) Journal() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.journal)
}

// Connections is how many are open.
func (d *Tablet) Connections() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.open
}

func (d *Tablet) note(words ...string) { d.journal = append(d.journal, strings.Join(words, " ")) }

// settle brings the tablet up to the present: steps that have run their time end and an
// interface that is due to crash does.
func (d *Tablet) settle() {
	now := d.clock.Now()
	for _, r := range d.steps {
		if r.so != application.OutcomeRunning || now.Before(r.ends) || d.Hangs[r.step] {
			continue
		}
		r.so = application.OutcomeFailed
		if !d.Fails[r.step] && d.effect(r.step) == nil {
			r.so = application.OutcomeDone
		}
	}
	if d.CrashAfter > 0 && d.Hooked && now.Sub(d.started) >= d.CrashAfter {
		d.Start++
		d.started = now
	}
}

// effect is what a step does, refusing one that comes too early.
func (d *Tablet) effect(step application.Step) error {
	need := func(all ...bool) error {
		if slices.Contains(all, false) {
			return ErrOrder
		}
		return nil
	}
	var err error
	switch step {
	case application.StepStock:
		d.Hooked = false
		d.Down = false
		d.Start++
	case application.StepXovi:
		if err = need(!d.Hooked, d.sent[application.PartXovi] != ""); err == nil {
			d.Xovi, d.Table = true, false
		}
	case application.StepAppLoad:
		if err = need(!d.Hooked, d.Xovi, d.sent[application.PartAppLoad] != ""); err == nil {
			d.AppLoad, d.Table = true, false
		}
	case application.StepTable:
		if err = need(!d.Hooked, d.Xovi, d.AppLoad); err == nil {
			d.Table = true
		}
	case application.StepStart:
		if err = need(d.Xovi, d.AppLoad, d.Table); err == nil {
			d.Hooked = true
			d.Start++
			d.started = d.clock.Now()
		}
	case application.StepAutostart:
		if err = need(d.Hooked); err == nil {
			d.Autostart = d.Software
		}
	case application.StepRemoveAutostart:
		d.Autostart = ""
	case application.StepRemoveXovi:
		// Files in use by the interface must never go; the apps live under xovi.
		if err = need(!d.Hooked, d.Autostart == ""); err == nil {
			d.Xovi, d.AppLoad, d.Table = false, false, false
			clear(d.Apps)
		}
	}
	return err
}

// Files are the files of one version of an app.
func Files(id, version string) map[string]string {
	files := map[string]string{}
	for _, name := range []string{id, "icon.png", manifest} {
		files[name] = name + "@" + version
	}
	return files
}

const manifest = "external.manifest.json"

func versionOf(files map[string]string) string {
	_, version, _ := strings.Cut(files[manifest], "@")
	return version
}

// Version is the app's on the tablet; empty when it is not there.
func (d *Tablet) Version(id string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return versionOf(d.Apps[id])
}

// conn is one connection.
type conn struct {
	d    *Tablet
	gone bool
}

func (d *Tablet) connect() application.Tablet {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.open++
	return &conn{d: d}
}

func (c *conn) Close() {
	c.d.mu.Lock()
	defer c.d.mu.Unlock()
	if !c.gone {
		c.gone = true
		c.d.open--
	}
}

// do runs one method: its effect under the lock, the hooks round it outside.
func (c *conn) do(ctx context.Context, name string, effect func(d *Tablet) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.gone {
		return application.ErrLost
	}
	hook := func(hooks map[string]func() error) error {
		if hooks[name] == nil {
			return nil
		}
		err := hooks[name]()
		if errors.Is(err, application.ErrLost) {
			c.Close()
		}
		return err
	}
	if err := hook(c.d.Before); err != nil {
		return err
	}
	c.d.mu.Lock()
	c.d.settle()
	err := effect(c.d)
	c.d.mu.Unlock()
	if err != nil {
		return err
	}
	return hook(c.d.After)
}

func read[T any](ctx context.Context, c *conn, name string, from func(d *Tablet) T) (T, error) {
	var got T
	err := c.do(ctx, name, func(d *Tablet) error { got = from(d); return nil })
	return got, err
}

func (c *conn) Model(ctx context.Context) (string, error) {
	return read(ctx, c, "Model", func(d *Tablet) string { return d.Model })
}

func (c *conn) Software(ctx context.Context) (string, error) {
	return read(ctx, c, "Software", func(d *Tablet) string { return d.Software })
}

func (c *conn) FreeRoom(ctx context.Context) (int64, error) {
	return read(ctx, c, "FreeRoom", func(d *Tablet) int64 { return d.Free })
}

func (c *conn) AddKey(ctx context.Context, public string) error {
	return c.do(ctx, "AddKey", func(d *Tablet) error {
		if !slices.Contains(d.Keys, public) {
			d.Keys = append(d.Keys, public)
			d.note("key added")
		}
		return nil
	})
}

func (c *conn) RemoveKey(ctx context.Context, public string) error {
	return c.do(ctx, "RemoveKey", func(d *Tablet) error {
		d.Keys = slices.DeleteFunc(d.Keys, func(k string) bool { return k == public })
		d.note("key removed")
		return nil
	})
}

func (c *conn) WiFiAddress(ctx context.Context) (string, error) {
	return read(ctx, c, "WiFiAddress", func(d *Tablet) string { return d.WiFiPrinted })
}

func (c *conn) AllowWiFi(ctx context.Context) error {
	return c.do(ctx, "AllowWiFi", func(d *Tablet) error {
		d.WiFiOn = true
		d.note("Wi-Fi access on")
		return nil
	})
}

func (c *conn) Preparation(ctx context.Context) (domain.Preparation, error) {
	return read(ctx, c, "Preparation", func(d *Tablet) domain.Preparation {
		return domain.Preparation{Installed: d.Xovi && d.AppLoad, Running: d.Hooked, AutostartFor: d.Autostart}
	})
}

func (c *conn) Installed(ctx context.Context) (map[string]string, error) {
	return read(ctx, c, "Installed", func(d *Tablet) map[string]string {
		have := map[string]string{}
		for id, files := range d.Apps {
			have[id] = versionOf(files)
		}
		return have
	})
}

// Usual is what an app takes on the stand-in.
var Usual = domain.Footprint{App: 20_000_000, Saved: 3_000_000, Own: 40_000}

func (d *Tablet) takes(id string) domain.Footprint {
	if own, named := d.Takes[id]; named {
		return own
	}
	return Usual
}

func (c *conn) Footprints(ctx context.Context) (map[string]domain.Footprint, error) {
	return read(ctx, c, "Footprints", func(d *Tablet) map[string]domain.Footprint {
		takes := map[string]domain.Footprint{}
		for id := range d.Apps {
			takes[id] = d.takes(id)
		}
		return takes
	})
}

func (c *conn) Held(ctx context.Context, id string) (map[string]string, error) {
	return read(ctx, c, "Held", func(d *Tablet) map[string]string { return maps.Clone(d.HeldApps[id]) })
}

func (c *conn) Open(ctx context.Context, id string) (bool, error) {
	return read(ctx, c, "Open", func(d *Tablet) bool { return d.OpenApps[id] })
}

func (c *conn) HasSettings(ctx context.Context, id string) (bool, error) {
	return read(ctx, c, "HasSettings", func(d *Tablet) bool { return d.Settings[id] != "" })
}
