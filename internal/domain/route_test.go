package domain

import "testing"

const software = "3.29.1.0"

func TestEveryRoute(t *testing.T) {
	t.Parallel()
	running := Preparation{Installed: true, Running: true}
	stopped := Preparation{Installed: true}
	for name, c := range map[string]struct {
		s    Situation
		want Route
	}{
		"no tablet known":             {Situation{}, RouteWelcome},
		"it does not answer":          {Situation{Known: true}, RouteConnect},
		"a stock tablet":              {Situation{Known: true, Answers: true, Software: software}, RoutePrepare},
		"prepared and running":        {Situation{true, true, software, software, running}, RouteApps},
		"prepared, needs starting":    {Situation{true, true, software, software, stopped}, RouteApps},
		"prepared by hand, running":   {Situation{true, true, software, "", running}, RouteApps},
		"prepared by hand, stopped":   {Situation{true, true, software, "", stopped}, RoutePrepare},
		"prepared, then taken off it": {Situation{true, true, software, software, Preparation{}}, RoutePrepare},
	} {
		if got := RouteFor(c.s); got != c.want {
			t.Errorf("%s: route %v, want %v", name, got, c.want)
		}
	}
}

func TestAfterASoftwareUpdate(t *testing.T) {
	t.Parallel()
	s := Situation{Known: true, Answers: true, Software: software, PreparedFor: "3.29.0.149", Preparation: Preparation{Installed: true}}
	if got := RouteFor(s); got != RouteRepair {
		t.Errorf("route %v after an update of the tablet's software, want %v", got, RouteRepair)
	}
}
