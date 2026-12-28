package tablet

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"inkfoundry/internal/application"
)

//go:embed steps.sh
var stepsScript string

// autostart holds the service that starts AppLoad after a restart. Its home is
// reMarkablePro-common; a structural test compares the two.
//
//go:embed autostart
var autostart embed.FS

const autostartFolder = "autostart"

// Send puts a part's archive where steps.sh looks for it.
func (c *conn) Send(ctx context.Context, part application.Part, from string) error {
	return c.push(ctx, from, path.Join(c.layout.work, string(part)+".tar.gz"), func(int64) {})
}

var runForm = regexp.MustCompile(`^[a-z0-9]{1,40}$`)

// onStep fills a command with the names of one step of one run.
func (c *conn) onStep(run string, step application.Step, command string) (string, error) {
	if !runForm.MatchString(run) {
		return "", fmt.Errorf("%q cannot name a run", run)
	}
	return fill(command, "step", string(step), "run", run, "script", path.Join(c.layout.work, "steps.sh"),
		"unit", "inkfoundry-"+string(step)+"-"+run, "mark", path.Join(c.layout.work, run+"."+string(step))), nil
}

// Begin hands a step to systemd, which runs it whatever becomes of the connection.
func (c *conn) Begin(ctx context.Context, run string, step application.Step) error {
	command, err := c.onStep(run, step, `systemd-run --unit={unit} --collect /bin/bash {script} {step} {run} && touch {mark}.begun`)
	if err != nil {
		return err
	}
	sent := map[string][]byte{"steps.sh": []byte(c.layout.header() + stepsScript)}
	if step == application.StepAutostart || step == application.StepRemoveAutostart {
		err := fs.WalkDir(autostart, autostartFolder, func(name string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				sent[name], err = autostart.ReadFile(name)
			}
			return err
		})
		if err != nil {
			return fmt.Errorf("read the autostart: %w", err)
		}
	}
	for name, text := range sent {
		if err := c.pour(ctx, bytes.NewReader(text), path.Join(c.layout.work, name)); err != nil {
			return err
		}
	}
	return c.do(ctx, command)
}

// Outcome asks whether the step still runs before it looks for its result: a step that ends
// between the two is then only heard of a little later, never taken for one that failed.
func (c *conn) Outcome(ctx context.Context, run string, step application.Step) (application.Outcome, error) {
	command, err := c.onStep(run, step, `
if systemctl is-active --quiet {unit}; then echo running
elif [ -f {mark}.result ]; then cat {mark}.result; tail -n 20 {mark}.log
elif [ -f {mark}.begun ]; then echo failed; echo 'it ended without an outcome'
else echo none; fi`)
	if err != nil {
		return application.OutcomeNone, err
	}
	said, err := c.ask(ctx, command)
	if err != nil {
		return application.OutcomeNone, err
	}
	word, why, _ := strings.Cut(said, "\n")
	switch word {
	case "none":
		return application.OutcomeNone, nil
	case "running":
		return application.OutcomeRunning, nil
	case "done":
		return application.OutcomeDone, nil
	case "failed":
		c.log.Line("the step " + string(step) + " failed on the tablet: " + strings.TrimSpace(why))
		return application.OutcomeFailed, nil
	}
	return application.OutcomeNone, fmt.Errorf("the tablet's answer about the step %s is not one: %q", step, word)
}

// Abandon stops a step; systemd waits until it has put right what it must.
func (c *conn) Abandon(ctx context.Context, run string, step application.Step) error {
	command, err := c.onStep(run, step, `if systemctl is-active --quiet {unit}; then systemctl stop {unit}; fi`)
	if err != nil {
		return err
	}
	return c.do(ctx, command)
}
