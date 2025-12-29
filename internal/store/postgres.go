package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dsooraj/url-shortener/internal/model"
	_ "github.com/lib/pq"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Create table if not exists
	query := `
	CREATE TABLE IF NOT EXISTS urls (
		id VARCHAR(50) PRIMARY KEY,
		original_url TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL
	);`
	if _, err := db.Exec(query); err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return &PostgresStore{db: db}, nil
}

func (p *PostgresStore) Save(ctx context.Context, shortURL model.ShortURL) error {
	query := `INSERT INTO urls (id, original_url, created_at) VALUES ($1, $2, $3)`
	_, err := p.db.ExecContext(ctx, query, shortURL.ID, shortURL.Original, shortURL.CreatedAt)
	return err
}

func (p *PostgresStore) Get(ctx context.Context, id string) (model.ShortURL, error) {
	query := `SELECT id, original_url, created_at FROM urls WHERE id = $1`
	row := p.db.QueryRowContext(ctx, query, id)

	var shortURL model.ShortURL
	if err := row.Scan(&shortURL.ID, &shortURL.Original, &shortURL.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return model.ShortURL{}, ErrNotFound
		}
		return model.ShortURL{}, err
	}

	return shortURL, nil
}

func (p *PostgresStore) Close() error {
	return p.db.Close()
}
