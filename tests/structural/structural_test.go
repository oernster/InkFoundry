// Package structural holds the tests that enforce InkFoundry's architecture by reading its
// source: layering, module size, the absence of user data and the requirements' own tests.
package structural

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const module = "inkfoundry/"

// root is the repository root, two levels above this package.
var root = filepath.Join("..", "..")

// maxLines is the module cap; the danger band below it is refused too (house rule: 5% of it).
const (
	maxLines        = 400
	dangerBandWidth = maxLines / 20
)

// files are the repository's files that keep accepts, by path from the root.
func files(t *testing.T, dir string, keep func(path string) bool) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == "dist" || d.Name() == ".git") {
			return filepath.SkipDir
		}
		if !d.IsDir() && keep(p) {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	if len(out) == 0 {
		t.Fatalf("nothing to check under %s", dir)
	}
	return out
}

func sources(t *testing.T, dir string) []string {
	t.Helper()
	return files(t, dir, func(p string) bool { return strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") })
}

func contents(t *testing.T, file string) string {
	t.Helper()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func imports(t *testing.T, file string) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	var out []string
	for _, i := range f.Imports {
		p, err := strconv.Unquote(i.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func isStdlib(p string) bool {
	return !strings.Contains(strings.Split(p, "/")[0], ".") && !strings.HasPrefix(p, module)
}

// impure are standard packages that reach the machine or make randomness. The two inner layers
// import none of them: whatever they need of the kind comes through an interface.
var impure = map[string]bool{
	"os": true, "os/exec": true, "log": true, "log/slog": true, "path/filepath": true, "io/fs": true, "syscall": true,
	"net": true, "net/http": true, "math/rand": true, "math/rand/v2": true, "crypto/rand": true, "runtime": true, "unsafe": true,
}

func TestTheInnerLayers(t *testing.T) {
	t.Parallel()
	for dir, own := range map[string]string{"internal/domain": "", "internal/application": module + "internal/domain"} {
		for _, f := range sources(t, dir) {
			for _, p := range imports(t, f) {
				if p != own && (!isStdlib(p) || impure[p]) {
					t.Errorf("%s imports %s", f, p)
				}
			}
		}
	}
}

func TestTheInnerLayersReadNoClock(t *testing.T) {
	t.Parallel()
	clock := regexp.MustCompile(`time\.(Now|Since|Until|Sleep|After|NewTimer|NewTicker|Tick)\(`)
	for _, dir := range []string{"internal/domain", "internal/application"} {
		for _, f := range sources(t, dir) {
			if found := clock.FindString(contents(t, f)); found != "" {
				t.Errorf("%s uses %s; the clock is injected", f, found)
			}
		}
	}
}

func TestTheStandInIsOnlyForTests(t *testing.T) {
	t.Parallel()
	for _, f := range sources(t, ".") {
		for _, p := range imports(t, f) {
			if p == module+"internal/standin" {
				t.Errorf("%s imports the stand-in", f)
			}
		}
	}
}

// written are the files a person writes and reads as code.
func written(p string) bool {
	switch filepath.Ext(p) {
	case ".go", ".ts", ".tsx", ".css":
		return true
	}
	return false
}

func TestModuleSize(t *testing.T) {
	t.Parallel()
	for _, f := range files(t, ".", written) {
		switch n := strings.Count(contents(t, f), "\n"); {
		case n > maxLines:
			t.Errorf("%s has %d lines; the cap is %d", f, n, maxLines)
		case n > maxLines-dangerBandWidth && n < maxLines:
			t.Errorf("%s has %d lines, inside the danger band above %d; reduce it to 350 or fewer", f, n, maxLines-dangerBandWidth)
		}
	}
}

// TestNoUserSpecificData keeps its author's identifiers out of the program: InkFoundry is written
// for everyone who installs it. about.go alone names its author.
func TestNoUserSpecificData(t *testing.T) {
	t.Parallel()
	author := []string{"oern" + "ster", "ern" + "ster", "code" + "crafter", "users/" + "oliver", `users\` + "oliver"}
	for _, f := range files(t, ".", func(p string) bool { return written(p) && filepath.Base(p) != "about.go" }) {
		low := strings.ToLower(contents(t, f))
		for _, word := range author {
			if strings.Contains(low, word) {
				t.Errorf("%s contains %q", f, word)
			}
		}
	}
}

// TestTheRequirementsTests holds REQUIREMENTS.md to its word for the layers that are built: every
// test it names there exists.
func TestTheRequirementsTests(t *testing.T) {
	t.Parallel()
	named := regexp.MustCompile("`(internal/(?:domain|application|infrastructure/(?:tablet|keystore|steplog))/\\w+_test\\.go)::(\\w+)`").
		FindAllStringSubmatch(contents(t, filepath.Join(root, "REQUIREMENTS.md")), -1)
	if len(named) == 0 {
		t.Fatal("REQUIREMENTS.md names no tests")
	}
	for _, n := range named {
		text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n[1])))
		if err != nil || !strings.Contains(string(text), "func "+n[2]+"(") {
			t.Errorf("REQUIREMENTS.md names %s in %s, which is not there", n[2], n[1])
		}
	}
	for _, n := range regexp.MustCompile("`(frontend/[\\w/]+\\.test\\.tsx)`").FindAllStringSubmatch(contents(t, filepath.Join(root, "REQUIREMENTS.md")), -1) {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(n[1]))); err != nil {
			t.Errorf("REQUIREMENTS.md names %s, which is not there", n[1])
		}
	}
}
