package web

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"inkfoundry/internal/domain"
)

// told answers one address and nothing else.
type told map[string]string

func (a told) RoundTrip(r *http.Request) (*http.Response, error) {
	text, there := a[r.URL.String()]
	status := http.StatusOK
	if !there {
		status = http.StatusForbidden
	}
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Body: io.NopCloser(strings.NewReader(text)), Request: r}, nil
}

// TestTheNewestRelease is FR-139, read as GitHub writes it.
func TestTheNewestRelease(t *testing.T) {
	t.Parallel()
	const address = "https://api.github.com/repos/owner/name/releases/latest"
	sum := strings.Repeat("ab", 32)
	answer := `{"tag_name": "v1.3.0", "html_url": "https://example.com/1.3.0", "draft": false, "assets": [
		{"name": "Other.dmg", "size": 7, "digest": "sha256:cd", "browser_download_url": "https://example.com/other"},
		{"name": "Setup.exe", "size": 9, "digest": "sha256:` + sum + `", "browser_download_url": "https://example.com/setup"}]}`
	newest := func(text string) (domain.Release, error) {
		return Releases{Client: NewClient(told{address: text}), Repository: "owner/name", Setup: "Setup.exe"}.Newest(t.Context())
	}
	want := domain.Release{Version: "1.3.0", Page: "https://example.com/1.3.0", Setup: domain.File{URL: "https://example.com/setup", SHA256: sum, Size: 9}}
	if got, err := newest(answer); err != nil || got != want {
		t.Errorf("got %+v, %v", got, err)
	}
	if got, err := newest(strings.Replace(answer, "Setup.exe", "Another.exe", 1)); err != nil || got.ReplacesItself() {
		t.Errorf("a release without the file gave %+v, %v", got, err)
	}
	if _, err := newest("<!DOCTYPE html>"); err == nil {
		t.Error("a page was read as a release")
	}
	if _, err := (Releases{Client: NewClient(told{}), Repository: "owner/name"}).Newest(t.Context()); err == nil {
		t.Error("a refusal was read as a release")
	}
}
