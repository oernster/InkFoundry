package application

import (
	"context"
	"errors"
	"fmt"

	"inkfoundry/internal/domain"
)

// ErrNotReopened is a new InkFoundry that is in place and did not start.
var ErrNotReopened = errors.New("the new InkFoundry is in place and could not be opened")

// Program is the file InkFoundry runs from.
type Program interface {
	// Replace puts the InkFoundry that the setup program at path carries in the program's place,
	// whole or not at all. What runs goes on.
	Replace(setup string) error
	// Reopen starts what is in the program's place. It waits for this one to end.
	Reopen() error
}

// Renewer puts a newer InkFoundry in place of the one that runs.
type Renewer struct {
	Downloads Downloads
	Program   Program
	Log       Log
}

// Renew downloads the setup program, checks it, puts its InkFoundry in place and opens that (FR-089). Until it is in place
// nothing has changed; ctx ending is the user pressing Stop.
func (r Renewer) Renew(ctx context.Context, file domain.File, progress func(got int64)) error {
	err := r.renew(ctx, file, progress)
	if fault := r.Downloads.Clear(); fault != nil {
		r.Log.Line("the downloads were not cleared: " + fault.Error())
	}
	return err
}

func (r Renewer) renew(ctx context.Context, file domain.File, progress func(got int64)) error {
	path, err := fetchChecked(ctx, r.Downloads, file, progress)
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		return err
	}
	if err := r.Program.Replace(path); err != nil {
		return err
	}
	if err := r.Program.Reopen(); err != nil {
		return fmt.Errorf("%w: %w", ErrNotReopened, err)
	}
	return nil
}
