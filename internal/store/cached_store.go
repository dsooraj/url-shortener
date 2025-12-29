package store

import (
	"context"
	"log"

	"github.com/dsooraj/url-shortener/internal/model"
)

type CachedStore struct {
	primary Store
	cache   Store
}

func NewCachedStore(primary, cache Store) *CachedStore {
	return &CachedStore{
		primary: primary,
		cache:   cache,
	}
}

func (c *CachedStore) Save(ctx context.Context, shortURL model.ShortURL) error {
	// Save to primary first (source of truth)
	if err := c.primary.Save(ctx, shortURL); err != nil {
		return err
	}

	// Save to cache (best effort)
	if err := c.cache.Save(ctx, shortURL); err != nil {
		log.Printf("Failed to save to cache: %v", err)
	}

	return nil
}

func (c *CachedStore) Get(ctx context.Context, id string) (model.ShortURL, error) {
	// Try cache first
	val, err := c.cache.Get(ctx, id)
	if err == nil {
		return val, nil
	}

	// If cache miss or error, fallback to primary
	val, err = c.primary.Get(ctx, id)
	if err != nil {
		return model.ShortURL{}, err
	}

	// Populate cache
	go func() {
		if err := c.cache.Save(context.Background(), val); err != nil {
			log.Printf("Failed to populate cache: %v", err)
		}
	}()

	return val, nil
}

func (c *CachedStore) Close() error {
	_ = c.cache.Close()
	return c.primary.Close()
}
