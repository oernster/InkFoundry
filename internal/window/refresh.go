package window

import (
	"context"
	"slices"
	"strings"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file reads the published list of apps again while InkFoundry stays open (FR-105).

// refresh fetches the list once more and says what it brought. When it cannot be fetched, the one
// already there stays in use.
func (s *Session) refresh(ctx context.Context) screen {
	before := s.catalogue
	// Whoever asks what is new is told of a newer InkFoundry again.
	s.toldNewer = false
	if err := s.fetch(ctx); err != nil {
		return s.list("The list could not be fetched just now, so this is the one from before. Press Refresh to try again.")
	}
	return s.list(news(before.Apps, s.catalogue.Apps))
}

// fetch gets the published list. A list that is not whole changes nothing.
func (s *Session) fetch(ctx context.Context) error {
	s.working("One moment", "Fetching the list of apps")
	c, err := application.LoadCatalogue(ctx, s.Catalogue)
	s.learn(glanced{list: &c, err: err})
	if err != nil {
		s.Log.Line("no catalogue: " + err.Error())
		return err
	}
	s.catalogue = &c
	return nil
}

// news names the apps that were not on the list before.
func news(before, now []domain.App) string {
	var added []string
	for _, app := range now {
		if !slices.ContainsFunc(before, func(b domain.App) bool { return b.ID == app.ID }) {
			added = append(added, app.Name)
		}
	}
	if len(added) == 0 {
		return "This is the latest list. There are no new apps."
	}
	return "New on the list: " + strings.Join(added, ", ") + "."
}
