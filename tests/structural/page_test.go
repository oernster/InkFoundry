package structural

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// These tests hold the page to its rules.

func pageFiles(t *testing.T, extensions ...string) []string {
	t.Helper()
	return files(t, "frontend/src", func(p string) bool {
		for _, e := range extensions {
			if filepath.Ext(p) == e {
				return true
			}
		}
		return false
	})
}

// TestColoursHaveOneHome keeps every colour in theme.css.
func TestColoursHaveOneHome(t *testing.T) {
	t.Parallel()
	colour := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|\b(rgb|hsl)a?\(`)
	for _, f := range pageFiles(t, ".ts", ".tsx", ".css") {
		if filepath.Base(f) == "theme.css" {
			continue
		}
		// The page's root element is named with the same sign.
		if found := colour.FindString(strings.ReplaceAll(contents(t, f), "#root", "")); found != "" {
			t.Errorf("%s holds the colour %s; its home is theme.css", f, found)
		}
	}
}

// TestThePageReachesNothing holds NFR-PRIV-001 on the page's side: whatever goes out goes through Go.
func TestThePageReachesNothing(t *testing.T) {
	t.Parallel()
	out := regexp.MustCompile(`\bfetch\(|XMLHttpRequest|WebSocket|EventSource|sendBeacon|https?://|url\(`)
	for _, f := range append(pageFiles(t, ".ts", ".tsx", ".css"), filepath.Join(root, "frontend", "index.html")) {
		if found := out.FindString(contents(t, f)); found != "" {
			t.Errorf("%s uses %s", f, found)
		}
	}
}

// TestThePageCallsThroughOneFile keeps the calls that can be refused behind api.ts, which hands
// every refusal on.
func TestThePageCallsThroughOneFile(t *testing.T) {
	t.Parallel()
	for _, f := range pageFiles(t, ".ts", ".tsx") {
		folder := filepath.Base(filepath.Dir(f))
		if filepath.Base(f) == "api.ts" || folder == "testing" || strings.Contains(f, ".test.") {
			continue
		}
		if strings.Contains(contents(t, f), "window.go") || strings.Contains(contents(t, f), "window.runtime") {
			t.Errorf("%s calls the program itself; api.ts does that", f)
		}
	}
}
