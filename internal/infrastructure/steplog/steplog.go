// Package steplog records what InkFoundry does as it happens, in one file (FR-112). Each line is
// on the disk before the next step begins, so the file tells how far a run came that ended badly.
package steplog

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"inkfoundry/internal/infrastructure/files"
)

const (
	// maxBytes is what is kept of earlier runs: the last of it.
	maxBytes = 1 << 20

	stamp      = "2006-01-02 15:04:05"
	folderPerm = 0o700
	filePerm   = 0o600
)

// Log is the file. One that could not be opened records nothing and does no harm.
type Log struct {
	mu   sync.Mutex
	file *os.File
	now  func() time.Time
}

// Open opens the log at path, keeping the last of what earlier runs wrote. It always gives a log
// that can be used, with the reason when nothing will be recorded.
func Open(path string, now func() time.Time) (*Log, error) {
	l := &Log{now: now}
	if err := os.MkdirAll(filepath.Dir(path), folderPerm); err != nil {
		return l, fmt.Errorf("make the folder for the log: %w", err)
	}
	// A log that cannot be shortened is still a log.
	short := shorten(path)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, filePerm)
	if err != nil {
		return l, fmt.Errorf("open the log: %w", err)
	}
	l.file = file
	if short != nil {
		l.Line("the log could not be shortened: " + short.Error())
	}
	return l, nil
}

// shorten drops the oldest whole lines of a log that has grown too long.
func shorten(path string) error {
	about, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil || about.Size() <= maxBytes {
		return err
	}
	text, _, err := files.Read(path)
	if err != nil {
		return err
	}
	last := text[len(text)-maxBytes:]
	return files.Write(path, last[bytes.IndexByte(last, '\n')+1:])
}

// Line records one step.
func (l *Log) Line(words string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return
	}
	// There is nowhere else to say that a line was lost.
	_, _ = fmt.Fprintf(l.file, "%s  %s\n", l.now().Format(stamp), strings.ReplaceAll(words, "\n", "; "))
	_ = l.file.Sync()
}

// Keep sends what the program reports as it dies to the log. A program started from a shortcut has
// no error output, so its last words would otherwise reach nobody.
func (l *Log) Keep() error {
	if l.file == nil {
		return nil
	}
	if !hasErrorOutput() {
		return sendErrorOutput(l.file)
	}
	return debug.SetCrashOutput(l.file, debug.CrashOptions{})
}

// Close ends the log.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	file := l.file
	l.file = nil
	return file.Close()
}
