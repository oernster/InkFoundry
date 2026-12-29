package program

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"inkfoundry/internal/infrastructure/home"
)

const (
	// role makes this test program play InkFoundry; diary is where it writes what it did.
	role  = "INKFOUNDRY_TEST_NEXT"
	diary = "diary.txt"
	// patience is how long the two programs may take together.
	patience = 30 * time.Second
	// lingering is how long the old program goes on after it opened the new one.
	lingering = 300 * time.Millisecond
	// newer, refuses and forgets end the file of a stand-in setup and say what it does.
	newer   = "+newer"
	refuses = "+refuses"
	forgets = "+forgets"
)

// TestMain is also the program that the tests replace while it runs and the setup it is updated from.
func TestMain(m *testing.M) {
	if to, told := strings.CutPrefix(os.Args[len(os.Args)-1], home.HandOver); told {
		if err := handOver(to); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		return
	}
	next := os.Getenv(role)
	if next == "" {
		os.Exit(m.Run())
	}
	if err := play(next); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// handOver is a setup that carries itself as the newer program.
func handOver(to string) error {
	self, err := Running()
	if err != nil {
		return err
	}
	body, err := os.ReadFile(self.Path)
	switch {
	case err != nil:
		return err
	case strings.HasSuffix(string(body), refuses):
		return errors.New("it is damaged")
	case strings.HasSuffix(string(body), forgets):
		return nil
	}
	return os.WriteFile(to, body, 0o700)
}

func play(next string) error {
	f, err := Running()
	if err != nil {
		return err
	}
	if len(os.Args) == 1 {
		if err := errors.Join(f.Replace(next), f.Reopen()); err != nil {
			return err
		}
		time.Sleep(lingering)
		return note(next, "the old one ends")
	}
	if err := errors.Join(Await(os.Args[1:], patience), f.Tidy()); err != nil {
		return errors.Join(err, note(next, err.Error()))
	}
	return note(next, "the new one runs")
}

func note(next, words string) error {
	d, err := os.OpenFile(filepath.Join(filepath.Dir(next), diary), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = d.WriteString(words + "\n")
	return errors.Join(err, d.Close())
}

func read(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o700); err != nil {
		t.Fatal(err)
	}
}

// TestAProgramReplacesItselfWhileItRuns does it for real, with this test program as InkFoundry.
func TestAProgramReplacesItselfWhileItRuns(t *testing.T) {
	t.Parallel()
	self, err := Running()
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	path, next := filepath.Join(folder, "program.exe"), filepath.Join(folder, "download")
	body := read(t, self.Path)
	write(t, path, body)
	// What follows its end changes nothing of what a program does.
	write(t, next, body+newer)
	old := exec.Command(path)
	old.Env = append(os.Environ(), role+"="+next)
	if said, err := old.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, said)
	}
	want := "the old one ends\nthe new one runs\n"
	for late := time.Now().Add(patience); read(t, filepath.Join(folder, diary)) != want; time.Sleep(lingering) {
		if time.Now().After(late) {
			t.Fatalf("the diary says %q", read(t, filepath.Join(folder, diary)))
		}
	}
	if read(t, path) != body+newer {
		t.Error("the program in place is not the new one")
	}
	for _, left := range []string{aside, fresh} {
		if _, err := os.Stat(path + left); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s was left behind: %v", left, err)
		}
	}
	// The new one may still be ending; its file cannot be deleted before that.
	for late := time.Now().Add(patience); os.Remove(path) != nil && time.Now().Before(late); time.Sleep(lingering) {
	}
}

// TestAReplacementThatFails leaves the program as it was.
func TestAReplacementThatFails(t *testing.T) {
	t.Parallel()
	self, err := Running()
	if err != nil {
		t.Fatal(err)
	}
	folder, body := t.TempDir(), read(t, self.Path)
	f, next := File{Path: filepath.Join(folder, "program.exe")}, filepath.Join(folder, "download")
	write(t, f.Path, "old")
	if err := f.Replace(next); err == nil {
		t.Error("a download that is not there was put in place")
	}
	for setup, why := range map[string]string{
		"no program": "did not hand over", body + refuses: "it is damaged", body + forgets: errNothing.Error(),
	} {
		write(t, next, setup)
		if err := f.Replace(next); err == nil || !strings.Contains(err.Error(), why) || read(t, f.Path) != "old" {
			t.Errorf("want %q, got %v", why, err)
		}
	}
	write(t, next, body+newer)
	// A folder that holds something cannot be cleared away for the old program to step aside.
	if err := os.MkdirAll(filepath.Join(f.Path+aside, "kept"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := f.Replace(next); err == nil || read(t, f.Path) != "old" {
		t.Errorf("got %v", err)
	}
	if _, err := os.Stat(f.Path + fresh); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the new one was left beside it: %v", err)
	}
	if err := (File{}).Replace(next); err == nil {
		t.Error("a program with no file was replaced")
	}
	if err := (File{Path: filepath.Join(folder, "none.exe")}).Reopen(); err == nil {
		t.Error("a program that is not there was opened")
	}
}

func TestWaiting(t *testing.T) {
	t.Parallel()
	if err := Await([]string{"other"}, time.Hour); err != nil {
		t.Errorf("nothing to wait for: %v", err)
	}
	if err := Await([]string{after + "one"}, time.Hour); err == nil {
		t.Error("a process of no number was waited for")
	}
	if err := Await([]string{after + fmt.Sprint(os.Getpid())}, time.Millisecond); !errors.Is(err, errStillThere) {
		t.Errorf("this very process: got %v", err)
	}
	if strings.Contains(after, " ") {
		t.Error("what a reopened program is told is one argument")
	}
}
