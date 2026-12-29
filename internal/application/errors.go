package application

import (
	"errors"
	"fmt"
	"strings"

	"inkfoundry/internal/domain"
)

var (
	// ErrNoAnswer is an address where nothing answers.
	ErrNoAnswer = errors.New("the tablet did not answer")
	// ErrRefused is a key or a password the tablet does not accept.
	ErrRefused = errors.New("the tablet did not accept it")
	// ErrLost is a connection that has gone.
	ErrLost = errors.New("the connection was lost")
	// ErrStranger is a device without a known tablet's identity (FR-025).
	ErrStranger = errors.New("the device does not have your tablet's identity")
	// ErrNeedsPassword is a tablet that does not hold this computer's key.
	ErrNeedsPassword = errors.New("the tablet does not know this computer yet")
	// ErrNoWiFi is a tablet that has joined no network (FR-032).
	ErrNoWiFi = errors.New("the tablet is not on Wi-Fi")
	// ErrNotFound is a known tablet that no address answers for (FR-035).
	ErrNotFound = errors.New("the tablet was not found")
	// ErrChecksum is a file that is not the one the catalogue names.
	ErrChecksum = errors.New("the file that arrived is not the one published")
	// ErrTimedOut is a step that took too long.
	ErrTimedOut = errors.New("it took too long")
	// ErrStepFailed is a step the tablet says has failed.
	ErrStepFailed = errors.New("the tablet reports that it failed")
	// ErrNotUp is an interface that did not stay up with AppLoad in it (FR-045).
	ErrNotUp = errors.New("AppLoad did not stay up")
	// ErrStillOpen is an app the user chose not to close.
	ErrStillOpen = errors.New("it is open on the tablet")
	// errNotRemoved is an app that was still to go when the user chose to stop.
	errNotRemoved = errors.New("stopped before it was removed")
	// ErrAskAgain is a deletion of notes that was agreed to only once (FR-084).
	ErrAskAgain = errors.New("deleting the notes needs a second yes")
	// ErrNotAgreed is a guide step that needs the user's agreement (FR-004).
	ErrNotAgreed = errors.New("say first that you have backed up")
	// ErrNoPlace is a lookup that found nothing (FR-091).
	ErrNoPlace = errors.New("no place of that name was found")
)

// WrongDevice is a device that is not a Paper Pro (FR-015).
type WrongDevice struct{ Model string }

func (e WrongDevice) Error() string {
	return fmt.Sprintf("the device calls itself %q, which is not a reMarkable Paper Pro", e.Model)
}

// Untested is tablet software that no preparation was tried on (FR-042).
type Untested struct {
	Software string
	Covered  []string
}

func (e Untested) Error() string {
	return fmt.Sprintf("the tablet runs %s; InkFoundry has been tried with %s", e.Software, strings.Join(e.Covered, ", "))
}

// NoRoom is a tablet with too little free room (FR-066).
type NoRoom struct{ Needed, Free int64 }

// Short is how many bytes are missing, with those that are kept free.
func (e NoRoom) Short() int64 { return e.Needed + keptFree - e.Free }

func (e NoRoom) Error() string {
	return fmt.Sprintf("%s are needed, besides %s that are kept free for your documents and for what the apps save. %s are free, so %s are missing",
		Size(e.Needed), Size(keptFree), Spare(e.Free), Size(e.Short()))
}

// Fits tells whether the tablet has room for some apps, NoRoom when it has not. An update stands beside the
// app it replaces until the two are swapped, so what that one takes is not counted on. What an app writes
// on its first use is counted: it could otherwise be installed and then not be used (FR-140).
func Fits(free int64, apps []domain.App) error {
	if _, _, needed := domain.Totals(apps); needed+keptFree > free {
		return NoRoom{Needed: needed, Free: free}
	}
	return nil
}

const (
	bytesInMB = 1_000_000
	bytesInGB = 1_000 * bytesInMB
	// manyGB is the size from which whole gigabytes tell enough.
	manyGB = 10 * bytesInGB
	// keptFree is what no install takes (FR-066). The user's documents are on the same partition; an app
	// that keeps what it fetches cannot open a new article without room to save it.
	keptFree = 100 * bytesInMB
	// little is what a user is warned of (FR-137): an article takes up to 6 MB, so it is some 80 of them.
	little = 500 * bytesInMB
)

// IsLittle tells whether so much free room is soon used up.
func IsLittle(free int64) bool { return free < little }

// Spare words free room, rounded down so that it never promises more than there is.
func Spare(size int64) string {
	if size >= manyGB {
		return Size(size)
	}
	return fmt.Sprintf("%d MB", size/bytesInMB)
}

// Taken words what something takes on the tablet. Unlike a shortage it may be next to nothing.
func Taken(size int64) string {
	if size < bytesInMB {
		return "less than 1 MB"
	}
	return Size(size)
}

// Size words a number of bytes, rounded up so that a shortage never reads as nought.
func Size(size int64) string {
	if size >= manyGB {
		return fmt.Sprintf("%d GB", size/bytesInGB)
	}
	return fmt.Sprintf("%d MB", (size+bytesInMB-1)/bytesInMB)
}
