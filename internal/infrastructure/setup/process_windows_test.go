package setup

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"inkfoundry/internal/application"
)

// The InkFoundry that these tests open and close is this test program under another name.

// play starts this test program as the file at path. Closing input ends one that is idle.
func play(t *testing.T, path, as string) (cmd *exec.Cmd, input io.Closer) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, string(body))
	cmd = exec.Command(path)
	cmd.Env = append(os.Environ(), role+"="+as)
	input, err = cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = input.Close()
		if as != idle {
			// The process that this test started and no other.
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	})
	return cmd, input
}

func awaitWindow(t *testing.T, id int) {
	t.Helper()
	for late := time.Now().Add(patience); ; time.Sleep(step) {
		open, err := windowsOf(uint32(id))
		if err != nil {
			t.Fatal(err)
		}
		if len(open) > 0 {
			return
		}
		if time.Now().After(late) {
			t.Fatal("the stand-in showed no window")
		}
	}
}

// TestAskingToClose is FR-125, with real windows that stand outside the screen.
func TestAskingToClose(t *testing.T) {
	t.Parallel()
	c := computer(t)
	if open, err := c.Running(); err != nil || open {
		t.Fatalf("before one is open: %t, %v", open, err)
	}
	if err := c.AskToClose(t.Context()); err != nil {
		t.Errorf("with none open: %v", err)
	}
	stays, _ := play(t, filepath.Join(c.Data, c.Name), stubborn)
	awaitWindow(t, stays.Process.Pid)
	c.Patience = shortTime
	if err := c.AskToClose(t.Context()); !errors.Is(err, application.ErrStaysOpen) {
		t.Errorf("one that is busy: %v", err)
	}
	if open, err := c.Running(); err != nil || !open {
		t.Errorf("a busy one was ended (%v)", err)
	}
	c.Name, c.Patience = "Polite"+c.Name, patience
	closes, _ := play(t, filepath.Join(c.Data, c.Name), windowed)
	awaitWindow(t, closes.Process.Pid)
	ended := make(chan error, 1)
	go func() { ended <- closes.Wait() }()
	if err := c.AskToClose(t.Context()); err != nil {
		t.Errorf("one that is not: %v", err)
	}
	if err := <-ended; err != nil {
		t.Errorf("it did not end by itself: %v", err)
	}
}

// TestSetupsOwnFileGoes deletes the setup that runs from the folder, once it has ended.
func TestSetupsOwnFileGoes(t *testing.T) {
	t.Parallel()
	c := computer(t)
	running, input := play(t, filepath.Join(c.Folder, kept), idle)
	if err := deleteAfter(running.Process.Pid, filepath.Join(c.Folder, kept)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(shortTime)
	if gone(filepath.Join(c.Folder, kept)) {
		t.Fatal("it went while it ran")
	}
	// Its input ends, so it does.
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	_ = running.Wait()
	for late := time.Now().Add(patience); !gone(c.Folder); time.Sleep(step) {
		if time.Now().After(late) {
			t.Fatal("the folder was left")
		}
	}
}

// showWindow is a window outside the screen that closes when told to, unless it is stubborn.
func showWindow(stubborn bool) {
	var (
		define   = user32.NewProc("DefWindowProcW")
		register = user32.NewProc("RegisterClassExW")
		create   = user32.NewProc("CreateWindowExW")
		next     = user32.NewProc("GetMessageW")
		dispatch = user32.NewProc("DispatchMessageW")
	)
	const (
		toolWindow, noActivate = 0x80, 0x08000000
		visiblePopup           = 0x90000000
		outside                = -32000
	)
	type class struct {
		size, style                        uint32
		proc                               uintptr
		classExtra, windowExtra            int32
		instance, icon, cursor, background uintptr
		menu, name                         *uint16
		small                              uintptr
	}
	heard := windows.NewCallback(func(window, message, w, l uintptr) uintptr {
		if message == wmClose {
			if !stubborn {
				os.Exit(0)
			}
			return 0
		}
		done, _, _ := define.Call(window, message, w, l)
		return done
	})
	name, err := windows.UTF16PtrFromString("InkFoundrySetupTest")
	if err != nil {
		os.Exit(1)
	}
	shape := class{proc: heard, name: name}
	shape.size = uint32(unsafe.Sizeof(shape))
	_, _, _ = register.Call(uintptr(unsafe.Pointer(&shape)))
	at := outside
	made, _, _ := create.Call(toolWindow|noActivate, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(name)), visiblePopup,
		uintptr(at), uintptr(at), 10, 10, 0, 0, 0, 0)
	if made == 0 {
		os.Exit(1)
	}
	message := make([]byte, 64)
	for {
		if more, _, _ := next.Call(uintptr(unsafe.Pointer(&message[0])), 0, 0, 0); int32(more) <= 0 {
			return
		}
		_, _, _ = dispatch.Call(uintptr(unsafe.Pointer(&message[0])))
	}
}
