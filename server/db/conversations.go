package db

import (
	"encoding/json"
	"fmt"
)

// UpsertConversationEntry inserts or updates a conversation entry.
func UpsertConversationEntry(db DBTX, projectID, sessionID string, lineIndex int, entryType string, message json.RawMessage) error {
	_, err := db.Exec(
		`INSERT INTO conversations (project_id, session_id, line_index, entry_type, message)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (project_id, session_id, line_index) DO UPDATE
		 SET entry_type = EXCLUDED.entry_type,
		     message = EXCLUDED.message,
		     updated_at = NOW()`,
		projectID, sessionID, lineIndex, entryType, message,
	)
	if err != nil {
		return fmt.Errorf("upsert conversation entry: %w", err)
	}
	return nil
}
