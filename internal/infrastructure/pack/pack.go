// Package pack opens an app's package: a .tar.gz of one folder, named after the app, with
// the files AppLoad needs and the licences that go with them.
package pack

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"inkfoundry/internal/application"
)

const (
	// Manifest is the file AppLoad reads about an app; Icon is its picture.
	Manifest = "external.manifest.json"
	Icon     = "icon.png"
	// Licence is the paper that every package made here holds.
	Licence = "LICENSE"

	// maxFile bounds one file of a package. The largest app is 130 MB.
	maxFile = 1 << 30

	folderPerm = 0o700
)

// Needed are the files an app cannot do without; its program is named after it.
func Needed(id string) []string { return []string{id, Icon, Manifest} }

// Papers are the files a package may hold besides.
func Papers() []string { return []string{Licence, "NOTICE.md"} }

// Unpack writes the files of the app's package into a folder. A package that holds
// anything but the app's own files is refused whole (FR-069).
func Unpack(path, id, folder string) ([]application.Piece, error) {
	pieces, err := unpack(path, id, folder)
	if err != nil {
		return nil, fmt.Errorf("the package of %s is refused: %w", id, errors.Join(err, os.RemoveAll(folder)))
	}
	return pieces, nil
}

func unpack(path, id, folder string) ([]application.Piece, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	plain, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(folder, folderPerm); err != nil {
		return nil, err
	}
	awaited := map[string]bool{}
	for _, name := range append(Needed(id), Papers()...) {
		awaited[name] = true
	}
	var pieces []application.Piece
	for archive := tar.NewReader(plain); ; {
		entry, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if entry.Typeflag == tar.TypeDir && entry.Name == id+"/" {
			continue
		}
		name, inside := strings.CutPrefix(entry.Name, id+"/")
		if entry.Typeflag != tar.TypeReg || !inside || !awaited[name] {
			return nil, fmt.Errorf("it holds %q, which is not one of the app's files", entry.Name)
		}
		// A second file of the name is refused as well.
		delete(awaited, name)
		piece, err := save(archive, filepath.Join(folder, name), name)
		if err != nil {
			return nil, err
		}
		pieces = append(pieces, piece)
	}
	for _, name := range Needed(id) {
		if awaited[name] {
			return nil, fmt.Errorf("it holds no %s", name)
		}
	}
	return pieces, nil
}

func save(from io.Reader, path, name string) (application.Piece, error) {
	file, err := os.Create(path)
	if err != nil {
		return application.Piece{}, err
	}
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(from, maxFile+1))
	if err == nil && size > maxFile {
		err = fmt.Errorf("%s is too large to be part of an app", name)
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return application.Piece{}, err
	}
	return application.Piece{Name: name, Path: path, Size: size, SHA256: hex.EncodeToString(hash.Sum(nil))}, nil
}
