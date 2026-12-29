package setup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"inkfoundry/internal/application"
)

// This file finds an InkFoundry that is open, asks it to close and opens one. It never ends one:
// it may be in the middle of changing a tablet (FR-125).

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	postMessage    = user32.NewProc("PostMessageW")
	allowForward   = user32.NewProc("AllowSetForegroundWindow")
	bringForward   = user32.NewProc("SetForegroundWindow")
	collectWindows = windows.NewCallback(collect)
)

const (
	wmClose = 0x0010
	// goOn has Windows name the next window.
	goOn = 1
)

// sought is a search for the visible windows of some processes.
type sought struct {
	of    map[uint32]bool
	found []windows.HWND
}

func collect(window windows.HWND, search *sought) uintptr {
	var id uint32
	// A window that closed meanwhile belongs to nobody that is sought.
	_, _ = windows.GetWindowThreadProcessId(window, &id)
	if search.of[id] && windows.IsWindowVisible(window) {
		search.found = append(search.found, window)
	}
	return goOn
}

func windowsOf(ids ...uint32) ([]windows.HWND, error) {
	search := sought{of: map[uint32]bool{}}
	for _, id := range ids {
		search.of[id] = true
	}
	if err := windows.EnumWindows(collectWindows, unsafe.Pointer(&search)); err != nil {
		return nil, fmt.Errorf("look for InkFoundry's window: %w", err)
	}
	return search.found, nil
}

// processes are the ids of those that run a program of that file name.
func processes(name string) ([]uint32, error) {
	list, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("look whether InkFoundry is open: %w", err)
	}
	defer func() { _ = windows.CloseHandle(list) }()
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	var ids []uint32
	for err = windows.Process32First(list, &entry); err == nil; err = windows.Process32Next(list, &entry) {
		if strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), name) {
			ids = append(ids, entry.ProcessID)
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, fmt.Errorf("look whether InkFoundry is open: %w", err)
	}
	return ids, nil
}

// Running tells whether an InkFoundry is open, wherever its file is.
func (c Computer) Running() (bool, error) {
	ids, err := processes(c.Name)
	return len(ids) > 0, err
}

// AskToClose does what the user's own click on the window's X does, then waits.
func (c Computer) AskToClose(ctx context.Context) error {
	ids, err := processes(c.Name)
	if err != nil {
		return err
	}
	open, err := windowsOf(ids...)
	if err != nil {
		return err
	}
	for _, window := range open {
		// One that is not told stays open, which the wait finds out.
		_, _, _ = postMessage.Call(uintptr(window), wmClose, 0, 0)
	}
	gone, err := c.wait(ctx, func() (bool, error) {
		running, err := c.Running()
		return !running, err
	})
	if err == nil && !gone {
		return application.ErrStaysOpen
	}
	return err
}

// Open starts the installed InkFoundry and waits until its window is there, which it lets come to
// the front.
func (c Computer) Open(ctx context.Context) error {
	next := exec.Command(c.program())
	next.Dir = filepath.Dir(c.program())
	if err := next.Start(); err != nil {
		return fmt.Errorf("open InkFoundry: %w", err)
	}
	id := uint32(next.Process.Pid)
	_, _, _ = allowForward.Call(uintptr(id))
	if err := next.Process.Release(); err != nil {
		return fmt.Errorf("open InkFoundry: %w", err)
	}
	var open []windows.HWND
	_, err := c.wait(ctx, func() (bool, error) {
		var err error
		open, err = windowsOf(id)
		return len(open) > 0, err
	})
	for _, window := range open {
		_, _, _ = bringForward.Call(uintptr(window))
	}
	// One that is slow to show its window was opened all the same.
	return err
}

// wait asks until the answer is yes. It gives no when that takes longer than Patience.
func (c Computer) wait(ctx context.Context, done func() (bool, error)) (bool, error) {
	late := time.After(c.Patience)
	again := time.NewTicker(step)
	defer again.Stop()
	for {
		if yes, err := done(); yes || err != nil {
			return yes, err
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-late:
			return false, nil
		case <-again.C:
		}
	}
}

const (
	// waiter can wait for a process by its id, which cmd cannot.
	waiter = "powershell.exe"
	// fileVariable carries the path as a value, so nothing in it can be read as a command.
	fileVariable = "INKFOUNDRY_SETUP_FILE"
	// farewell waits, then deletes the file with the folder it is in, trying again while something
	// still holds either. A folder that has anything else in it stays: Delete refuses it.
	farewell = "Wait-Process -Id %s -ErrorAction SilentlyContinue; " +
		"$file = $env:" + fileVariable + "; $folder = [IO.Path]::GetDirectoryName($file); " +
		"foreach ($try in 1..50) { try { [IO.File]::Delete($file); " +
		"if (-not [IO.Directory]::GetFileSystemEntries($folder)) { [IO.Directory]::Delete($folder) }; break } " +
		"catch { Start-Sleep -Milliseconds 200 } }"
)

// deleteAfter has a file deleted once the process with that id has ended.
func deleteAfter(id int, path string) error {
	next := exec.Command(waiter, "-NoProfile", "-NonInteractive", "-Command", fmt.Sprintf(farewell, strconv.Itoa(id)))
	// A process holds the folder it stands in, so it stands outside.
	next.Dir = filepath.Dir(filepath.Dir(path))
	next.Env = append(os.Environ(), fileVariable+"="+path)
	next.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	if err := next.Start(); err != nil {
		return fmt.Errorf("have setup's own file deleted: %w", err)
	}
	return next.Process.Release()
}
