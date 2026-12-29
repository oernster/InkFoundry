package application

import (
	"context"
	"time"

	"inkfoundry/internal/domain"
)

// askTime is how long the question after InkFoundry's own newest release may hold up the list.
const askTime = 3 * time.Second

// ReleaseSource tells of InkFoundry's own newest release where it is published.
type ReleaseSource interface {
	Newest(ctx context.Context) (domain.Release, error)
}

// Freshest is the published list with InkFoundry's own newest release on it (FR-139). The list is
// written some time after a release, so by itself it can call an older InkFoundry the latest.
type Freshest struct {
	List CatalogueSource
	Own  ReleaseSource
	Log  Log
}

// Fetch gives the list. When the newest release cannot be asked for, the list stands and says so.
func (f Freshest) Fetch(ctx context.Context) (domain.Catalogue, error) {
	c, err := f.List.Fetch(ctx)
	if err != nil {
		return c, err
	}
	asking, stop := context.WithTimeout(ctx, askTime)
	defer stop()
	release, err := f.Own.Newest(asking)
	if err == nil {
		err = release.Check()
	}
	if err != nil {
		f.Log.Line("InkFoundry's newest release could not be asked for: " + err.Error())
		c.Unasked = true
		return c, nil
	}
	// A release without its setup program is not finished: what the list names stands.
	if order, err := domain.Compare(c.InkFoundry.Version, release.Version); err == nil && order < 0 && release.ReplacesItself() {
		c.InkFoundry = release
	}
	return c, nil
}
