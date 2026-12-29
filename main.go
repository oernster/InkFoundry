// Command InkFoundry puts the PaperDev apps on a reMarkable Paper Pro.
//
// This file and its neighbours are where the program is put together: every part is made here
// once and handed to the ones that need it.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"inkfoundry/frontend"
	"inkfoundry/internal/application"
	"inkfoundry/internal/bridge"
	"inkfoundry/internal/infrastructure/home"
	"inkfoundry/internal/infrastructure/keystore"
	"inkfoundry/internal/infrastructure/machine"
	"inkfoundry/internal/infrastructure/program"
	"inkfoundry/internal/infrastructure/setup"
	"inkfoundry/internal/infrastructure/steplog"
	"inkfoundry/internal/infrastructure/tablet"
	"inkfoundry/internal/infrastructure/tablets"
	"inkfoundry/internal/infrastructure/web"
	"inkfoundry/internal/window"
)

// version is set by the build from the VERSION file; -X reaches a variable, never a constant.
var version = "0.0.0-dev"

const (
	// instance names the one running InkFoundry: two would change one tablet at the same time.
	instance = "dev.paperdev.inkfoundry"
	// catalogueAddress is where the published list of apps is.
	catalogueAddress = "https://paperdev.ink/inkfoundry/catalogue.json"

	windowWidth, windowHeight       = 1100, 820
	windowMinWidth, windowMinHeight = 900, 600

	// idleTime is how long a tablet is held awake with nobody doing anything.
	idleTime = 10 * time.Minute
	// slowTime is how long the tablet may take to answer before the window says that it waits.
	slowTime = 5 * time.Second
	// handover is how long an InkFoundry that was just updated waits for the one before it to end.
	handover = 30 * time.Second
)

func main() {
	// First of all: the one before still has the log and the window's folder open.
	waited := program.Await(os.Args[1:], handover)
	folder, fault := home.Folder()
	logFile := filepath.Join(folder, home.Product+".log")
	log, err := steplog.Open(logFile, machine.Clock{}.Now)
	if err == nil {
		err = log.Keep()
	}
	if err != nil {
		// The program works without a log, so nobody is stopped for one.
		logFile = ""
	}
	log.Line(home.Product + " " + version + " started")
	own, err := program.Running()
	if err == nil {
		err = own.Tidy()
	}
	if err = errors.Join(waited, err); err != nil {
		log.Line("after an update: " + err.Error())
	}
	if err := setup.Amend(own.Path, version); err != nil {
		log.Line("Windows may list an older version: " + err.Error())
	}
	app := newApp(folder, logFile, fault, log, own)
	if err := open(app, folder); err != nil {
		log.Line("the window ended badly: " + err.Error())
	}
	log.Line(home.Product + " ended")
	// What could not be closed cannot be told anywhere either: the log was the place for it.
	_ = log.Close()
}

// newApp makes every part and joins them.
func newApp(folder, logFile string, fault error, log application.Log, own program.File) *App {
	client := web.NewClient(nil)
	downloads := web.Downloads{Client: client, Folder: filepath.Join(folder, "downloads")}
	connector := application.Connector{
		Dialer: tablet.NewDialer(log), Keys: keystore.Store{Path: filepath.Join(folder, "key")},
		Known: tablets.Store{Path: filepath.Join(folder, "tablets.json")}, Clock: machine.Clock{}, Log: log,
	}
	shown := &bridge.Window{Log: log}
	shown.Session = window.NewSession(window.Parts{
		Finder:    application.Finder{Connector: connector, Networks: machine.Networks{}},
		Preparer:  application.Preparer{Connector: connector, Downloads: downloads, Work: &application.Work{}, Run: rand.Text},
		Installer: application.Installer{Downloads: downloads, Log: log},
		Renewer:   application.Renewer{Downloads: downloads, Program: own, Log: log},
		Catalogue: application.Freshest{
			List: web.Catalogue{Client: client, Address: catalogueAddress},
			Own:  web.Releases{Client: client, Repository: repository, Setup: home.Setup}, Log: log,
		},
		Places: web.NewPlaces(client), Log: log, LogFile: logFile, Version: version, Fault: fault, ByHand: window.ByHandOn(runtime.GOOS),
		Idle: func(ctx context.Context) error { return machine.Clock{}.Sleep(ctx, idleTime) },
		Slow: func(ctx context.Context) error { return machine.Clock{}.Sleep(ctx, slowTime) },
		Show: shown.Show, Open: shown.Browse, Quit: shown.Quit,
	})
	return &App{Page: shown.Page(), window: shown}
}

func open(app *App, folder string) error {
	return app.window.Open(frontend.Page, bridge.Frame{
		Title: home.Product, Width: windowWidth, Height: windowHeight, MinWidth: windowMinWidth, MinHeight: windowMinHeight,
		Instance: instance, Folder: filepath.Join(folder, "window"), Bound: app,
	})
}
