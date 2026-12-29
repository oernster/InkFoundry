package application_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

var newProgram = domain.File{URL: "https://example.com/InkFoundrySetup.exe", SHA256: strings.Repeat("c3", 32), Size: 9}

func renewer() (application.Renewer, *standin.Downloads, *standin.Program, *standin.Log) {
	downloads := &standin.Downloads{Altered: map[string]bool{}, Fail: map[string]error{}}
	program, log := &standin.Program{Fail: map[string]error{}}, &standin.Log{}
	return application.Renewer{Downloads: downloads, Program: program, Log: log}, downloads, program, log
}

// TestInkFoundryReplacesItself is FR-089.
func TestInkFoundryReplacesItself(t *testing.T) {
	t.Parallel()
	r, downloads, program, log := renewer()
	downloads.Fail["Clear"] = errors.New("it is in use")
	got := int64(0)
	if err := r.Renew(t.Context(), newProgram, func(n int64) { got = n }); err != nil {
		t.Fatal(err)
	}
	if want := []string{"replaced by " + newProgram.URL, "reopened"}; !slices.Equal(program.Done, want) || got != newProgram.Size {
		t.Errorf("got %q after %d bytes, want %q", program.Done, got, want)
	}
	if len(log.Lines) != 1 {
		t.Errorf("the log has %q", log.Lines)
	}
}

// TestARenewalThatFails is FR-109: nothing takes the program's place unless it is the published file.
func TestARenewalThatFails(t *testing.T) {
	t.Parallel()
	broken := errors.New("it broke")
	for name, c := range map[string]struct {
		spoil func(*standin.Downloads, *standin.Program)
		want  error
		done  int
	}{
		"no download":    {func(d *standin.Downloads, _ *standin.Program) { d.Fail[newProgram.URL] = broken }, broken, 0},
		"another file":   {func(d *standin.Downloads, _ *standin.Program) { d.Altered[newProgram.URL] = true }, application.ErrChecksum, 0},
		"no replacement": {func(_ *standin.Downloads, p *standin.Program) { p.Fail["Replace"] = broken }, broken, 0},
		"no start":       {func(_ *standin.Downloads, p *standin.Program) { p.Fail["Reopen"] = broken }, application.ErrNotReopened, 1},
	} {
		r, downloads, program, _ := renewer()
		c.spoil(downloads, program)
		if err := r.Renew(t.Context(), newProgram, func(int64) {}); !errors.Is(err, c.want) || len(program.Done) != c.done {
			t.Errorf("%s: got %v after %q", name, err, program.Done)
		}
	}
	// Stop pressed as the last byte came.
	r, _, program, _ := renewer()
	ctx, stop := context.WithCancel(t.Context())
	if err := r.Renew(ctx, newProgram, func(int64) { stop() }); !errors.Is(err, context.Canceled) || len(program.Done) != 0 {
		t.Errorf("stopped: got %v after %q", err, program.Done)
	}
}
