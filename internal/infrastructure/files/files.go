// Package files writes InkFoundry's own small files whole or not at all.
package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	folderPerm = 0o700
	filePerm   = 0o600
)

// Write puts data in place of the file at path at one stroke, so a run cut short
// leaves the old file or the new one, never half of either.
func Write(path string, data []byte) error {
	folder := filepath.Dir(path)
	if err := os.MkdirAll(folder, folderPerm); err != nil {
		return fmt.Errorf("make the folder for %s: %w", path, err)
	}
	half, err := os.CreateTemp(folder, filepath.Base(path)+".*.new")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	_, err = half.Write(data)
	if err == nil {
		err = half.Sync()
	}
	if err = errors.Join(err, half.Close()); err == nil {
		err = os.Chmod(half.Name(), filePerm)
	}
	if err == nil {
		err = os.Rename(half.Name(), path)
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", path, errors.Join(err, os.Remove(half.Name())))
	}
	return nil
}

// Read gives a file's contents; found is false when there is none.
func Read(path string) (data []byte, found bool, err error) {
	data, err = os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read %s: %w", path, err)
	}
	return data, true, nil
}

// Delete removes a file; one that is not there is no fault.
func Delete(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("delete %s: %w", path, err)
	}
	return nil
}
