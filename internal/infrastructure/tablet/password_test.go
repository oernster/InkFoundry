package tablet

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/infrastructure/tablets"
)

// brisk is a clock whose waits are a tenth of what they are asked to be.
type brisk struct{}

func (brisk) Now() time.Time { return time.Now() }
func (brisk) Sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d / 10):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// keyFile keeps the key in a plain file: the store that seals it is for Windows alone.
type keyFile struct {
	t    *testing.T
	path string
	key  *application.Key
}

func (k *keyFile) Load() (application.Key, bool, error) {
	if k.key == nil {
		return application.Key{}, false, nil
	}
	return *k.key, true, nil
}

func (k *keyFile) Create() (application.Key, error) {
	key := newKey(k.t)
	k.key = &key
	return key, os.WriteFile(k.path, key.Private, 0o600)
}

func (k *keyFile) Delete() error { k.key = nil; return os.Remove(k.path) }

func (w *world) connector(folder string) application.Connector {
	return application.Connector{
		Dialer: w.dialer, Keys: &keyFile{t: w.t, path: filepath.Join(folder, "key")},
		Known: tablets.Store{Path: filepath.Join(folder, "tablets.json")}, Clock: brisk{}, Log: w.log,
	}
}

// TestThePasswordIsNowhere: the password is used for one login; no file, line of the log,
// command or error holds it, whether it was right or wrong.
func TestThePasswordIsNowhere(t *testing.T) {
	t.Parallel()
	const secret = "Zq7-only-here"
	w := newWorld(t)
	w.set(func(s *server) { s.password = secret })
	folder := t.TempDir()
	c := w.connector(folder)
	link, err := c.OpenWithPassword(t.Context(), domain.CableAddress, w.identity(), secret)
	must(t, err)
	link.Close()
	w.set(func(s *server) { s.password = "another" })
	_, refused := c.OpenWithPassword(t.Context(), domain.CableAddress, w.identity(), secret)
	fails(t, "a wrong password", refused, application.ErrRefused)
	w.set(func(s *server) { s.mute = true })
	ctx, stop := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer stop()
	_, lost := c.OpenWithPassword(ctx, domain.CableAddress, w.identity(), secret)

	kept := map[string]string{"the log": w.log.all(), "an error": fmt.Sprint(refused, lost)}
	w.set(func(s *server) { kept["a command"] = strings.Join(s.commands, "\n") })
	files := 0
	for _, place := range []string{folder, w.root} {
		must(t, filepath.WalkDir(place, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			body, err := os.ReadFile(path)
			kept[path] = string(body)
			files++
			return err
		}))
	}
	if files < 2 {
		t.Fatalf("only %d files were looked at", files)
	}
	for where, text := range kept {
		if strings.Contains(text, secret) {
			t.Errorf("%s holds the password", where)
		}
	}
}

// shop hands out files that are on this computer already.
type shop struct{ files map[string]string }

func (s shop) Fetch(_ context.Context, f domain.File, progress func(int64)) (string, string, error) {
	progress(f.Size)
	return s.files[f.URL], f.SHA256, nil
}

func (s shop) Unpack(path, id string) ([]application.Piece, error) {
	size := int64(len(id))
	return []application.Piece{{Name: id, Path: path, Size: size, SHA256: sum(id)}}, nil
}

func (shop) Clear() error { return nil }

type nobody struct{ t *testing.T }

func (n nobody) AppIsOpen(a domain.App) application.Choice {
	n.t.Errorf("%s was taken to be open", a.Name)
	return application.ChoiceSkip
}
func (nobody) Progress(application.Progress) {}

// TestAWholeVisit takes the services of the application through a visit on the shell, with the
// line cut in the middle of the preparation and of the install.
func TestAWholeVisit(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	c := w.connector(t.TempDir())
	link, err := c.OpenWithPassword(t.Context(), domain.CableAddress, w.identity(), password)
	must(t, err)
	defer func() { link.Close() }()

	file := func(name string) domain.File {
		return domain.File{URL: "https://example.com/" + name, SHA256: sum(name), Size: 1}
	}
	sets := []domain.PrepSet{{Software: []string{"3.29"}, Xovi: file("xovi"), AppLoad: file("appload")}}
	goods := shop{files: map[string]string{file("xovi").URL: xoviArchive(t), file("appload").URL: apploadArchive(t), file(app).URL: local(t, app)}}
	runs := 0
	p := application.Preparer{Connector: c, Downloads: goods, Work: &application.Work{}, Run: func() string { runs++; return fmt.Sprint("run", runs) }}
	plan, err := p.Plan(t.Context(), link, sets)
	must(t, err)
	// The autostart's own installer cannot run here; it has a test of its own.
	plan.Autostart = false
	verdict := p.Prepare(t.Context(), link, plan, func(stage application.Stage) {
		if stage == application.StageTable || stage == application.StageStart {
			w.cut()
		}
	})
	if !verdict.Good {
		t.Fatalf("the preparation ended in %+v\n%s", verdict, w.log.all())
	}
	same(t, "logins with the key", strings.Count(strings.Join(w.logins(), " "), "key") > 2, true)

	one := domain.App{ID: app, Name: "Sample", Version: "1.0.0", Room: 1, Package: file(app)}
	i := application.Installer{Downloads: goods, Log: w.log}
	w.cut()
	verdict = i.Install(t.Context(), link, []domain.App{one}, nil, nobody{t})
	if !verdict.Good || w.read(inPlace+"/"+app) != app {
		t.Fatalf("the install ended in %+v\n%s", verdict, w.log.all())
	}
	verdict, err = i.Remove(t.Context(), link, []domain.App{one}, application.Removal{}, nobody{t})
	if err != nil || !verdict.Good || w.has(inPlace) {
		t.Errorf("the removal ended in %+v, %v", verdict, err)
	}
	if verdict = p.PutBack(t.Context(), link); !verdict.Good || w.has("home/xovi") {
		t.Errorf("putting the tablet back ended in %+v\n%s", verdict, w.log.all())
	}
	must(t, c.Forget(t.Context(), link))
	if _, err := c.OpenWithKey(t.Context(), domain.CableAddress, w.identity()); !errors.Is(err, application.ErrNeedsPassword) {
		t.Errorf("a forgotten tablet: %v", err)
	}
	same(t, "the keys the tablet holds", w.read("home/.ssh/authorized_keys"), "")
}
