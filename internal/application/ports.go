// Package application holds what InkFoundry does, one service for each part of a
// visit. It reaches the tablet, the disk and the network only through the
// interfaces in this file, so every action runs in a test with no window.
package application

import (
	"context"
	"net/netip"
	"time"

	"inkfoundry/internal/domain"
)

// Clock tells the time and waits.
type Clock interface {
	Now() time.Time
	// Sleep waits, giving the context's error when that ends first.
	Sleep(ctx context.Context, d time.Duration) error
}

// Dialer reaches devices over SSH.
type Dialer interface {
	// Identity reads a device's host key. It sends no name, key or password;
	// ErrNoAnswer when nothing answers.
	Identity(ctx context.Context, address string) (string, error)
	// WithKey and WithPassword log in to the device with that identity:
	// ErrStranger, before anything is sent, when it shows another; ErrRefused
	// when it does not accept the key or the password.
	WithKey(ctx context.Context, address, identity string, key Key) (Tablet, error)
	WithPassword(ctx context.Context, address, identity, password string) (Tablet, error)
}

// Key is this computer's own key to its tablets.
type Key struct {
	// Public is the line a tablet keeps in authorized_keys.
	Public string
	// Private is never logged nor shown.
	Private []byte
}

// KeyStore keeps the key, protected by the signed-in user's account.
type KeyStore interface {
	Load() (key Key, found bool, err error)
	Create() (Key, error)
	Delete() error
}

// Known is a tablet this computer has met.
type Known struct {
	Identity string
	// Address is where it last answered over Wi-Fi; empty when it never has.
	Address string
	// PreparedFor is the software it ran when it was prepared.
	PreparedFor string
}

// KnownStore keeps the known tablets, the last one met first.
type KnownStore interface {
	Load() ([]Known, error)
	Save([]Known) error
}

// Networks tells this computer's own addresses on its local networks.
type Networks interface {
	Own() ([]netip.Prefix, error)
}

// Tablet is one open connection. Any method gives ErrLost when the connection
// has gone. It keeps the tablet from sleeping while it is open.
type Tablet interface {
	Model(ctx context.Context) (string, error)
	Software(ctx context.Context) (string, error)
	FreeRoom(ctx context.Context) (int64, error)
	Close()
	KeyHolder
	WiFi
	Steps
	Apps
}

// KeyHolder is the tablet's list of keys it accepts.
type KeyHolder interface {
	// AddKey adds one line unless it is there; every other line stays.
	AddKey(ctx context.Context, public string) error
	RemoveKey(ctx context.Context, public string) error
}

// WiFi is the tablet's wireless side.
type WiFi interface {
	// WiFiAddress is what the tablet prints of its wireless address.
	WiFiAddress(ctx context.Context) (string, error)
	// AllowWiFi turns on SSH over Wi-Fi.
	AllowWiFi(ctx context.Context) error
}

// Steps changes the tablet's own interface. The tablet runs each step by itself:
// a connection that is lost does not stop it.
type Steps interface {
	Preparation(ctx context.Context) (domain.Preparation, error)
	Interface(ctx context.Context) (domain.Interface, error)
	// Send puts a downloaded file where the steps expect it.
	Send(ctx context.Context, part Part, path string) error
	// Begin starts a step. The run tells one run from another, so an outcome
	// kept from an earlier one is never taken for this one's.
	Begin(ctx context.Context, run string, step Step) error
	Outcome(ctx context.Context, run string, step Step) (Outcome, error)
	// Abandon stops a step that takes too long.
	Abandon(ctx context.Context, run string, step Step) error
}

// Part is one of the two files a preparation needs.
type Part string

const (
	PartXovi    Part = "xovi"
	PartAppLoad Part = "AppLoad"
)

// Step is one change to the tablet's own interface.
type Step string

const (
	StepStock           Step = "stock"
	StepXovi            Step = "xovi"
	StepAppLoad         Step = "appload"
	StepTable           Step = "table"
	StepStart           Step = "start"
	StepAutostart       Step = "autostart"
	StepRemoveAutostart Step = "remove-autostart"
	StepRemoveXovi      Step = "remove-xovi"
)

// Outcome is how far a step has come.
type Outcome int

const (
	// OutcomeNone is a step that was never begun in this run.
	OutcomeNone Outcome = iota
	OutcomeRunning
	OutcomeDone
	OutcomeFailed
)

// Apps is the folder of apps on the tablet, with their notes.
type Apps interface {
	// Installed gives each app's version by its id.
	Installed(ctx context.Context) (map[string]string, error)
	// Footprints measures what each app takes, by its id. One that cannot be measured is left out.
	Footprints(ctx context.Context) (map[string]domain.Footprint, error)
	// Open tells whether an app is open.
	Open(ctx context.Context, id string) (bool, error)
	// Hold copies a file into the app's holding folder; Held gives the SHA-256
	// of each file there.
	Hold(ctx context.Context, id string, piece Piece, progress func(sent int64)) error
	Held(ctx context.Context, id string) (map[string]string, error)
	// Swap puts the holding folder in the app's place at one stroke. Swapping
	// again after it was done changes nothing.
	Swap(ctx context.Context, id string) error
	DropHeld(ctx context.Context, id string) error
	// RemoveApp deletes the app's folder, never its notes.
	RemoveApp(ctx context.Context, id string) error
	// RemoveNotes deletes the app's notes, settings and cache.
	RemoveNotes(ctx context.Context, id string) error
	// RemoveSaved deletes what the app has fetched and saved, never its notes or settings.
	RemoveSaved(ctx context.Context, id string) error
	HasSettings(ctx context.Context, id string) (bool, error)
	WriteSettings(ctx context.Context, id string, settings []byte) error
}

// Piece is one file of an unpacked app, on this computer.
type Piece struct {
	Name   string
	Path   string
	Size   int64
	SHA256 string
}

// Downloads fetches files to this computer's own folder.
type Downloads interface {
	// Fetch gives the file's path with the SHA-256 of what arrived. It stops at
	// the size the file states.
	Fetch(ctx context.Context, f domain.File, progress func(got int64)) (path, sum string, err error)
	// Unpack opens the package of the app with that id, refusing one that holds
	// anything but the app's own files.
	Unpack(path, id string) ([]Piece, error)
	// Clear deletes everything fetched.
	Clear() error
}

// CatalogueSource fetches the published catalogue.
type CatalogueSource interface {
	Fetch(ctx context.Context) (domain.Catalogue, error)
}

// Place is one answer of a place lookup. Settings makes the settings for it, which may ask further.
type Place struct {
	Label    string
	Settings func(ctx context.Context) ([]byte, error)
}

// Places looks up a town or a postcode.
type Places interface {
	Find(ctx context.Context, typed string) ([]Place, error)
}

// Log records each step as it happens. No password, key or place is given to it.
type Log interface {
	Line(words string)
}
