package store

import (
	"context"
	"sync"

	"github.com/dsooraj/url-shortener/internal/model"
)

type MemoryStore struct {
	data sync.Map
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

func (m *MemoryStore) Save(ctx context.Context, shortURL model.ShortURL) error {
	m.data.Store(shortURL.ID, shortURL)
	return nil
}

func (m *MemoryStore) Get(ctx context.Context, id string) (model.ShortURL, error) {
	val, ok := m.data.Load(id)
	if !ok {
		return model.ShortURL{}, ErrNotFound
	}
	return val.(model.ShortURL), nil
}

func (m *MemoryStore) Close() error {
	return nil
}
