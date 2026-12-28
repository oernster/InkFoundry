package pack

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

const (
	programMode = 0o755
	paperMode   = 0o644
	// maxManifest bounds the manifest, which is a few lines.
	maxManifest = 1 << 16
)

// About is what a manifest says of its app.
type About struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

// ReadAbout reads a manifest, which has to name its app and the version.
func ReadAbout(path string) (About, error) {
	file, err := os.Open(path)
	if err != nil {
		return About{}, err
	}
	defer func() { _ = file.Close() }()
	var a About
	if err := json.NewDecoder(io.LimitReader(file, maxManifest)).Decode(&a); err != nil {
		return About{}, fmt.Errorf("read %s: %w", path, err)
	}
	if !domain.IsID(a.ID) || a.Name == "" || a.Version == "" {
		return About{}, fmt.Errorf("%s does not state a proper id, a name and a version", path)
	}
	return a, nil
}

// FileName is what the package of an app's version is called.
func FileName(id, version string) string { return id + "-" + version + ".tar.gz" }

// Make writes the package of an app into a folder and gives its path (FR-103). built holds the
// app's own files as its build left them; papers holds its licence and notices. The package is
// opened again before it is given, so one that InkFoundry would refuse is never made. The same
// files make the same package, whenever that is.
func Make(id, version, built, papers, into string) (string, []application.Piece, error) {
	path := filepath.Join(into, FileName(id, version))
	if err := writeTo(path, id, built, papers); err != nil {
		return "", nil, errors.Join(fmt.Errorf("make the package of %s: %w", id, err), os.Remove(path))
	}
	trial, err := os.MkdirTemp(into, "trial")
	if err != nil {
		return "", nil, err
	}
	pieces, err := Unpack(path, id, filepath.Join(trial, id))
	if err = errors.Join(err, os.RemoveAll(trial)); err != nil {
		return "", nil, errors.Join(err, os.Remove(path))
	}
	return path, pieces, nil
}

func writeTo(path, id, built, papers string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	squeeze, err := gzip.NewWriterLevel(file, gzip.BestCompression)
	if err != nil {
		return errors.Join(err, file.Close())
	}
	archive := tar.NewWriter(squeeze)
	return errors.Join(fill(archive, id, built, papers), archive.Close(), squeeze.Close(), file.Close())
}

func fill(archive *tar.Writer, id, built, papers string) error {
	for _, name := range Needed(id) {
		if err := add(archive, id, filepath.Join(built, name)); err != nil {
			return err
		}
	}
	for _, name := range Papers() {
		// An app may have no notices; a licence it must have.
		if err := add(archive, id, filepath.Join(papers, name)); err != nil && (name == Licence || !errors.Is(err, os.ErrNotExist)) {
			return err
		}
	}
	return nil
}

func add(archive *tar.Writer, id, path string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	name, mode := filepath.Base(path), int64(paperMode)
	if name == id {
		mode = programMode
	}
	if err := archive.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: id + "/" + name, Mode: mode, Size: int64(len(body))}); err != nil {
		return err
	}
	_, err = archive.Write(body)
	return err
}

// Names are the files of pieces, in order.
func Names(pieces []application.Piece) string {
	var all []string
	for _, p := range pieces {
		all = append(all, p.Name)
	}
	slices.Sort(all)
	return strings.Join(all, " ")
}
