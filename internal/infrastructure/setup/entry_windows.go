package setup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"

	"inkfoundry/internal/infrastructure/home"
)

// This file is the entry in the list of installed apps, which is a key of the registry.

const (
	entries = `Software\Microsoft\Windows\CurrentVersion\Uninstall\`

	versionValue = "DisplayVersion"
	folderValue  = "InstallLocation"
	sizeValue    = "EstimatedSize"
	// kilobyte is the unit of sizeValue.
	kilobyte = 1 << 10

	// Removal is what setup is told when Windows was asked to uninstall.
	Removal = "-uninstall"
)

// listed is the version that Windows lists, empty when it lists none.
func (c Computer) listed() (string, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, c.Entry, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the list of installed apps: %w", err)
	}
	defer key.Close()
	version, _, err := key.GetStringValue(versionValue)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the list of installed apps: %w", err)
	}
	return version, nil
}

// Enter lists InkFoundry with what opens this setup again.
func (c Computer) Enter(version string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, c.Entry, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("add InkFoundry to the list of installed apps: %w", err)
	}
	defer key.Close()
	setup := `"` + filepath.Join(c.Folder, kept) + `"`
	var failed error
	for name, value := range map[string]string{
		"DisplayName": home.Product, "Publisher": c.Publisher, "DisplayIcon": c.program(), folderValue: c.Folder,
		"UninstallString": setup + " " + Removal, "ModifyPath": setup, versionValue: version,
	} {
		failed = errors.Join(failed, key.SetStringValue(name, value))
	}
	// Nought says that both are offered.
	for _, name := range []string{"NoModify", "NoRepair"} {
		failed = errors.Join(failed, key.SetDWordValue(name, 0))
	}
	failed = errors.Join(failed, key.SetDWordValue(sizeValue, size(c.Folder)))
	if failed != nil {
		return fmt.Errorf("add InkFoundry to the list of installed apps: %w", failed)
	}
	return nil
}

// Strike takes InkFoundry off the list.
func (c Computer) Strike() error {
	if err := registry.DeleteKey(registry.CURRENT_USER, c.Entry); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("take InkFoundry off the list of installed apps: %w", err)
	}
	return nil
}

// size is what the program and its setup take, in kilobytes. A file that is not there takes nothing.
func size(folder string) uint32 {
	var sum int64
	for _, name := range []string{home.Program, kept} {
		if about, err := os.Stat(filepath.Join(folder, name)); err == nil {
			sum += about.Size()
		}
	}
	return uint32(sum / kilobyte)
}

// Amend has Windows list the version that runs (FR-127). InkFoundry updates itself without setup's
// window, so it says so when it next starts. A program at path that is not the installed one changes nothing.
func Amend(path, version string) error { return amend(entries+home.Product, path, version) }

func amend(entry, path, version string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, entry, registry.QUERY_VALUE|registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the list of installed apps: %w", err)
	}
	defer key.Close()
	folder, _, err := key.GetStringValue(folderValue)
	if err != nil {
		return fmt.Errorf("read where InkFoundry is installed: %w", err)
	}
	if !strings.EqualFold(filepath.Join(folder, home.Program), path) {
		return nil
	}
	if have, _, err := key.GetStringValue(versionValue); err == nil && have == version {
		return nil
	}
	if err := errors.Join(key.SetStringValue(versionValue, version), key.SetDWordValue(sizeValue, size(folder))); err != nil {
		return fmt.Errorf("change the version in the list of installed apps: %w", err)
	}
	return nil
}
