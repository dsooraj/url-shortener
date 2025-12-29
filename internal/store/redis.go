package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/dsooraj/url-shortener/internal/model"
	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(addr string) (*RedisStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisStore{client: client}, nil
}

func (r *RedisStore) Save(ctx context.Context, shortURL model.ShortURL) error {
	data, err := json.Marshal(shortURL)
	if err != nil {
		return err
	}
	// Cache for 24 hours, or whatever duration is appropriate.
	// For a strict "cache" it might be shorter, but requirements don't specify.
	return r.client.Set(ctx, shortURL.ID, data, 24*time.Hour).Err()
}

func (r *RedisStore) Get(ctx context.Context, id string) (model.ShortURL, error) {
	val, err := r.client.Get(ctx, id).Result()
	if err == redis.Nil {
		return model.ShortURL{}, ErrNotFound
	}
	if err != nil {
		return model.ShortURL{}, err
	}

	var shortURL model.ShortURL
	if err := json.Unmarshal([]byte(val), &shortURL); err != nil {
		return model.ShortURL{}, err
	}

	return shortURL, nil
}

func (r *RedisStore) Close() error {
	return r.client.Close()
}
