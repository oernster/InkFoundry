// Command InkFoundry puts the PaperDev apps on a reMarkable Paper Pro.
//
// This file and its neighbours are where the program is put together: every part is made here
// once and handed to the ones that need it.
package main

import (
	"context"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"inkfoundry/internal/application"
	"inkfoundry/internal/infrastructure/keystore"
	"inkfoundry/internal/infrastructure/machine"
	"inkfoundry/internal/infrastructure/program"
	"inkfoundry/internal/infrastructure/steplog"
	"inkfoundry/internal/infrastructure/tablet"
	"inkfoundry/internal/infrastructure/tablets"
	"inkfoundry/internal/infrastructure/web"
	"inkfoundry/internal/window"
)

//go:embed all:frontend/dist
var page embed.FS

// version is set by the build from the VERSION file; -X reaches a variable, never a constant.
var version = "0.0.0-dev"

const (
	product = "InkFoundry"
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
	home, fault := homeFolder()
	logFile := filepath.Join(home, product+".log")
	log, err := steplog.Open(logFile, machine.Clock{}.Now)
	if err == nil {
		err = log.Keep()
	}
	if err != nil {
		// The program works without a log, so nobody is stopped for one.
		logFile = ""
	}
	log.Line(product + " " + version + " started")
	own, err := program.Running()
	if err == nil {
		err = own.Tidy()
	}
	if err = errors.Join(waited, err); err != nil {
		log.Line("after an update: " + err.Error())
	}
	app := newApp(home, logFile, fault, log, own)
	if err := open(app, home); err != nil {
		log.Line("the window ended badly: " + err.Error())
	}
	log.Line(product + " ended")
	// What could not be closed cannot be told anywhere either: the log was the place for it.
	_ = log.Close()
}

// homeFolder is the one folder InkFoundry writes in, private to the user. When there is none the
// window opens all the same and says so.
func homeFolder() (string, error) {
	local, err := os.UserCacheDir()
	if err != nil {
		return filepath.Join(os.TempDir(), product), fmt.Errorf("windows names no folder for its data: %w", err)
	}
	return filepath.Join(local, product), nil
}

// newApp makes every part and joins them.
func newApp(home, logFile string, fault error, log application.Log, own program.File) *App {
	client := web.NewClient(nil)
	downloads := web.Downloads{Client: client, Folder: filepath.Join(home, "downloads")}
	connector := application.Connector{
		Dialer: tablet.NewDialer(log), Keys: keystore.Store{Path: filepath.Join(home, "key")},
		Known: tablets.Store{Path: filepath.Join(home, "tablets.json")}, Clock: machine.Clock{}, Log: log,
	}
	app := &App{log: log, ended: make(chan struct{})}
	app.session = window.NewSession(window.Parts{
		Finder:    application.Finder{Connector: connector, Networks: machine.Networks{}},
		Preparer:  application.Preparer{Connector: connector, Downloads: downloads, Work: &application.Work{}, Run: rand.Text},
		Installer: application.Installer{Downloads: downloads, Log: log},
		Renewer:   application.Renewer{Downloads: downloads, Program: own, Log: log},
		Catalogue: web.Catalogue{Client: client, Address: catalogueAddress},
		Places:    web.NewPlaces(client), Log: log, LogFile: logFile, Version: version, Fault: fault,
		Idle: func(ctx context.Context) error { return machine.Clock{}.Sleep(ctx, idleTime) },
		Slow: func(ctx context.Context) error { return machine.Clock{}.Sleep(ctx, slowTime) },
		Show: app.show, Open: app.browse, Quit: app.quit,
	})
	return app
}

func open(app *App, home string) error {
	return wails.Run(&options.App{
		Title: product, Width: windowWidth, Height: windowHeight, MinWidth: windowMinWidth, MinHeight: windowMinHeight,
		AssetServer:   &assetserver.Options{Assets: page},
		OnStartup:     app.startup,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.shutdown,
		Bind:          []any{app},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: instance, OnSecondInstanceLaunch: func(options.SecondInstanceData) { app.comeForward() },
		},
		Windows: &windows.Options{WebviewUserDataPath: filepath.Join(home, "window")},
	})
}
