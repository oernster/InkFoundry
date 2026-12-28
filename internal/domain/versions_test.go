package domain

import "testing"

func TestWhatIsOlder(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.1", -1},
		{"1.9.0", "1.10.0", -1},
		{"2.0.0", "1.9.9", 1},
		{"1.2", "1.2.0", 0},
		{"1.2.0", "1.2", 0},
		{" 1.3.1\n", "1.3.1", 0},
		{"3.29.1.0", "3.29.1", 0},
	} {
		if got, err := Compare(c.a, c.b); err != nil || got != c.want {
			t.Errorf("Compare(%q, %q) = %d, %v; want %d", c.a, c.b, got, err, c.want)
		}
	}
	for _, c := range [][2]string{{"", "1.0"}, {"1.0", "new"}, {"1.-2", "1.0"}, {"0.0.0-dev", "1.0"}} {
		if _, err := Compare(c[0], c[1]); err == nil {
			t.Errorf("Compare(%q, %q) read them both", c[0], c[1])
		}
	}
}

func TestTheStateOfAnApp(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		have    string
		present bool
		want    State
	}{
		{"", false, NotInstalled},
		{"1.2.0", true, UpdateReady},
		{"1.3.0", true, UpToDate},
		{"1.4.0", true, NewerOnTablet},
		{"", true, UpdateReady},
	} {
		if got := StateOf(c.have, c.present, "1.3.0"); got != c.want {
			t.Errorf("%q, %v is %v, want %v", c.have, c.present, got, c.want)
		}
	}
}
