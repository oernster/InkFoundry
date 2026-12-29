// Package setup changes this computer for InkFoundry's setup program: the files, the entry in the
// list of installed apps, the shortcuts and an InkFoundry that is open. All of it is one user's
// own, so Windows never asks for an administrator.
package setup

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"inkfoundry/internal/application"
	"inkfoundry/internal/infrastructure/files"
	"inkfoundry/internal/infrastructure/home"
)

const (
	// kept is the copy of setup that stands beside InkFoundry, for Windows to open.
	kept = home.Setup
	// letGo is how long a file may still be held by a program that has just ended; step is how
	// often it is tried again.
	letGo = 10 * time.Second
	step  = 100 * time.Millisecond
)

// Computer is this computer. Everything it touches is named here, so a test can point it elsewhere.
type Computer struct {
	// Folder holds the program, Data what it knows.
	Folder, Data string
	// StartMenu and Desktop are where shortcuts go.
	StartMenu, Desktop string
	// Entry is the registry key, below the user's own, that the list of installed apps reads.
	Entry string
	// Publisher is who the list names.
	Publisher string
	// Self is the file of the setup that runs.
	Self string
	// Program is the InkFoundry that setup carries, compressed; empty in a build without one.
	Program string
	// Name is the file name of the program that is asked to close.
	Name string
	// Patience is how long InkFoundry may take to open or close.
	Patience time.Duration
}

// This finds the places of this computer.
func This() (Computer, error) {
	c := Computer{Entry: entries + home.Product, Name: home.Program}
	data, err := home.Folder()
	c.Data = data
	self, selfErr := os.Executable()
	c.Self = self
	err = errors.Join(err, selfErr)
	for _, place := range []struct {
		id *windows.KNOWNFOLDERID
		to *string
	}{
		{windows.FOLDERID_UserProgramFiles, &c.Folder}, {windows.FOLDERID_Programs, &c.StartMenu}, {windows.FOLDERID_Desktop, &c.Desktop},
	} {
		// Windows makes the folder if this user never had it. The desktop may stand elsewhere than
		// in the user's folder, so it is asked for as well.
		path, folderErr := windows.KnownFolderPath(place.id, windows.KF_FLAG_CREATE)
		*place.to = path
		err = errors.Join(err, folderErr)
	}
	if err != nil {
		return c, fmt.Errorf("windows does not say where programs go: %w", err)
	}
	c.Folder = filepath.Join(c.Folder, home.Product)
	return c, nil
}

func (c Computer) program() string { return filepath.Join(c.Folder, home.Program) }

func (c Computer) resident() bool { return strings.EqualFold(filepath.Dir(c.Self), c.Folder) }

// Look reads how InkFoundry stands on this computer.
func (c Computer) Look() (application.Present, error) {
	version, err := c.listed()
	if err != nil {
		return application.Present{}, err
	}
	now := application.Present{Version: version, Folder: c.Folder, Resident: c.resident()}
	for folder, there := range map[string]*bool{c.StartMenu: &now.StartMenu, c.Desktop: &now.Desktop} {
		_, err := os.Stat(link(folder))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return application.Present{}, fmt.Errorf("look for a shortcut: %w", err)
		}
		*there = err == nil
	}
	return now, nil
}

// PutProgram puts the InkFoundry that setup carries in place.
func (c Computer) PutProgram() error { return c.unpack(c.program()) }

// HandOver writes the InkFoundry that setup carries where one that updates itself wants it (FR-089).
// When that is the installed one, this setup becomes the copy that Windows opens: the one there would
// repair InkFoundry back to its own version.
func (c Computer) HandOver(to string) error {
	if err := c.unpack(to); err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Dir(to), c.Folder) {
		return nil
	}
	return c.KeepSetup()
}

func (c Computer) unpack(to string) error {
	if c.Program == "" {
		return errors.New("this setup carries no InkFoundry: it was built without one")
	}
	packed, err := gzip.NewReader(strings.NewReader(c.Program))
	if err != nil {
		return fmt.Errorf("unpack InkFoundry: %w", err)
	}
	// Its checksum is read at its end, so a damaged setup is refused here.
	program, err := io.ReadAll(packed)
	if err != nil {
		return fmt.Errorf("unpack InkFoundry: %w", err)
	}
	return patiently(func() error { return files.Write(to, program) })
}

// KeepSetup keeps a copy of this setup beside InkFoundry.
func (c Computer) KeepSetup() error {
	if c.resident() {
		return nil
	}
	self, err := os.ReadFile(c.Self)
	if err != nil {
		return fmt.Errorf("read setup itself: %w", err)
	}
	return patiently(func() error { return files.Write(filepath.Join(c.Folder, kept), self) })
}

// DeleteProgram deletes InkFoundry's own files, whole or half written, then the folder if nobody
// put anything else there. The setup that runs from it cannot delete itself: that is left to a
// program that waits for its end.
func (c Computer) DeleteProgram() error {
	for _, name := range []string{home.Program, kept} {
		own, err := filepath.Glob(filepath.Join(c.Folder, name+"*"))
		if err != nil {
			return fmt.Errorf("look for InkFoundry's files: %w", err)
		}
		for _, path := range own {
			if strings.EqualFold(path, c.Self) {
				continue
			}
			if err := patiently(func() error { return files.Delete(path) }); err != nil {
				return err
			}
		}
	}
	if c.resident() {
		return deleteAfter(os.Getpid(), c.Self)
	}
	left, err := os.ReadDir(c.Folder)
	if errors.Is(err, fs.ErrNotExist) || len(left) > 0 {
		return nil
	}
	if err != nil {
		return fmt.Errorf("look into %s: %w", c.Folder, err)
	}
	return patiently(func() error { return files.Delete(c.Folder) })
}

// DeleteData deletes what InkFoundry knows. The browser inside its window may hold its files for a
// moment after it has closed.
func (c Computer) DeleteData() error {
	err := patiently(func() error { return os.RemoveAll(c.Data) })
	if err != nil {
		return fmt.Errorf("delete %s: %w", c.Data, err)
	}
	return nil
}

// patiently tries again while a file is held by a program that is ending.
func patiently(do func() error) error {
	for late := time.Now().Add(letGo); ; time.Sleep(step) {
		err := do()
		held := errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_ACCESS_DENIED) ||
			errors.Is(err, windows.ERROR_DIR_NOT_EMPTY)
		if !held || time.Now().After(late) {
			return err
		}
	}
}
