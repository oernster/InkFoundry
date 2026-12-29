//go:build windows

// Command installer is InkFoundry's setup program. It carries InkFoundry inside it and installs,
// updates, repairs and uninstalls it for one Windows user.
//
// Its window, its page and the way it holds a conversation are InkFoundry's own; this file only
// joins them to the parts that change a computer.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"inkfoundry/frontend"
	"inkfoundry/internal/application"
	"inkfoundry/internal/bridge"
	"inkfoundry/internal/infrastructure/home"
	"inkfoundry/internal/infrastructure/machine"
	"inkfoundry/internal/infrastructure/setup"
	"inkfoundry/internal/infrastructure/steplog"
	"inkfoundry/internal/window"
)

// version is set by the build from the VERSION file; -X reaches a variable, never a constant.
var version = "0.0.0-dev"

// payload is InkFoundry, compressed. The build puts it there and takes it away again: what is
// committed is empty. As a string it stays in the file until it is read.
//
//go:embed payload.gz
var payload string

const (
	// name is setup's own, for its folder, its log and its title.
	name = home.Product + "Setup"
	// instance names the one setup that may be open.
	instance = "dev.paperdev.inkfoundry.setup"

	windowWidth, windowHeight       = 960, 760
	windowMinWidth, windowMinHeight = 900, 600

	// patience is how long InkFoundry may take to open or close.
	patience = 15 * time.Second
)

// App is what the page may call in setup.
type App struct{ bridge.Page }

func main() {
	// What setup writes for itself is not worth keeping, so it goes where Windows clears up. Setup
	// also stands there, since the folder a program stands in cannot be deleted.
	folder := filepath.Join(os.TempDir(), name)
	logFile := filepath.Join(folder, name+".log")
	log, err := steplog.Open(logFile, machine.Clock{}.Now)
	if err == nil {
		err = errors.Join(log.Keep(), os.Chdir(folder))
	}
	if err != nil {
		// Setup works without a log, so nobody is stopped for one.
		logFile = ""
	}
	log.Line(name + " " + version + " started")
	computer, fault := setup.This()
	computer.Publisher, computer.Program, computer.Patience = publisher, payload, patience
	if to, told := handOver(os.Args[1:]); told {
		os.Exit(handedOver(errors.Join(fault, computer.HandOver(to)), log))
	}
	shown := newWindow(computer, slices.Contains(os.Args[1:], setup.Removal), logFile, fault, log)
	err = shown.Open(frontend.Page, bridge.Frame{
		Title: home.Product + " Setup", Width: windowWidth, Height: windowHeight, MinWidth: windowMinWidth, MinHeight: windowMinHeight,
		Instance: instance, Folder: filepath.Join(folder, "window"), Bound: &App{Page: shown.Page()},
	})
	if err != nil {
		log.Line("the window ended badly: " + err.Error())
	}
	log.Line(name + " ended")
	// What could not be closed cannot be told anywhere either: the log was the place for it.
	_ = log.Close()
}

// handOver is where an InkFoundry that updates itself wants the program, if that is why setup runs.
func handOver(arguments []string) (to string, told bool) {
	for _, a := range arguments {
		if to, told = strings.CutPrefix(a, home.HandOver); told {
			return to, true
		}
	}
	return "", false
}

// handedOver tells the InkFoundry that asked how it went: by the exit code, with the reason in words.
func handedOver(err error, log application.Log) (code int) {
	if err == nil {
		log.Line("InkFoundry was handed over to the one that updates itself")
		return 0
	}
	log.Line("InkFoundry was not handed over: " + err.Error())
	fmt.Println(err)
	return 1
}

func newWindow(computer setup.Computer, removal bool, logFile string, fault error, log application.Log) *bridge.Window {
	shown := &bridge.Window{Log: log}
	shown.Session = window.NewSetup(window.SetupParts{
		Setup:   application.Setup{Computer: computer, Log: log, Version: version, Removal: removal},
		LogFile: logFile, Data: computer.Data, Newest: newestAddress, Fault: fault,
		Show: shown.Show, Open: shown.Browse, Quit: shown.Quit,
	})
	return shown
}
