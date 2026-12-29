package standin

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// Clock moves only when somebody sleeps on it.
type Clock struct {
	mu  sync.Mutex
	now time.Time
	// Woke is called after each sleep, for a test to change the world meanwhile.
	Woke func(slept time.Duration)
	// Err, when set, is what every sleep ends in.
	Err error
}

// NewClock starts at a fixed time.
func NewClock() *Clock { return &Clock{now: time.Unix(0, 0)} }

// Now is the clock's time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Sleep moves the clock on at once.
func (c *Clock) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
	if c.Woke != nil {
		c.Woke(d)
	}
	if c.Err != nil {
		return c.Err
	}
	return ctx.Err()
}

// Network is every address that answers.
type Network struct {
	mu      sync.Mutex
	devices map[string]*Tablet
	journal []string
	// Fail names a dialer's method that ends in an error.
	Fail map[string]error
	Nets []netip.Prefix
}

// NewNetwork has the devices given, by address.
func NewNetwork(devices map[string]*Tablet) *Network {
	return &Network{devices: devices, Fail: map[string]error{}, Nets: []netip.Prefix{netip.MustParsePrefix("192.168.1.7/24")}}
}

// Put places a device at an address; nil takes it away.
func (n *Network) Put(address string, d *Tablet) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.devices[address] = d
}

// Journal is every login that was tried, as "how address".
func (n *Network) Journal() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return slices.Clone(n.journal)
}

// Own is this computer's local networks.
func (n *Network) Own() ([]netip.Prefix, error) { return n.Nets, n.Fail["Own"] }

func (n *Network) reach(ctx context.Context, how, address string) (*Tablet, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if err := n.Fail[how]; err != nil {
		return nil, err
	}
	d := n.devices[address]
	if d == nil || address != domain.CableAddress && !d.WiFiOn {
		return nil, application.ErrNoAnswer
	}
	return d, nil
}

// Identity shows the device's host key.
func (n *Network) Identity(ctx context.Context, address string) (string, error) {
	d, err := n.reach(ctx, "Identity", address)
	if err != nil {
		return "", err
	}
	return d.Identity, nil
}

// login lets in whoever the device accepts; a stranger is sent nothing.
func (n *Network) login(ctx context.Context, how, address, identity string, accepts func(*Tablet) bool) (application.Tablet, error) {
	d, err := n.reach(ctx, how, address)
	if err != nil {
		return nil, err
	}
	if d.Identity != identity {
		return nil, application.ErrStranger
	}
	n.mu.Lock()
	n.journal = append(n.journal, how+" "+address)
	n.mu.Unlock()
	d.mu.Lock()
	accepted := accepts(d)
	d.mu.Unlock()
	if !accepted {
		return nil, application.ErrRefused
	}
	return d.connect(), nil
}

// WithKey logs in with a key the device lists.
func (n *Network) WithKey(ctx context.Context, address, identity string, key application.Key) (application.Tablet, error) {
	return n.login(ctx, "WithKey", address, identity, func(d *Tablet) bool { return slices.Contains(d.Keys, key.Public) })
}

// WithPassword logs in with the device's password.
func (n *Network) WithPassword(ctx context.Context, address, identity, password string) (application.Tablet, error) {
	return n.login(ctx, "WithPassword", address, identity, func(d *Tablet) bool { return d.Password == password })
}

// Keys is the store of this computer's key.
type Keys struct {
	Key   *application.Key
	Made  int
	Fail  map[string]error
	Wiped bool
}

// Load gives the key, if there is one.
func (k *Keys) Load() (application.Key, bool, error) {
	if k.Key == nil {
		return application.Key{}, false, k.Fail["Load"]
	}
	return *k.Key, true, k.Fail["Load"]
}

// Create makes a new one.
func (k *Keys) Create() (application.Key, error) {
	if err := k.Fail["Create"]; err != nil {
		return application.Key{}, err
	}
	k.Made++
	k.Key = &application.Key{Public: fmt.Sprintf("ssh-ed25519 key%d", k.Made), Private: []byte("private")}
	return *k.Key, nil
}

