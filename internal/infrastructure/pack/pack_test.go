package pack

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func files(names ...string) []tar.Header {
	var all []tar.Header
	for _, n := range names {
		all = append(all, tar.Header{Name: n, Typeflag: tar.TypeReg, Mode: 0o644})
	}
	return all
}

// archive packs entries whose contents are their own names.
func archive(t *testing.T, entries []tar.Header) string {
	t.Helper()
	var packed bytes.Buffer
	squeeze := gzip.NewWriter(&packed)
	w := tar.NewWriter(squeeze)
	for _, e := range entries {
		if e.Typeflag == tar.TypeReg {
			e.Size = int64(len(e.Name))
		}
		if err := w.WriteHeader(&e); err != nil {
			t.Fatal(err)
		}
		if e.Typeflag == tar.TypeReg {
			if _, err := w.Write([]byte(e.Name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := squeeze.Close(); err != nil {
		t.Fatal(err)
	}
	return write(t, packed.Bytes())
}

func write(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "package")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func whole() []tar.Header {
	return append([]tar.Header{{Name: "app/", Typeflag: tar.TypeDir, Mode: 0o755}},
		files("app/app", "app/icon.png", "app/external.manifest.json", "app/LICENSE")...)
}

func TestAPackageIsOpened(t *testing.T) {
	t.Parallel()
	pieces, err := Unpack(archive(t, whole()), "app", filepath.Join(t.TempDir(), "app"))
	if err != nil || len(pieces) != 4 {
		t.Fatalf("got %v, %v", pieces, err)
	}
	for _, p := range pieces {
		body, err := os.ReadFile(p.Path)
		if err != nil || string(body) != "app/"+p.Name || int64(len(body)) != p.Size {
			t.Errorf("%s holds %q (%v)", p.Name, body, err)
		}
		if sum := fmt.Sprintf("%x", sha256.Sum256(body)); p.SHA256 != sum {
			t.Errorf("%s: the sum is %s, want %s", p.Name, p.SHA256, sum)
		}
	}
}

// TestWhatIsRefused is FR-069.
func TestWhatIsRefused(t *testing.T) {
	t.Parallel()
	with := func(more ...tar.Header) string { return archive(t, append(whole(), more...)) }
	for name, path := range map[string]string{
		"a path outside":          with(files("../escaped")...),
		"a path that climbs":      with(files("app/../../escaped")...),
		"a whole path":            with(files("/etc/escaped")...),
		"a Windows path":          with(files(`app/..\..\escaped`)...),
		"another folder":          with(files("other/icon.png")...),
		"a file not of the app":   with(files("app/extra")...),
		"a folder within":         with(tar.Header{Name: "app/more/", Typeflag: tar.TypeDir}),
		"a link":                  with(tar.Header{Name: "app/NOTICE.md", Linkname: "/etc/passwd", Typeflag: tar.TypeSymlink}),
		"a hard link":             with(tar.Header{Name: "app/NOTICE.md", Linkname: "app/app", Typeflag: tar.TypeLink}),
		"one file twice":          with(files("app/app")...),
		"no program":              archive(t, files("app/icon.png", "app/external.manifest.json")),
		"no icon":                 archive(t, files("app/app", "app/external.manifest.json")),
		"no manifest":             archive(t, files("app/app", "app/icon.png")),
		"another app's":           archive(t, files("else/else", "else/icon.png", "else/external.manifest.json")),
		"nothing":                 archive(t, nil),
		"not an archive":          write(t, []byte("hello")),
		"an archive cut short":    cut(t, archive(t, whole())),
		"a file that is not here": filepath.Join(t.TempDir(), "none"),
	} {
		folder := t.TempDir()
		into := filepath.Join(folder, "in", "app")
		if pieces, err := Unpack(path, "app", into); err == nil {
			t.Errorf("%s was accepted: %v", name, pieces)
		}
		if _, err := os.Stat(into); !os.IsNotExist(err) {
			t.Errorf("%s left files behind", name)
		}
		if _, err := os.Stat(filepath.Join(folder, "escaped")); err == nil {
			t.Errorf("%s wrote outside its folder", name)
		}
	}
}

func cut(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return write(t, body[:len(body)/2])
}
