package sqlite

import (
	"context"
	"database/sql"
	"time"
)

// AppSettingsRepository persists app settings (key-value) in SQLite.
type AppSettingsRepository struct {
	db *sql.DB
}

// NewAppSettingsRepository creates a new AppSettingsRepository.
func NewAppSettingsRepository(db *sql.DB) *AppSettingsRepository {
	return &AppSettingsRepository{db: db}
}

// Get returns the value for the given key.
func (r *AppSettingsRepository) Get(ctx context.Context, key string) (string, error) {
	var value string
	err := r.db.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// Set saves a key-value pair.
func (r *AppSettingsRepository) Set(ctx context.Context, key, value string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.ExecContext(ctx, `INSERT INTO app_settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, now)
	return err
}
