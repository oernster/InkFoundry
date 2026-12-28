package web

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// sending sends the first address on to the second. It keeps what each was shown.
type sending struct{ shown map[string]string }

func (s sending) RoundTrip(r *http.Request) (*http.Response, error) {
	s.shown[r.URL.String()] = r.Header.Get("Authorization")
	answer := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("ok")), Request: r}
	if r.URL.Host == "api.example.com" {
		answer.StatusCode = http.StatusFound
		answer.Header.Set("Location", "https://files.example.com/a")
	}
	return answer, nil
}

func TestOnlyOneServerSeesTheToken(t *testing.T) {
	t.Parallel()
	const token = "sample-token"
	s := sending{shown: map[string]string{}}
	client := NewClient(signed{host: "api.example.com", token: token, then: s})
	for _, address := range []string{"https://api.example.com/a", "https://other.example.com/a"} {
		if _, err := client.Read(t.Context(), address, 10); err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]string{"https://api.example.com/a": "Bearer " + token, "https://files.example.com/a": "", "https://other.example.com/a": ""}
	for address, saw := range want {
		if got, asked := s.shown[address]; !asked || got != saw {
			t.Errorf("%s was shown %q, want %q", address, got, saw)
		}
	}
	if Signed("api.example.com", "") != nil {
		t.Error("without a token there is still something to sign with")
	}
	if Signed("api.example.com", token) == nil {
		t.Error("a token was dropped")
	}
}

func TestWhatIsMissing(t *testing.T) {
	t.Parallel()
	client, url := server(t, http.NotFound)
	if _, err := client.Read(t.Context(), url, 10); !errors.Is(err, ErrMissing) {
		t.Errorf("got %v", err)
	}
}
