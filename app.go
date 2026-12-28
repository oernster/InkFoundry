package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"runtime/debug"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"inkfoundry/internal/application"
	"inkfoundry/internal/window"
)

const (
	// sceneEvent is what the page listens to.
	sceneEvent = "scene"
	// farewell is how long a closing window waits for the tablet to be let go.
	farewell = 5 * time.Second
)

// App is what the page may call. It passes everything on and decides nothing.
type App struct {
	session *window.Session
	log     application.Log
	// ctx is the window's own; stop ends the session, which closes ended when it has.
	ctx   context.Context
	stop  context.CancelFunc
	ended chan struct{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	visit, stop := context.WithCancel(ctx)
	a.stop = stop
	go func() {
		defer close(a.ended)
		defer func() {
			// The session guards each screen itself; this is for a fault between them.
			if fault := recover(); fault != nil {
				a.log.Line(fmt.Sprintf("a fault ended the visit: %v\n%s", fault, debug.Stack()))
				a.quit()
			}
		}()
		a.session.Run(visit)
	}()
}

// beforeClose keeps the window open while the tablet's own screen is being changed (FR-113).
func (a *App) beforeClose(context.Context) (stay bool) { return !a.session.MayClose() }

func (a *App) shutdown(context.Context) {
	a.stop()
	select {
	case <-a.ended:
	case <-time.After(farewell):
		a.log.Line("the tablet was still busy when the window closed")
	}
}

func (a *App) show(s window.Scene) { runtime.EventsEmit(a.ctx, sceneEvent, s) }

func (a *App) quit() { runtime.Quit(a.ctx) }

func (a *App) comeForward() {
	runtime.WindowUnminimise(a.ctx)
	runtime.Show(a.ctx)
}

// browse opens a page in the user's browser. The address can come from the catalogue, so only a
// web page is let through.
func (a *App) browse(address string) error {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return errors.New("it is not a web page")
	}
	runtime.BrowserOpenURL(a.ctx, u.String())
	return nil
}

// Scene is the screen to draw, for a page that has just loaded.
func (a *App) Scene() window.Scene { return a.session.Scene() }

// Choose is a button that was pressed, with what was typed beside it.
func (a *App) Choose(page int, key, text string) { a.session.Choose(page, key, text) }

// Tick is a box that was ticked or cleared.
func (a *App) Tick(page int, name string, on bool) { a.session.Tick(page, name, on) }

// About is what the About screen says.
func (a *App) About() About { return about() }

// Donate opens the donation page.
func (a *App) Donate() error { return a.browse(donateAddress) }

// noPlaces stands where the place lookup goes. InkBoard has that lookup today; it is moving to the
// module both programs can use. Until then an app that needs a place is left out and says so.
type noPlaces struct{}

func (noPlaces) Find(context.Context, string) ([]application.Place, error) {
	return nil, errors.New("this InkFoundry cannot look up places yet")
}
