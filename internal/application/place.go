package application

import (
	"context"
	"errors"

	"inkfoundry/internal/domain"
)

// errWaitsForPlace is an app left out because no place was given (FR-092).
var errWaitsForPlace = errors.New("waiting for a place; choose it again to give one")

// NeedPlace lists the chosen apps the user must be asked a place for (FR-090): those
// that need one and have no settings on the tablet yet.
func NeedPlace(ctx context.Context, l *Link, apps []domain.App) ([]domain.App, error) {
	var waiting []domain.App
	for _, app := range apps {
		waits, err := needsPlace(ctx, l, app)
		if err != nil {
			return nil, err
		}
		if waits {
			waiting = append(waiting, app)
		}
	}
	return waiting, nil
}

func needsPlace(ctx context.Context, l *Link, app domain.App) (bool, error) {
	if !app.NeedsPlace {
		return false, nil
	}
	has, err := ask(ctx, l, func(t Tablet) (bool, error) { return t.HasSettings(ctx, app.ID) })
	return !has, err
}

// FindPlace looks up what the user typed; ErrNoPlace when nothing matches, so the
// window lets them try again (FR-091).
func FindPlace(ctx context.Context, places Places, typed string) ([]Place, error) {
	found, err := places.Find(ctx, typed)
	if err == nil && len(found) == 0 {
		err = ErrNoPlace
	}
	return found, err
}
