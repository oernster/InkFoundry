// Package bridge joins a conversation to a window: the page's calls go in, scenes come out. The
// program and its setup are two windows on the same page, so both use it.
package bridge

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"runtime/debug"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"inkfoundry/internal/application"
	"inkfoundry/internal/window"
)

const (
	// sceneEvent is what the page listens to.
	sceneEvent = "scene"
	// farewell is how long a closing window waits for the visit to let go of what it holds.
	farewell = 5 * time.Second
)

// Page is the part of what the page may call that every window offers. It passes everything on
// and decides nothing.
type Page struct{ session *window.Session }

// Scene is the screen to draw, for a page that has just loaded.
func (p Page) Scene() window.Scene { return p.session.Scene() }

// Choose is a button that was pressed, with what was typed beside it.
func (p Page) Choose(page int, key, text string) { p.session.Choose(page, key, text) }

// Tick is a box that was ticked or cleared.
func (p Page) Tick(page int, name string, on bool) { p.session.Tick(page, name, on) }

// Window holds a visit for as long as it is open. Session is given before it opens.
type Window struct {
	Session *window.Session
	Log     application.Log
	// ctx is the window's own; stop ends the session, which closes ended when it has.
	ctx   context.Context
	stop  context.CancelFunc
	ended chan struct{}
}

// Frame is how a window looks from outside and what it may do.
type Frame struct {
	Title                              string
	Width, Height, MinWidth, MinHeight int
	// Instance names the one that may be open: another only brings it forward.
	Instance string
	// Folder is where the browser inside the window keeps its files.
	Folder string
	// Bound is what the page may call.
	Bound any
}

// Page is what the page may call on this window.
func (w *Window) Page() Page { return Page{session: w.Session} }

// Open shows the window until it closes.
func (w *Window) Open(page fs.FS, f Frame) error {
	w.ended = make(chan struct{})
	return wails.Run(&options.App{
		Title: f.Title, Width: f.Width, Height: f.Height, MinWidth: f.MinWidth, MinHeight: f.MinHeight,
		AssetServer:   &assetserver.Options{Assets: page},
		OnStartup:     w.startup,
		OnBeforeClose: w.beforeClose,
		OnShutdown:    w.shutdown,
		Bind:          []any{f.Bound},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: f.Instance, OnSecondInstanceLaunch: func(options.SecondInstanceData) { w.comeForward() },
		},
		Windows: &windows.Options{WebviewUserDataPath: f.Folder},
		// The desktop finds the window's icon by this name, which is that of the package. Wails draws
		// without the graphics card when it is told nothing of Linux; saying so keeps that.
		Linux: &linux.Options{ProgramName: f.Instance, WebviewGpuPolicy: linux.WebviewGpuPolicyNever},
	})
}

func (w *Window) startup(ctx context.Context) {
	w.ctx = ctx
	visit, stop := context.WithCancel(ctx)
	w.stop = stop
	go func() {
		defer close(w.ended)
		defer func() {
			// The session guards each screen itself; this is for a fault between them.
			if fault := recover(); fault != nil {
				w.Log.Line(fmt.Sprintf("a fault ended the visit: %v\n%s", fault, debug.Stack()))
				w.Quit()
			}
		}()
		w.Session.Run(visit)
	}()
}

// beforeClose keeps the window open while closing would leave something half done (FR-113).
func (w *Window) beforeClose(context.Context) (stay bool) { return !w.Session.MayClose() }

func (w *Window) shutdown(context.Context) {
	w.stop()
	select {
	case <-w.ended:
	case <-time.After(farewell):
		w.Log.Line("the visit was still busy when the window closed")
	}
}

// Context is the open window's own.
func (w *Window) Context() context.Context { return w.ctx }

// Show hands a scene to the page.
func (w *Window) Show(s window.Scene) { runtime.EventsEmit(w.ctx, sceneEvent, s) }

// Quit closes the window.
func (w *Window) Quit() { runtime.Quit(w.ctx) }

func (w *Window) comeForward() {
	runtime.WindowUnminimise(w.ctx)
	runtime.Show(w.ctx)
}

// Browse opens a page in the user's browser. The address can come from the catalogue, so only a
// web page is let through.
func (w *Window) Browse(address string) error {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return errors.New("it is not a web page")
	}
	runtime.BrowserOpenURL(w.ctx, u.String())
	return nil
}
