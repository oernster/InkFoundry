package structural

import (
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// leastContrast is what text needs against what it stands on (NFR-LOOK-001).
const leastContrast = 4.5

// writtenOn is each colour that text has, with the colours it stands on.
var writtenOn = map[string][]string{
	"text":      {"surface", "panel", "raised", "danger-soft", "accent-soft", "installed"},
	"muted":     {"surface", "panel", "raised", "accent-soft", "installed"},
	"accent":    {"surface", "panel", "accent-soft"},
	"secondary": {"secondary-soft", "installed"},
	"danger":    {"surface", "danger-soft", "panel"},
	"ink":       {"sheet", "pick"},
	"soft":      {"sheet"},
}

// brightness is a colour's relative luminance as WCAG 2 defines it; the figures are its own.
func brightness(t *testing.T, hex string) float64 {
	t.Helper()
	if len(hex) != 6 {
		t.Fatalf("%q is no colour of six digits", hex)
	}
	total := 0.0
	for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
		n, err := strconv.ParseUint(hex[2*i:2*i+2], 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		c := float64(n) / 255
		if c <= 0.04045 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		total += weight * c
	}
	return total
}

func TestTextStandsOut(t *testing.T) {
	t.Parallel()
	css := contents(t, filepath.Join(root, "frontend", "src", "theme.css"))
	light, dark, found := strings.Cut(css, ":root[data-theme='dark']")
	if !found {
		t.Fatal("theme.css has no dark look")
	}
	named := regexp.MustCompile(`--([\w-]+): #(\w+);`)
	colours := map[string]string{}
	for _, look := range []struct{ name, css string }{{"light", light}, {"dark", dark}} {
		// The dark look keeps whatever it does not state from the light one.
		for _, c := range named.FindAllStringSubmatch(look.css, -1) {
			colours[c[1]] = c[2]
		}
		for text, grounds := range writtenOn {
			for _, ground := range grounds {
				a, b := brightness(t, colours[text]), brightness(t, colours[ground])
				if ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05); ratio < leastContrast {
					t.Errorf("%s: %s on %s has a contrast of %.2f", look.name, text, ground, ratio)
				}
			}
		}
	}
}
