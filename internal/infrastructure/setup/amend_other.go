//go:build !windows

// Package setup changes a Windows computer for InkFoundry's setup program. Elsewhere there is no
// setup, so there is nothing to amend.
package setup

// Amend does nothing here: no list of installed apps names InkFoundry.
func Amend(string, string) error { return nil }
