package main

import "inkfoundry/internal/bridge"

// App is what the page may call in InkFoundry itself.
type App struct {
	bridge.Page
	window *bridge.Window
}

// CheckForUpdates looks for a newer InkFoundry and newer apps; the header says what came of it.
func (a *App) CheckForUpdates() { a.window.Session.Check(a.window.Context()) }

// UpdateNow puts the newer InkFoundry in place of this one.
func (a *App) UpdateNow() error { return a.window.Session.Renew() }

// About is what the About screen says.
func (a *App) About() About { return about() }

// Donate opens the donation page.
func (a *App) Donate() error { return a.window.Browse(donateAddress) }
