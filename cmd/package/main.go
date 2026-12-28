// Command package makes the package of an app from what its build left, ready to be attached to the
// app's release on GitHub.
//
//	go run ./cmd/package -out <folder> <the app's repository>
package main

import (
	"debug/elf"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"inkfoundry/internal/application"
	"inkfoundry/internal/infrastructure/pack"
)

func main() {
	out := flag.String("out", ".", "the folder the package goes to")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "package: name the app's repository")
		os.Exit(1)
	}
	for _, repository := range flag.Args() {
		path, pieces, err := packageOf(repository, *out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "package:", err)
			os.Exit(1)
		}
		fmt.Printf("%s holds %s\n", path, pack.Names(pieces))
	}
}

// packageOf makes the package of one repository.
func packageOf(repository, out string) (string, []application.Piece, error) {
	built, about, err := find(repository)
	if err != nil {
		return "", nil, err
	}
	text, err := os.ReadFile(filepath.Join(repository, "VERSION"))
	if err != nil {
		return "", nil, err
	}
	if version := strings.TrimSpace(string(text)); version != about.Version {
		return "", nil, fmt.Errorf("%s was built as %s, yet its VERSION is %s: build it again", about.ID, about.Version, version)
	}
	if err := runsOnTheTablet(filepath.Join(built, about.ID)); err != nil {
		return "", nil, err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", nil, err
	}
	return pack.Make(about.ID, about.Version, built, repository, out)
}

// find finds the one folder that the app's build made.
func find(repository string) (string, pack.About, error) {
	found, err := filepath.Glob(filepath.Join(repository, "build", "*", pack.Manifest))
	if err != nil {
		return "", pack.About{}, err
	}
	if len(found) != 1 {
		return "", pack.About{}, fmt.Errorf("%s holds %d built apps, not one: run its build first", repository, len(found))
	}
	about, err := pack.ReadAbout(found[0])
	if err != nil {
		return "", pack.About{}, err
	}
	built := filepath.Dir(found[0])
	if filepath.Base(built) != about.ID {
		return "", pack.About{}, fmt.Errorf("%s holds the app %s", built, about.ID)
	}
	return built, about, nil
}

func runsOnTheTablet(program string) error {
	file, err := elf.Open(program)
	if err != nil {
		return fmt.Errorf("%s is not a program for the tablet: %w", program, err)
	}
	if file.Machine != elf.EM_AARCH64 {
		err = fmt.Errorf("%s is for %s, not for the tablet", program, file.Machine)
	}
	return errors.Join(err, file.Close())
}
