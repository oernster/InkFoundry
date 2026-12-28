package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"remarkablepro-common/application/lookup"
	"remarkablepro-common/infrastructure/placesearch"

	"inkfoundry/internal/application"
)

// lookupTime is how long one question of a place lookup may take.
const lookupTime = 20 * time.Second

var (
	errNoCountry = errors.New("a postcode needs its country after a comma, such as SW1A 1AA, UK")
	errNothing   = errors.New("type a town or a postcode first")
	errRegion    = errors.New("nobody could say which warnings that place gets; try the nearest town")
)

// Places looks a town or a postcode up with the shared module's own search, for the apps that show
// one place.
type Places struct{ client *http.Client }

// NewPlaces asks with the client's own rules, HTTPS alone among them.
func NewPlaces(c *Client) Places {
	return Places{&http.Client{Transport: named{c.http.Transport}, CheckRedirect: c.http.CheckRedirect, Timeout: lookupTime}}
}

// Find lists the places that match. The settings of one are asked for only when it is chosen.
func (p Places) Find(ctx context.Context, typed string) ([]application.Place, error) {
	matches, err := placesearch.Search(ctx, p.client, typed)
	if err != nil {
		return nil, worded(err)
	}
	found := make([]application.Place, len(matches))
	for i, m := range matches {
		found[i] = application.Place{Label: m.Label, Settings: func(ctx context.Context) ([]byte, error) {
			settings, err := placesearch.Settings(ctx, p.client, m)
			return settings, worded(err)
		}}
	}
	return found, nil
}

// worded says a fault of the search as this program does. The address that was asked holds the
// place, so it is left out.
func worded(err error) error {
	for _, as := range []struct{ is, say error }{
		{lookup.ErrNotFound, application.ErrNoPlace}, {lookup.ErrNoCountry, errNoCountry},
		{lookup.ErrQuery, errNothing}, {lookup.ErrRegion, errRegion},
	} {
		if errors.Is(err, as.is) {
			return as.say
		}
	}
	if asked, ok := errors.AsType[*url.Error](err); ok {
		return asked.Err
	}
	return err
}

// named sends this program's name with each request.
type named struct{ over http.RoundTripper }

func (n named) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("User-Agent", agent)
	over := n.over
	if over == nil {
		over = http.DefaultTransport
	}
	return over.RoundTrip(r)
}
