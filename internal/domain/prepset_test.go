package domain

import (
	"slices"
	"testing"
)

func TestSoftwareOutsideTheSets(t *testing.T) {
	t.Parallel()
	older := PrepSet{Software: []string{"3.27"}, Xovi: File{URL: "older"}}
	present := PrepSet{Software: []string{"broken", "3.28", "3.29"}, Xovi: File{URL: "present"}}
	sets := []PrepSet{older, present}
	for software, want := range map[string]string{
		"3.27.0.4":  "older",
		"3.29.1.0":  "present",
		"3.29":      "present",
		"3.30.0.1":  "",
		"3.2.9":     "",
		"3.290.1":   "",
		"3":         "",
		"no number": "",
		"":          "",
	} {
		got, found := SetFor(sets, software)
		if got.Xovi.URL != want || found != (want != "") {
			t.Errorf("%q got the set %q, %v; want %q", software, got.Xovi.URL, found, want)
		}
	}
	if got := Covered(sets); !slices.Equal(got, []string{"3.27", "broken", "3.28", "3.29"}) {
		t.Errorf("covered: %v", got)
	}
}
