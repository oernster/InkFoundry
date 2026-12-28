// Package web fetches InkFoundry's downloads: the catalogue, the packages and the files of a
// preparation. It asks over HTTPS alone and sends nothing about the user.
package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/infrastructure/pack"
)

const (
	agent = "InkFoundry"
	// stall is how long a server may send nothing before it is given up.
	stall = 30 * time.Second
	// maxHops is how many times a server may send the request elsewhere.
	maxHops = 5

	folderPerm = 0o700
)

// ErrMissing is an address with nothing at it.
var ErrMissing = errors.New("the server answered 404 Not Found")

var (
	errNotHTTPS = errors.New("the server sent the request to an address without https")
	errHops     = errors.New("the server kept sending the request elsewhere")
	errStalled  = errors.New("the server stopped sending")
	errTooMuch  = errors.New("the answer is too long")
	errTooLong  = errors.New("the file is larger than the catalogue says")
)

// Client asks servers.
type Client struct {
	http  *http.Client
	stall time.Duration
}

// NewClient makes one over a transport; nil is the standard one.
func NewClient(transport http.RoundTripper) *Client {
	return &Client{stall: stall, http: &http.Client{Transport: transport, CheckRedirect: func(to *http.Request, before []*http.Request) error {
		if to.URL.Scheme != "https" {
			return errNotHTTPS
		}
		if len(before) > maxHops {
			return errHops
		}
		return nil
	}}}
}

// get hands the body of an address to read. The request ends when nothing arrives for a while.
func (c *Client) get(ctx context.Context, address string, read func(io.Reader) error) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	watch := time.AfterFunc(c.stall, func() { stop(errStalled) })
	defer watch.Stop()
	err := c.ask(ctx, address, func(body io.Reader) error {
		return read(reading(func(p []byte) (int, error) {
			n, err := body.Read(p)
			watch.Reset(c.stall)
			return n, err
		}))
	})
	if given := context.Cause(ctx); given != nil {
		// Why it was ended says more than that it was. It holds without an error too: a server
		// that is given up can still end its answer as if that were the whole of it.
		err = given
	}
	if err != nil {
		return fmt.Errorf("fetch %s: %w", address, err)
	}
	return nil
}

// Read gives what is at an address, up to a length; more than that is refused.
func (c *Client) Read(ctx context.Context, address string, most int64) ([]byte, error) {
	var text []byte
	err := c.get(ctx, address, func(body io.Reader) error {
		var err error
		text, err = io.ReadAll(io.LimitReader(body, most+1))
		if err == nil && int64(len(text)) > most {
			err = errTooMuch
		}
		return err
	})
	return text, err
}

func (c *Client) ask(ctx context.Context, address string, read func(io.Reader) error) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	if request.URL.Scheme != "https" {
		return errNotHTTPS
	}
	request.Header.Set("User-Agent", agent)
	answer, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = answer.Body.Close() }()
	if answer.StatusCode == http.StatusNotFound {
		return ErrMissing
	}
	if answer.StatusCode != http.StatusOK {
		return fmt.Errorf("the server answered %s", answer.Status)
	}
	return read(answer.Body)
}

type reading func([]byte) (int, error)

func (r reading) Read(p []byte) (int, error) { return r(p) }

// Downloads fetches files to a folder that holds nothing else, so clearing it is safe.
type Downloads struct {
	Client *Client
	Folder string
}

// Fetch saves a file and gives its path with the SHA-256 of what arrived.
func (d Downloads) Fetch(ctx context.Context, f domain.File, progress func(got int64)) (path, sum string, err error) {
	if err := os.MkdirAll(d.Folder, folderPerm); err != nil {
		return "", "", fmt.Errorf("make the folder for downloads: %w", err)
	}
	path = filepath.Join(d.Folder, f.SHA256)
	file, err := os.Create(path)
	if err != nil {
		return "", "", fmt.Errorf("save a download: %w", err)
	}
	hash := sha256.New()
	err = d.Client.get(ctx, f.URL, func(body io.Reader) error {
		var got int64
		counted := reading(func(p []byte) (int, error) {
			n, err := body.Read(p)
			if n > 0 {
				got += int64(n)
				progress(min(got, f.Size))
			}
			return n, err
		})
		// One byte more than was stated is enough to know that it is too long.
		n, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(counted, f.Size+1))
		if err == nil && n > f.Size {
			err = errTooLong
		}
		return err
	})
	if err = errors.Join(err, file.Close()); err != nil {
		return "", "", errors.Join(err, os.Remove(path))
	}
	return path, hex.EncodeToString(hash.Sum(nil)), nil
}

// Unpack opens an app's package beside it.
func (d Downloads) Unpack(path, id string) ([]application.Piece, error) {
	return pack.Unpack(path, id, filepath.Join(d.Folder, "apps", id))
}

// Clear deletes the folder.
func (d Downloads) Clear() error {
	if err := os.RemoveAll(d.Folder); err != nil {
		return fmt.Errorf("clear the downloads: %w", err)
	}
	return nil
}
