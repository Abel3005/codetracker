package db

import (
	"database/sql"
	"fmt"

	"github.com/codetracker/server/models"
)

// UpsertFileContent stores file content by hash (content-addressed dedup).
func UpsertFileContent(db DBTX, hash, content string, size int64) error {
	_, err := db.Exec(
		`INSERT INTO file_contents (hash, content, size)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (hash) DO NOTHING`,
		hash, content, size,
	)
	if err != nil {
		return fmt.Errorf("upsert file content: %w", err)
	}
	return nil
}

// GetFileContent retrieves file content by hash.
func GetFileContent(db DBTX, hash string) (*models.FileContent, error) {
	var fc models.FileContent
	err := db.QueryRow(
		`SELECT hash, content, size, stored_at FROM file_contents WHERE hash = $1`,
		hash,
	).Scan(&fc.Hash, &fc.Content, &fc.Size, &fc.StoredAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query file content: %w", err)
	}
	return &fc, nil
}
