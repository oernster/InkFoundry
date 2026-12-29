package standin

import (
	"context"
	"strconv"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file holds the methods of a connection that change the tablet's interface or its apps.

func (c *conn) Interface(ctx context.Context) (domain.Interface, error) {
	return read(ctx, c, "Interface", func(d *Tablet) domain.Interface {
		return domain.Interface{Start: strconv.Itoa(d.Start), Up: !d.Down, AppLoad: d.Hooked}
	})
}

func (c *conn) Send(ctx context.Context, part application.Part, path string) error {
	return c.do(ctx, "Send", func(d *Tablet) error {
		if path == "" {
			return ErrOrder
		}
		d.sent[part] = path
		d.note("sent", string(part))
		return nil
	})
}

func key(run string, step application.Step) string { return run + "/" + string(step) }

func (c *conn) Begin(ctx context.Context, run string, step application.Step) error {
	return c.do(ctx, "Begin", func(d *Tablet) error {
		if d.steps[key(run, step)] != nil {
			return ErrOrder
		}
		d.steps[key(run, step)] = &running{step: step, ends: d.clock.Now().Add(StepTime), so: application.OutcomeRunning}
		d.note("step", string(step))
		return nil
	})
}

func (c *conn) Outcome(ctx context.Context, run string, step application.Step) (application.Outcome, error) {
	return read(ctx, c, "Outcome", func(d *Tablet) application.Outcome {
		if r := d.steps[key(run, step)]; r != nil {
			return r.so
		}
		return application.OutcomeNone
	})
}

func (c *conn) Abandon(ctx context.Context, run string, step application.Step) error {
	return c.do(ctx, "Abandon", func(d *Tablet) error {
		delete(d.steps, key(run, step))
		d.note("abandoned", string(step))
		return nil
	})
}

func (c *conn) Hold(ctx context.Context, id string, piece application.Piece, progress func(int64)) error {
	return c.do(ctx, "Hold", func(d *Tablet) error {
		if d.HeldApps[id] == nil {
			d.HeldApps[id] = map[string]string{}
		}
		progress(piece.Size)
		d.HeldApps[id][piece.Name] = piece.SHA256
		d.note("held", id)
		return nil
	})
}

func (c *conn) Swap(ctx context.Context, id string) error {
	return c.do(ctx, "Swap", func(d *Tablet) error {
		held := d.HeldApps[id]
		switch {
		case held == nil && d.Apps[id] != nil:
			return nil // it was done before
		case held == nil || d.OpenApps[id]:
			return ErrOrder
		}
		d.Apps[id] = held
		delete(d.HeldApps, id)
		d.note("swapped", id)
		return nil
	})
}

func (c *conn) DropHeld(ctx context.Context, id string) error {
	return c.do(ctx, "DropHeld", func(d *Tablet) error {
		delete(d.HeldApps, id)
		return nil
	})
}

func (c *conn) RemoveApp(ctx context.Context, id string) error {
	return c.do(ctx, "RemoveApp", func(d *Tablet) error {
		if d.OpenApps[id] {
			return ErrOrder
		}
		delete(d.Apps, id)
		d.note("removed", id)
		return nil
	})
}

func (c *conn) RemoveNotes(ctx context.Context, id string) error {
	return c.do(ctx, "RemoveNotes", func(d *Tablet) error {
		delete(d.Notes, id)
		delete(d.Settings, id)
		d.note("notes removed", id)
		return nil
	})
}

func (c *conn) RemoveSaved(ctx context.Context, id string) error {
	return c.do(ctx, "RemoveSaved", func(d *Tablet) error {
		if d.OpenApps[id] {
			return ErrOrder
		}
		left := d.takes(id)
		left.Saved = 0
		d.Takes[id] = left
		d.note("saved removed", id)
		return nil
	})
}

func (c *conn) WriteSettings(ctx context.Context, id string, settings []byte) error {
	return c.do(ctx, "WriteSettings", func(d *Tablet) error {
		d.Settings[id] = string(settings)
		d.note("settings written", id)
		return nil
	})
}
