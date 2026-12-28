package steplog

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

// hasErrorOutput tells whether the program was given an error output: Windows hands a windowed one
// a handle of nought.
func hasErrorOutput() bool {
	handle, err := windows.GetStdHandle(windows.STD_ERROR_HANDLE)
	return err == nil && handle != 0 && handle != windows.InvalidHandle
}

// sendErrorOutput points the error output at a file: first the handle Go's runtime looks up for each
// report, then os.Stderr, which was fixed from it when the program started.
func sendErrorOutput(file *os.File) error {
	if err := windows.SetStdHandle(windows.STD_ERROR_HANDLE, windows.Handle(file.Fd())); err != nil {
		return fmt.Errorf("send the error output to the log: %w", err)
	}
	os.Stderr = file
	return nil
}
