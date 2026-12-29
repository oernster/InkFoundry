package setup

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"

	"inkfoundry/internal/application"
	"inkfoundry/internal/infrastructure/files"
	"inkfoundry/internal/infrastructure/home"
)

// This file makes shortcuts through the shell's own object. Each path is handed over as a value,
// never typed into a script, so no character in one can be read as anything but itself.

const (
	shellObject = "WScript.Shell"
	targetPart  = "TargetPath"
	iconPart    = "IconLocation"
	folderPart  = "WorkingDirectory"
)

func link(folder string) string { return filepath.Join(folder, home.Product+".lnk") }

// SetExtras makes the shortcuts that are wanted and removes the others. One that fails does not
// stop the other.
func (c Computer) SetExtras(want application.Extras) error {
	return errors.Join(c.place(c.StartMenu, want.StartMenu), c.place(c.Desktop, want.Desktop))
}

func (c Computer) place(folder string, wanted bool) error {
	path := link(folder)
	if !wanted {
		return files.Delete(path)
	}
	err := withShortcut(path, func(shortcut *ole.IDispatch) error {
		for _, part := range [][2]string{{targetPart, c.program()}, {iconPart, c.program()}, {folderPart, c.Folder}} {
			if _, err := oleutil.PutProperty(shortcut, part[0], part[1]); err != nil {
				return err
			}
		}
		_, err := oleutil.CallMethod(shortcut, "Save")
		return err
	})
	if err != nil {
		return fmt.Errorf("make the shortcut %s: %w", path, err)
	}
	return nil
}

// withShortcut gives do the shortcut at path: the one there, else a new one to fill in. The shell's
// objects belong to a thread, so all of it stays on one.
func withShortcut(path string, do func(*ole.IDispatch) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	stop, err := startCOM()
	if err != nil {
		return err
	}
	defer stop()
	object, err := oleutil.CreateObject(shellObject)
	if err != nil {
		return err
	}
	defer object.Release()
	shell, err := object.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer shell.Release()
	made, err := oleutil.CallMethod(shell, "CreateShortcut", path)
	if err != nil {
		return err
	}
	shortcut := made.ToIDispatch()
	defer shortcut.Release()
	return do(shortcut)
}

// startCOM starts COM on this thread and gives what undoes that. Where it runs already in the same
// way it still has to be undone; where it runs in the other way it is usable and not ours to stop.
func startCOM() (stop func(), err error) {
	err = ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
	if err == nil {
		return ole.CoUninitialize, nil
	}
	var code *ole.OleError
	if errors.As(err, &code) {
		switch windows.Handle(code.Code()) {
		case windows.S_FALSE:
			return ole.CoUninitialize, nil
		case windows.RPC_E_CHANGED_MODE:
			return func() {}, nil
		}
	}
	return nil, err
}
