package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dsooraj/url-shortener/internal/model"
	_ "github.com/go-sql-driver/mysql"
)

type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(dsn string) (*MySQLStore, error) {
	db, err := sql.Open("mysql", dsn)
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

	return &MySQLStore{db: db}, nil
}

func (m *MySQLStore) Save(ctx context.Context, shortURL model.ShortURL) error {
	query := `INSERT INTO urls (id, original_url, created_at) VALUES (?, ?, ?)`
	_, err := m.db.ExecContext(ctx, query, shortURL.ID, shortURL.Original, shortURL.CreatedAt)
	return err
}

func (m *MySQLStore) Get(ctx context.Context, id string) (model.ShortURL, error) {
	query := `SELECT id, original_url, created_at FROM urls WHERE id = ?`
	row := m.db.QueryRowContext(ctx, query, id)

	var shortURL model.ShortURL
	// MySQL driver might return []byte for TIMESTAMP depending on parseTime param.
	// We assumed parseTime=true in config default DSN.
	if err := row.Scan(&shortURL.ID, &shortURL.Original, &shortURL.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return model.ShortURL{}, ErrNotFound
		}
		return model.ShortURL{}, err
	}

	return shortURL, nil
}

func (m *MySQLStore) Close() error {
	return m.db.Close()
}
