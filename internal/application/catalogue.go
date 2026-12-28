package application

import (
	"context"
	"maps"
	"slices"

	"inkfoundry/internal/domain"
)

// LoadCatalogue fetches the catalogue and refuses one that is not whole (FR-100).
func LoadCatalogue(ctx context.Context, source CatalogueSource) (domain.Catalogue, error) {
	c, err := source.Fetch(ctx)
	if err == nil {
		err = c.Check()
	}
	if err != nil {
		return domain.Catalogue{}, err
	}
	return c, nil
}

// OnTablet lists what the tablet holds, for removal when the catalogue cannot be fetched
// (FR-101). Only the catalogue knows the proper names, so an app goes by its folder's.
func OnTablet(ctx context.Context, l *Link) ([]domain.App, error) {
	have, err := ask(ctx, l, func(t Tablet) (map[string]string, error) { return t.Installed(ctx) })
	var apps []domain.App
	for _, id := range slices.Sorted(maps.Keys(have)) {
		if domain.IsID(id) {
			apps = append(apps, domain.App{ID: id, Name: id, Version: have[id]})
		}
	}
	return apps, err
}

// ListApps lists the catalogue's apps against what the tablet holds (FR-060, FR-080).
func ListApps(ctx context.Context, l *Link, apps []domain.App) (domain.Selection, error) {
	have, err := ask(ctx, l, func(t Tablet) (map[string]string, error) { return t.Installed(ctx) })
	return domain.Select(apps, have), err
}
