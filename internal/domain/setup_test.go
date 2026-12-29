package domain

import "testing"

func TestEverySetupRoute(t *testing.T) {
	t.Parallel()
	for name, at := range map[string]struct {
		facts SetupFacts
		want  SetupRoute
	}{
		"nothing installed":              {SetupFacts{Carried: "1.8.0"}, SetupInstall},
		"an older one":                   {SetupFacts{Installed: "1.7.0", Carried: "1.8.0"}, SetupUpdate},
		"the same one":                   {SetupFacts{Installed: "1.8.0", Carried: "1.8.0", Resident: true}, SetupManage},
		"a newer one, from a download":   {SetupFacts{Installed: "1.9.0", Carried: "1.8.0"}, SetupGoBack},
		"a newer one, from Windows":      {SetupFacts{Installed: "1.9.0", Carried: "1.8.0", Resident: true}, SetupOutrun},
		"a removal":                      {SetupFacts{Installed: "1.9.0", Carried: "1.8.0", Resident: true, Removal: true}, SetupRemove},
		"a removal of nothing":           {SetupFacts{Carried: "1.8.0", Removal: true}, SetupInstall},
		"a version that nobody can read": {SetupFacts{Installed: "new", Carried: "1.8.0"}, SetupInstall},
	} {
		if got := at.facts.Route(); got != at.want {
			t.Errorf("%s: got %s, want %s", name, got, at.want)
		}
	}
}
