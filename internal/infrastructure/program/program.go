// Package program is InkFoundry's own file: it puts a newer one in its place and opens it.
//
// Windows lets nobody write to a program that runs, though it may be renamed. So the old one steps
// aside under another name, which the new one deletes when it starts.
package program

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"inkfoundry/internal/infrastructure/files"
)

const (
	// after is what a reopened program is told: the process to wait for.
	after = "--after="
	aside = ".old"
	fresh = ".new"
)

// ReplacesItself tells whether InkFoundry may put a newer one in its place. On macOS it is one file
// of a signed app, which would no longer open: there the user replaces the whole app.
const ReplacesItself = runtime.GOOS == "windows"

var errStillThere = errors.New("the InkFoundry before this one has not ended")

// File is the file of a program.
type File struct{ Path string }

// Running is the file of this program. It is asked for at the start: once the file has stepped
// aside, Windows may give either name.
func Running() (File, error) {
	path, err := os.Executable()
	if err == nil {
		path, err = filepath.EvalSymlinks(path)
	}
	if err != nil {
		return File{}, fmt.Errorf("find the file of InkFoundry itself: %w", err)
	}
	return File{Path: path}, nil
}

// Replace puts the file at path in the program's place. When it cannot, the old one is put back.
func (f File) Replace(path string) error {
	if f.Path == "" {
		return errors.New("InkFoundry does not know which file it runs from")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read the new InkFoundry: %w", err)
	}
	// It is written beside the old one first, so the swap itself is two renames.
	if err := files.Write(f.Path+fresh, data); err != nil {
		return err
	}
	if err := f.swap(); err != nil {
		return fmt.Errorf("replace %s: %w", f.Path, errors.Join(err, files.Delete(f.Path+fresh)))
	}
	return nil
}

func (f File) swap() error {
	if err := f.Tidy(); err != nil {
		return err
	}
	if err := os.Rename(f.Path, f.Path+aside); err != nil {
		return err
	}
	if err := os.Rename(f.Path+fresh, f.Path); err != nil {
		return errors.Join(err, os.Rename(f.Path+aside, f.Path))
	}
	return nil
}

// Reopen starts the program afresh, which then waits for this process to end: two InkFoundrys at
// once would be one too many.
func (f File) Reopen() error {
	next := exec.Command(f.Path, after+strconv.Itoa(os.Getpid()))
	if err := next.Start(); err != nil {
		return fmt.Errorf("open the new InkFoundry: %w", err)
	}
	return next.Process.Release()
}

// Tidy deletes the program that stepped aside for this one, if there is one.
func (f File) Tidy() error { return files.Delete(f.Path + aside) }

// Await waits for the program that opened this one to end, as its arguments say. With none it
// returns at once.
func Await(arguments []string, patience time.Duration) error {
	for _, a := range arguments {
		id, told := strings.CutPrefix(a, after)
		if !told {
			continue
		}
		n, err := strconv.Atoi(id)
		if err != nil {
			return fmt.Errorf("wait for the InkFoundry before this one: %w", err)
		}
		return wait(n, patience)
	}
	return nil
}

func wait(id int, patience time.Duration) error {
	before, err := os.FindProcess(id)
	if err != nil {
		// Windows finds no process that has ended, which is what is waited for.
		return nil
	}
	ended := make(chan error, 1)
	go func() {
		_, err := before.Wait()
		ended <- err
	}()
	select {
	case err := <-ended:
		return err
	case <-time.After(patience):
		return errStillThere
	}
}
