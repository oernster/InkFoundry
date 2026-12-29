package application_test

import (
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

// TestTheNewestInkFoundry is FR-139: whichever of the list and GitHub names the newer one is offered.
func TestTheNewestInkFoundry(t *testing.T) {
	t.Parallel()
	release := func(version string) domain.Release {
		return domain.Release{Version: version, Page: "https://example.com/" + version,
			Setup: domain.File{URL: "https://example.com/setup/" + version, SHA256: strings.Repeat("ab", 32), Size: 9}}
	}
	unfinished := release("1.3.0")
	unfinished.Setup = domain.File{}
	damaged := release("1.3.0")
	damaged.Setup.SHA256 = "none"
	listed := release("1.2.0")
	for name, c := range map[string]struct {
		own     standin.Releases
		want    domain.Release
		unasked bool
	}{
		"a newer release":           {own: standin.Releases{Published: release("1.3.0")}, want: release("1.3.0")},
		"the one that is listed":    {own: standin.Releases{Published: release("1.2.0")}, want: listed},
		"an older one":              {own: standin.Releases{Published: release("1.1.0")}, want: listed},
		"one without its setup":     {own: standin.Releases{Published: unfinished}, want: listed},
		"one that is not whole":     {own: standin.Releases{Published: damaged}, want: listed, unasked: true},
		"GitHub that cannot be had": {own: standin.Releases{Err: errBroken}, want: listed, unasked: true},
	} {
		list, log := published(app("inkgem", "1.0.0")), &standin.Log{}
		list.InkFoundry = listed
		got, err := application.LoadCatalogue(t.Context(), application.Freshest{List: standin.Catalogue{Published: list}, Own: c.own, Log: log})
		same(t, name+": the fault", err, error(nil))
		same(t, name+": InkFoundry", got.InkFoundry, c.want)
		same(t, name+": nobody could say", got.Unasked, c.unasked)
		same(t, name+": lines in the log", len(log.Lines) > 0, c.unasked)
		same(t, name+": the apps", len(got.Apps), 1)
	}
	_, err := application.LoadCatalogue(t.Context(), application.Freshest{List: standin.Catalogue{Err: errBroken}, Own: standin.Releases{Published: listed}, Log: &standin.Log{}})
	fails(t, "a list that cannot be fetched", err, errBroken)
}
