package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAFileIsReplacedWhole(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "folder", "file")
	for _, text := range []string{"a long first text", "short"} {
		if err := Write(path, []byte(text)); err != nil {
			t.Fatal(err)
		}
		if got, found, err := Read(path); err != nil || !found || string(got) != text {
			t.Fatalf("read %q, %v, %v; want %q", got, found, err, text)
		}
	}
	left, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(left) != 1 {
		t.Fatalf("the folder holds %v (%v), want the file alone", left, err)
	}
}

func TestAWriteThatFailsLeavesNothing(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	// A folder of that name cannot be replaced by a file.
	taken := filepath.Join(folder, "taken")
	if err := os.MkdirAll(filepath.Join(taken, "inside"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Write(taken, []byte("text")); err == nil {
		t.Fatal("writing over a folder did not fail")
	}
	if left, _ := os.ReadDir(folder); len(left) != 1 {
		t.Fatalf("half a file was left: %v", left)
	}
	if _, _, err := Read(taken); err == nil {
		t.Error("reading a folder as a file did not fail")
	}
}

func TestWhatIsNotThere(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "none")
	if _, found, err := Read(path); found || err != nil {
		t.Errorf("found %v, %v", found, err)
	}
	if err := Delete(path); err != nil {
		t.Error(err)
	}
}
