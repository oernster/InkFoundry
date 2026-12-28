package web

import (
	"context"
	"errors"
	"io"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/infrastructure/catalogue"
)

// maxCatalogue is the largest catalogue that is read (NFR-SEC-002).
const maxCatalogue = 1 << 20

var errCatalogueTooLong = errors.New("the catalogue is too long to be one")

// Catalogue is the published catalogue at its address.
type Catalogue struct {
	Client  *Client
	Address string
}

// Fetch reads it.
func (c Catalogue) Fetch(ctx context.Context) (domain.Catalogue, error) {
	var text []byte
	err := c.Client.get(ctx, c.Address, func(body io.Reader) error {
		var err error
		text, err = io.ReadAll(io.LimitReader(body, maxCatalogue+1))
		if err == nil && len(text) > maxCatalogue {
			err = errCatalogueTooLong
		}
		return err
	})
	if err != nil {
		return domain.Catalogue{}, err
	}
	return catalogue.Read(text)
}
