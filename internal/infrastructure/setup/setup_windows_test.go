package setup

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows/registry"

	"inkfoundry/internal/application"
	"inkfoundry/internal/infrastructure/home"
)

// These tests change folders of their own and a registry key of their own, never the real places.

const (
	// role makes this test program play an InkFoundry that is open: it waits for its input to end.
	// As a window it waits to be told to close.
	role     = "INKFOUNDRY_SETUP_TEST_ROLE"
	idle     = "idle"
	windowed = "window"
	stubborn = "stubborn"
	testKeys = `Software\InkFoundryTests\`
	// patience is only used up on a computer that is very busy.
	patience  = 2 * time.Minute
	shortTime = 500 * time.Millisecond
)

func TestMain(m *testing.M) {
	switch as := os.Getenv(role); as {
	case "":
		os.Exit(m.Run())
	case idle:
		_, _ = io.Copy(io.Discard, os.Stdin)
	default:
		showWindow(as == stubborn)
	}
}

func packed(t *testing.T, text string) string {
	t.Helper()
	var out bytes.Buffer
	to := gzip.NewWriter(&out)
	if _, err := to.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	if err := to.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(path, []byte(text), 0o700)); err != nil {
		t.Fatal(err)
	}
}

func holds(t *testing.T, path, want string) {
	t.Helper()
	if text, err := os.ReadFile(path); err != nil || string(text) != want {
		t.Errorf("%s holds %q (%v)", path, text, err)
	}
}

func gone(path string) bool {
	_, err := os.Stat(path)
	return errors.Is(err, os.ErrNotExist)
}

// computer is one with nothing installed. Its folders have a dollar sign, a quote and a space,
// which a script would trip over.
func computer(t *testing.T) Computer {
	t.Helper()
	top := filepath.Join(t.TempDir(), "it's $HOME here")
	c := Computer{
		Folder: filepath.Join(top, "Programs", home.Product), Data: filepath.Join(top, "Data"),
		StartMenu: filepath.Join(top, "Menu"), Desktop: filepath.Join(top, "Desktop"),
		Entry: testKeys + fmt.Sprintf("%s-%d", t.Name(), os.Getpid()), Publisher: "Somebody",
		Self: filepath.Join(top, "Downloads", "setup.exe"), Program: packed(t, "the program"),
		Name: fmt.Sprintf("InkFoundryStandIn%d%s.exe", os.Getpid(), t.Name()), Patience: patience,
	}
	write(t, c.Self, "the setup")
	for _, folder := range []string{c.StartMenu, c.Desktop} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _ = registry.DeleteKey(registry.CURRENT_USER, c.Entry) })
	return c
}

func TestInstallingAndUninstalling(t *testing.T) {
	t.Parallel()
	c := computer(t)
	setup := application.Setup{Computer: c, Log: quiet{}, Version: "1.8.0"}
	silent := func(int, string) {}
	if now, err := c.Look(); err != nil || now != (application.Present{Folder: c.Folder}) {
		t.Fatalf("to begin with: %+v, %v", now, err)
	}
	both := application.Extras{StartMenu: true, Desktop: true}
	// Again is a repair, which finds all of it there.
	for range 2 {
		if err := setup.Install(both, silent); err != nil {
			t.Fatal(err)
		}
	}
	holds(t, filepath.Join(c.Folder, home.Program), "the program")
	holds(t, filepath.Join(c.Folder, kept), "the setup")
	if now, err := c.Look(); err != nil || now != (application.Present{Version: "1.8.0", Folder: c.Folder, Extras: both}) {
		t.Errorf("installed: %+v, %v", now, err)
	}
	err := withShortcut(link(c.Desktop), func(shortcut *ole.IDispatch) error {
		target, err := oleutil.GetProperty(shortcut, targetPart)
		if err == nil && !strings.EqualFold(target.ToString(), c.program()) {
			t.Errorf("the shortcut leads to %s", target.ToString())
		}
		return err
	})
	if err != nil {
		t.Error(err)
	}
	write(t, filepath.Join(c.Data, "tablets.json"), "{}")
	if err := setup.Remove(false, silent); err != nil {
		t.Fatal(err)
	}
	holds(t, filepath.Join(c.Data, "tablets.json"), "{}")
	for _, path := range []string{c.Folder, link(c.StartMenu), link(c.Desktop)} {
		if !gone(path) {
			t.Errorf("%s was left", path)
		}
	}
	// A second time finds nothing to do and is no fault.
	if err := setup.Remove(true, silent); err != nil || !gone(c.Data) {
		t.Errorf("forgetting as well: %v", err)
	}
	if now, err := c.Look(); err != nil || now.Version != "" {
		t.Errorf("Windows still lists %q (%v)", now.Version, err)
	}
}

// TestNobodyElsesFileGoes leaves a folder that holds something setup did not put there.
func TestNobodyElsesFileGoes(t *testing.T) {
	t.Parallel()
	c := computer(t)
	mine := filepath.Join(c.Folder, "mine.txt")
	write(t, mine, "mine")
	write(t, c.program()+".old", "left by an update")
	if err := errors.Join(c.PutProgram(), c.DeleteProgram()); err != nil {
		t.Fatal(err)
	}
	holds(t, mine, "mine")
	if !gone(c.program()) || !gone(c.program()+".old") {
		t.Error("the program was left")
	}
}

// TestHandingOver is FR-089: an InkFoundry that updates itself gets the program from a newer setup,
// which then takes the place of the one kept beside it. One that runs from elsewhere keeps none.
func TestHandingOver(t *testing.T) {
	t.Parallel()
	c := computer(t)
	write(t, filepath.Join(c.Folder, kept), "the setup before")
	for folder, installed := range map[string]bool{c.Folder: true, t.TempDir(): false} {
		to := filepath.Join(folder, home.Program+".new")
		if err := c.HandOver(to); err != nil {
			t.Fatal(err)
		}
		holds(t, to, "the program")
		if copied := filepath.Join(folder, kept); installed {
			holds(t, copied, "the setup")
		} else if !gone(copied) {
			t.Errorf("a setup was left in %s", folder)
		}
	}
	if !gone(c.program()) {
		t.Error("setup put the program in place itself")
	}
	c.Program = ""
	if err := c.HandOver(c.program()); err == nil {
		t.Error("a setup with no program handed one over")
	}
}

func TestADamagedSetup(t *testing.T) {
	t.Parallel()
	c := computer(t)
	write(t, c.program(), "the one before")
	whole := c.Program
	for name, program := range map[string]string{"none": "", "no archive": "nonsense", "cut short": whole[:len(whole)-6]} {
		c.Program = program
		if err := c.PutProgram(); err == nil {
			t.Errorf("%s: it was installed", name)
		}
		holds(t, c.program(), "the one before")
	}
}

func TestWhatWindowsLists(t *testing.T) {
	t.Parallel()
	c := computer(t)
	if err := errors.Join(c.PutProgram(), c.KeepSetup(), c.Enter("1.8.0")); err != nil {
		t.Fatal(err)
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, c.Entry, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	for name, want := range map[string]string{
		"DisplayName": "InkFoundry", "Publisher": "Somebody", "DisplayIcon": c.program(),
		"ModifyPath": `"` + filepath.Join(c.Folder, kept) + `"`, "UninstallString": `"` + filepath.Join(c.Folder, kept) + `" -uninstall`,
	} {
		if got, _, err := key.GetStringValue(name); err != nil || got != want {
			t.Errorf("%s is %q (%v), want %q", name, got, err, want)
		}
	}
	// FR-127: only the installed program changes what is listed.
	for _, run := range []struct{ path, lists string }{{c.Self, "1.8.0"}, {strings.ToUpper(c.program()), "1.9.0"}} {
		err := amend(c.Entry, run.path, "1.9.0")
		if got, listErr := c.listed(); err != nil || listErr != nil || got != run.lists {
			t.Errorf("after %s ran Windows lists %s (%v, %v)", run.path, got, err, listErr)
		}
	}
	if err := amend(c.Entry+"-none", c.program(), "1.9.0"); err != nil {
		t.Errorf("with nothing installed: %v", err)
	}
}

type quiet struct{}

func (quiet) Line(string) {}