// Delete wipes it.
func (k *Keys) Delete() error {
	k.Key, k.Wiped = nil, true
	return k.Fail["Delete"]
}

// Known is the record of tablets.
type Known struct {
	All  []application.Known
	Fail map[string]error
}

// Load gives a copy of the record.
func (k *Known) Load() ([]application.Known, error) { return slices.Clone(k.All), k.Fail["Load"] }

// Save replaces it.
func (k *Known) Save(all []application.Known) error {
	if err := k.Fail["Save"]; err != nil {
		return err
	}
	k.All = slices.Clone(all)
	return nil
}

// Downloads is the internet and the folder it is fetched to.
type Downloads struct {
	// Altered are addresses whose file is not the published one.
	Altered map[string]bool
	Fail    map[string]error
	// Fetching is called as each file is asked for.
	Fetching func(url string)
	Fetched  []string
	Folder   []string
}

// Fetch gives a file's address as its path.
func (d *Downloads) Fetch(ctx context.Context, f domain.File, progress func(int64)) (string, string, error) {
	if d.Fetching != nil {
		d.Fetching(f.URL)
	}
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	if err := d.Fail[f.URL]; err != nil {
		return "", "", err
	}
	// Twice, as when the last bytes come alone.
	progress(f.Size)
	progress(f.Size)
	d.Fetched, d.Folder = append(d.Fetched, f.URL), append(d.Folder, f.URL)
	if d.Altered[f.URL] {
		return f.URL, "altered", nil
	}
	return f.URL, f.SHA256, nil
}

// Unpack reads the version out of the address, ".../id/version".
func (d *Downloads) Unpack(path, id string) ([]application.Piece, error) {
	if err := d.Fail["Unpack "+path]; err != nil {
		return nil, err
	}
	version := path[strings.LastIndex(path, "/")+1:]
	var pieces []application.Piece
	for name, sum := range Files(id, version) {
		pieces = append(pieces, application.Piece{Name: name, Path: path + "/" + name, Size: 1, SHA256: sum})
	}
	return pieces, nil
}

// Clear empties the folder.
func (d *Downloads) Clear() error {
	d.Folder = nil
	return d.Fail["Clear"]
}

// Log keeps every line.
type Log struct{ Lines []string }

// Line adds one.
func (l *Log) Line(words string) { l.Lines = append(l.Lines, words) }

// Catalogue is a published catalogue or the reason there is none.
type Catalogue struct {
	Published domain.Catalogue
	Err       error
}

// Fetch gives it.
func (c Catalogue) Fetch(context.Context) (domain.Catalogue, error) { return c.Published, c.Err }

// Releases is InkFoundry's own newest release or the reason it cannot be asked for.
type Releases struct {
	Published domain.Release
	Err       error
}

// Newest gives it.
func (r Releases) Newest(context.Context) (domain.Release, error) { return r.Published, r.Err }

// Places answers a lookup by what was typed.
type Places map[string][]application.Place

// Find gives the places.
func (p Places) Find(_ context.Context, typed string) ([]application.Place, error) {
	return p[typed], nil
}

// Place is one that is found, with its settings or the reason there are none.
func Place(label, settings string, err error) application.Place {
	return application.Place{Label: label, Settings: func(context.Context) ([]byte, error) { return []byte(settings), err }}
}

// Program is InkFoundry's own file.
type Program struct {
	Fail map[string]error
	// Done is what was done to it, in order.
	Done []string
}

// Replace notes what took its place.
func (p *Program) Replace(path string) error { return p.do("Replace", "replaced by "+path) }

// Reopen notes that it was started.
func (p *Program) Reopen() error { return p.do("Reopen", "reopened") }

func (p *Program) do(what, done string) error {
	if err := p.Fail[what]; err != nil {
		return err
	}
	p.Done = append(p.Done, done)
	return nil
}
