package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"inkfoundry/internal/application"
)

// services answers for the place lookups, whatever host is asked, with no network.
type services func(*http.Request) (int, string)

func (s services) RoundTrip(r *http.Request) (*http.Response, error) {
	status, text := s(r)
	if status == 0 {
		return nil, errors.New("no network")
	}
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(text)), Request: r}, nil
}

const springfields = `{"results":[
	{"name":"Springfield","latitude":37.2,"longitude":-93.3,"country_code":"US","country":"United States","admin1":"Missouri","timezone":"America/Chicago"},
	{"name":"Springfield","latitude":39.8,"longitude":-89.6,"country_code":"US","country":"United States","admin1":"Illinois","timezone":"America/Chicago"}]}`

func TestAPlaceIsFound(t *testing.T) {
	t.Parallel()
	asked := 0
	places := NewPlaces(NewClient(services(func(r *http.Request) (int, string) {
		asked++
		if r.UserAgent() != agent || r.URL.Scheme != "https" {
			t.Errorf("asked %s as %q", r.URL, r.UserAgent())
		}
		if r.URL.Query().Has("name") {
			return http.StatusOK, springfields
		}
		return http.StatusOK, `{"timezone":"America/Chicago"}`
	})))
	found, err := places.Find(t.Context(), "Springfield")
	if err != nil || len(found) != 2 || found[0].Label == found[1].Label {
		t.Fatalf("found %v, %v", found, err)
	}
	before := asked
	settings, err := found[1].Settings(t.Context())
	if err != nil || asked == before {
		t.Fatalf("the settings: %v after %d questions", err, asked-before)
	}
	if !json.Valid(settings) || !strings.Contains(string(settings), "39.8") || strings.Contains(string(settings), "37.2") {
		t.Errorf("the settings are not for the second place: %s", settings)
	}
}

// TestWhatALookupSays holds every fault to words that help and never hold the address asked.
func TestWhatALookupSays(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		typed, answer string
		status        int
		want          error
	}{
		"nothing there":         {"Nowhere", `{}`, http.StatusOK, application.ErrNoPlace},
		"nothing typed":         {" ", "", http.StatusOK, errNothing},
		"a postcode on its own": {"12345", "", http.StatusOK, errNoCountry},
		"no network":            {"Springfield", "", 0, nil},
	} {
		places := NewPlaces(NewClient(services(func(*http.Request) (int, string) { return c.status, c.answer })))
		_, err := places.Find(t.Context(), c.typed)
		if err == nil || (c.want != nil && !errors.Is(err, c.want)) || strings.Contains(err.Error(), "https") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
