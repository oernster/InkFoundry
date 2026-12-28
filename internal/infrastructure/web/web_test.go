package web

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"inkfoundry/internal/domain"
)

// server answers over HTTPS on this computer alone.
func server(t *testing.T, answer http.HandlerFunc) (*Client, string) {
	t.Helper()
	s := httptest.NewTLSServer(answer)
	t.Cleanup(s.Close)
	return NewClient(s.Client().Transport), s.URL
}

func says(text string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(text)) }
}

func file(url, text string) domain.File {
	return domain.File{URL: url, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(text))), Size: int64(len(text))}
}

func ignore(int64) {}

func TestADownloadArrives(t *testing.T) {
	t.Parallel()
	const text = "the contents of a file"
	var asked *http.Request
	client, url := server(t, func(w http.ResponseWriter, r *http.Request) { asked = r; says(text)(w, r) })
	d := Downloads{Client: client, Folder: filepath.Join(t.TempDir(), "downloads")}
	want, last := file(url, text), int64(0)
	path, sum, err := d.Fetch(t.Context(), want, func(got int64) { last = got })
	if err != nil || sum != want.SHA256 || last != want.Size {
		t.Fatalf("got the sum %s after %d bytes, %v", sum, last, err)
	}
	if body, err := os.ReadFile(path); err != nil || string(body) != text {
		t.Errorf("saved %q, %v", body, err)
	}
	if asked.UserAgent() != agent || asked.Header.Get("Cookie") != "" || asked.Header.Get("Referer") != "" {
		t.Errorf("the request told more than its name: %v", asked.Header)
	}
	if err := d.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(d.Folder); !os.IsNotExist(err) {
		t.Error("the downloads were not cleared")
	}
}

// TestAnotherFile gives the sum of what arrived, never the one that was hoped for.
func TestAnotherFile(t *testing.T) {
	t.Parallel()
	client, url := server(t, says("altered"))
	d := Downloads{Client: client, Folder: t.TempDir()}
	want := file(url, "correct")
	if _, sum, err := d.Fetch(t.Context(), want, ignore); err != nil || sum == want.SHA256 || sum != file("", "altered").SHA256 {
		t.Errorf("got %s, %v", sum, err)
	}
}

func TestDownloadsThatFail(t *testing.T) {
	t.Parallel()
	gone, stop := context.WithCancel(t.Context())
	stop()
	for name, c := range map[string]struct {
		ctx    context.Context
		answer http.HandlerFunc
		want   error
	}{
		"too long":    {t.Context(), says(strings.Repeat("x", 5000)), errTooLong},
		"not there":   {t.Context(), http.NotFound, nil},
		"stopped":     {gone, says("text"), context.Canceled},
		"without tls": {t.Context(), http.RedirectHandler("http://example.com/", http.StatusFound).ServeHTTP, errNotHTTPS},
		"for ever on": {t.Context(), func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/", http.StatusFound) }, errHops},
		"cut short": {t.Context(), func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "9")
			_, _ = w.Write([]byte("four"))
		}, nil},
		"then silence": {t.Context(), func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("a"))
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}, errStalled},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, url := server(t, c.answer)
			client.stall = 300 * time.Millisecond
			d := Downloads{Client: client, Folder: t.TempDir()}
			_, _, err := d.Fetch(c.ctx, file(url, "text"), ignore)
			if err == nil || c.want != nil && !errors.Is(err, c.want) {
				t.Errorf("got %v, want %v", err, c.want)
			}
			if left, _ := os.ReadDir(d.Folder); len(left) != 0 {
				t.Errorf("half a file was left: %v", left)
			}
		})
	}
	if _, _, err := (Downloads{Client: NewClient(nil), Folder: t.TempDir()}).Fetch(t.Context(), file("http://example.com/x", ""), ignore); !errors.Is(err, errNotHTTPS) {
		t.Errorf("an address without https was asked: %v", err)
	}
}

// TestAGivenUpFetchIsNeverWhole: a server that was given up can still end its answer as if it
// were whole, which under load came first now and then. Reading on without an error is that.
func TestAGivenUpFetchIsNeverWhole(t *testing.T) {
	t.Parallel()
	client, url := server(t, func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	client.stall = 100 * time.Millisecond
	err := client.get(t.Context(), url, func(body io.Reader) error {
		_, _ = io.Copy(io.Discard, body)
		return nil
	})
	if !errors.Is(err, errStalled) {
		t.Errorf("got %v, want %v", err, errStalled)
	}
}

func TestTheCatalogueIsFetched(t *testing.T) {
	t.Parallel()
	long, url := server(t, says(strings.Repeat(" ", maxCatalogue+1)))
	if _, err := (Catalogue{Client: long, Address: url}).Fetch(t.Context()); !errors.Is(err, errCatalogueTooLong) {
		t.Errorf("a catalogue without end: %v", err)
	}
	const text = `{"format":1,"inkFoundry":{"version":"1.0.0","page":"https://example.com/"},"apps":[{"id":"sample","name":"Sample",
		"version":"1.0","room":1,"package":{"url":"https://example.com/p","size":1,
		"sha256":"abababababababababababababababababababababababababababababababab"}}]}`
	good, url := server(t, says(text))
	if c, err := (Catalogue{Client: good, Address: url}).Fetch(t.Context()); err != nil || len(c.Apps) != 1 {
		t.Errorf("got %+v, %v", c, err)
	}
	bad, url := server(t, http.NotFound)
	if _, err := (Catalogue{Client: bad, Address: url}).Fetch(t.Context()); err == nil {
		t.Error("a missing catalogue was accepted")
	}
}
