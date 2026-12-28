package steplog

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// crashLog, when set, turns this test program into one that crashes with that log open.
const crashLog = "INKFOUNDRY_TEST_CRASH_LOG"

func TestMain(m *testing.M) {
	if path := os.Getenv(crashLog); path != "" {
		l, err := Open(path, time.Now)
		if err == nil {
			err = sendErrorOutput(l.file)
		}
		if err != nil {
			os.Exit(0)
		}
		go func() { panic("a planted panic") }()
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func noon() time.Time { return time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC) }

func open(t *testing.T, path string) *Log {
	t.Helper()
	l, err := Open(path, noon)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l
}

func text(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestEachLineIsKept(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "new", "InkFoundry.log")
	l := open(t, path)
	l.Line("one")
	// Read while it is open: a run that is ended here has left its line.
	if got, want := text(t, path), "2026-01-02 12:00:00  one\n"; got != want {
		t.Errorf("after one line: %q, want %q", got, want)
	}
	l.Line("two\nfaults")
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	l.Line("after the end")
	open(t, path).Line("another run")
	if got := text(t, path); strings.Count(got, "\n") != 3 || !strings.Contains(got, "two; faults\n") || !strings.HasSuffix(got, "another run\n") {
		t.Errorf("the log holds %q", got)
	}
}

func TestOnlyTheLastOfALongLogIsKept(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "InkFoundry.log")
	const line = "an old line\n"
	old := "the very first\n" + strings.Repeat(line, maxBytes/len(line)+10) + "the last\n"
	if err := os.WriteFile(path, []byte(old), filePerm); err != nil {
		t.Fatal(err)
	}
	open(t, path)
	got := text(t, path)
	if len(got) > maxBytes || !strings.HasPrefix(got, line) || !strings.HasSuffix(got, "the last\n") {
		t.Errorf("%d bytes are kept, from %q", len(got), got[:len(line)])
	}
}

func TestALogThatCannotBeOpened(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, filePerm); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(file, "InkFoundry.log"), filepath.Dir(file)} {
		l, err := Open(path, noon)
		if err == nil {
			t.Errorf("%s was opened", path)
		}
		l.Line("this must do no harm")
		if err := l.Keep(); err != nil {
			t.Errorf("keeping: %v", err)
		}
		if err := l.Close(); err != nil {
			t.Errorf("closing: %v", err)
		}
	}
}

func TestACrashLeavesItsReport(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "windows" {
		t.Skip("the error output is only moved on Windows")
	}
	path := filepath.Join(t.TempDir(), "InkFoundry.log")
	run := exec.Command(os.Args[0])
	run.Env = append(os.Environ(), crashLog+"="+path)
	if err := run.Run(); err == nil {
		t.Fatal("the program did not crash")
	}
	if got := text(t, path); !strings.Contains(got, "a planted panic") {
		t.Errorf("the log holds %q", got)
	}
}
