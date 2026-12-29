// Package home is what InkFoundry calls itself on a computer and where it keeps what it knows.
// The program and its setup both ask here, so they cannot disagree.
package home

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	// Product names the program, its folders and its entry in Windows.
	Product = "InkFoundry"
	// Program is the file name of a released InkFoundry. Running copies fetch their updates by it.
	Program = Product + ".exe"
)

// Folder is the one folder InkFoundry writes in, private to the user. It always gives one, with
// the reason when Windows names none.
func Folder() (string, error) {
	local, err := os.UserCacheDir()
	if err != nil {
		return filepath.Join(os.TempDir(), Product), fmt.Errorf("windows names no folder for its data: %w", err)
	}
	return filepath.Join(local, Product), nil
}
