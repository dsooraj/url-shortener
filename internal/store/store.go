package store

import (
	"context"
	"errors"

	"github.com/dsooraj/url-shortener/internal/model"
)

var (
	ErrNotFound = errors.New("url not found")
)

type Store interface {
	Save(ctx context.Context, shortURL model.ShortURL) error
	Get(ctx context.Context, id string) (model.ShortURL, error)
	Close() error // For closing DB connections
}
