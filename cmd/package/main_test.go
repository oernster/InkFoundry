package main

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"inkfoundry/internal/infrastructure/pack"
)

// program is the head of one for a machine, which is all that is looked at.
func program(t *testing.T, machine elf.Machine) string {
	t.Helper()
	head := elf.Header64{Type: uint16(elf.ET_EXEC), Machine: uint16(machine), Version: uint32(elf.EV_CURRENT)}
	copy(head.Ident[:], elf.ELFMAG)
	head.Ident[elf.EI_CLASS], head.Ident[elf.EI_DATA], head.Ident[elf.EI_VERSION] = byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT)
	head.Ehsize = uint16(binary.Size(head))
	var body bytes.Buffer
	if err := binary.Write(&body, binary.LittleEndian, head); err != nil {
		t.Fatal(err)
	}
	return body.String()
}

// repository is an app's as its build leaves it, with some files changed; an empty one is left out.
func repository(t *testing.T, change map[string]string) string {
	t.Helper()
	files := map[string]string{
		"VERSION": "1.2.3\n", "LICENSE": "the licence", "NOTICE.md": "the notices", "README.md": "not for the tablet",
		"build/sample/sample": program(t, elf.EM_AARCH64), "build/sample/icon.png": "an icon",
		"build/sample/external.manifest.json": `{"id": "sample", "name": "Sample", "version": "1.2.3"}`,
		"build/sources/notes.txt":             "kept from its making",
	}
	for name, body := range change {
		files[name] = body
	}
	folder := t.TempDir()
	for name, body := range files {
		if body == "" {
			continue
		}
		path := filepath.Join(folder, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

// TestWhatAPackageHolds is FR-103.
func TestWhatAPackageHolds(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change map[string]string
		holds  string
	}{
		"all its papers": {nil, "LICENSE NOTICE.md external.manifest.json icon.png sample"},
		"no notices":     {map[string]string{"NOTICE.md": ""}, "LICENSE external.manifest.json icon.png sample"},
	} {
		repo := repository(t, c.change)
		path, pieces, err := packageOf(repo, filepath.Join(t.TempDir(), "out"))
		if err != nil {
			t.Fatal(name, err)
		}
		if filepath.Base(path) != "sample-1.2.3.tar.gz" || pack.Names(pieces) != c.holds {
			t.Errorf("%s: %s holds %s", name, path, pack.Names(pieces))
		}
		again, _, err := packageOf(repo, t.TempDir())
		if err != nil {
			t.Fatal(name, err)
		}
		if one, two := read(t, path), read(t, again); !bytes.Equal(one, two) {
			t.Errorf("%s: the same files made two different packages", name)
		}
		if left, _ := os.ReadDir(filepath.Dir(path)); len(left) != 1 {
			t.Errorf("%s: %d things are left beside the package", name, len(left)-1)
		}
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestWhatIsNotPackaged(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]map[string]string{
		"an older build":            {"VERSION": "1.2.4\n"},
		"no version":                {"VERSION": ""},
		"no licence":                {"LICENSE": ""},
		"no icon":                   {"build/sample/icon.png": ""},
		"no build":                  {"build/sample/external.manifest.json": ""},
		"two builds":                {"build/other/external.manifest.json": "{}"},
		"a manifest that is broken": {"build/sample/external.manifest.json": "{"},
		"a manifest of another app": {"build/sample/external.manifest.json": `{"id": "other", "name": "Other", "version": "1.2.3"}`},
		"a manifest with no name":   {"build/sample/external.manifest.json": `{"id": "sample", "version": "1.2.3"}`},
		"a program for a computer":  {"build/sample/sample": program(t, elf.EM_X86_64)},
		"something else":            {"build/sample/sample": "hello"},
	} {
		out := t.TempDir()
		if path, _, err := packageOf(repository(t, change), out); err == nil {
			t.Errorf("%s was made into %s", name, path)
		}
		if left, _ := os.ReadDir(out); len(left) != 0 {
			t.Errorf("%s left %s behind", name, left[0].Name())
		}
	}
}
