// Package home is what InkFoundry calls itself on a computer and where it keeps what it knows.
// The program and its setup both ask here, so they cannot disagree.
package home

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const (
	// Product names the program, its folders and its entry in Windows.
	Product = "InkFoundry"
	// Program is the file name of an installed InkFoundry.
	Program = Product + ".exe"
	// Setup is the file name of a released setup program. An installed InkFoundry is updated from it.
	Setup = Product + "Setup.exe"
	// HandOver, with a path after it, tells setup to write the InkFoundry it carries there and to end
	// without a window. A newer setup is told so by an older InkFoundry, so it must never change.
	HandOver = "-hand-over="
)

// Folder is the one folder InkFoundry writes in, private to the user. It always gives one, with
// the reason when the system names none.
func Folder() (string, error) {
	local, err := local()
	if err != nil {
		return filepath.Join(os.TempDir(), Product), fmt.Errorf("the system names no folder for its data: %w", err)
	}
	return filepath.Join(local, Product), nil
}

// local is where programs keep what belongs to this user on this computer. Go's name for it on
// Windows is the cache folder; on macOS that one may be emptied at any time, so it is not used.
func local() (string, error) {
	if runtime.GOOS == "windows" {
		return os.UserCacheDir()
	}
	return os.UserConfigDir()
}
