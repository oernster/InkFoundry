package web

import "net/http"

// signed adds a token to what is asked of one server. No other server is shown it, wherever a
// request is sent on to.
type signed struct {
	host, token string
	then        http.RoundTripper
}

// Signed is a transport that signs requests to a host; without a token it is the standard one.
// It is for the command that writes the catalogue: InkFoundry itself signs nothing.
func Signed(host, token string) http.RoundTripper {
	if token == "" {
		return nil
	}
	return signed{host: host, token: token, then: http.DefaultTransport}
}

// RoundTrip asks, leaving the request it was given as it is.
func (s signed) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Scheme == "https" && r.URL.Host == s.host {
		r = r.Clone(r.Context())
		r.Header.Set("Authorization", "Bearer "+s.token)
	}
	return s.then.RoundTrip(r)
}
