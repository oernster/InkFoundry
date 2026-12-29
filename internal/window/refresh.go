package window

import (
	"context"
	"slices"
	"strings"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
)

// This file reads the published list of apps, the first time and while InkFoundry stays open (FR-105).

// relisted shows the list that a check brought and says what is new on it. The tablet is read again;
// the boxes are read when the time comes.
func (s *Session) relisted(selection *domain.Selection) screen {
	return func(context.Context) screen {
		before := s.catalogue.Apps
		s.adopt()
		return s.list(news(before, s.catalogue.Apps), *selection)
	}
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
		return "Just checked. There are no new apps."
	}
	return "New on the list: " + strings.Join(added, ", ") + "."
}
