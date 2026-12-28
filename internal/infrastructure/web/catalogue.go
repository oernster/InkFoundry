package web

import (
	"context"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/infrastructure/catalogue"
)

// MaxCatalogue is the largest catalogue that is read (NFR-SEC-002).
const MaxCatalogue = 1 << 20

// Catalogue is the published catalogue at its address.
type Catalogue struct {
	Client  *Client
	Address string
}

// Fetch reads it.
func (c Catalogue) Fetch(ctx context.Context) (domain.Catalogue, error) {
	text, err := c.Client.Read(ctx, c.Address, MaxCatalogue)
	if err != nil {
		return domain.Catalogue{}, err
	}
	return catalogue.Read(text)
}
