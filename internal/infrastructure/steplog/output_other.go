//go:build !windows

package steplog

import "os"

// A program always has an error output on the other systems.
func hasErrorOutput() bool { return true }

func sendErrorOutput(*os.File) error { return nil }
