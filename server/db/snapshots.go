package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/codetracker/server/models"
	"github.com/google/uuid"
)

// CreateSnapshot inserts a snapshot row and returns it.
func CreateSnapshot(db DBTX, projectID, message string, parentSnapshotID *string,
	claudeSessionID, interactionType string, startedAt, endedAt *time.Time) (*models.Snapshot, error) {

	id := uuid.New().String()
	var snap models.Snapshot

	err := db.QueryRow(
		`INSERT INTO snapshots (id, project_id, message, parent_snapshot_id, claude_session_id, interaction_type, started_at, ended_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, project_id, message, parent_snapshot_id, claude_session_id, interaction_type, started_at, ended_at, created_at`,
		id, projectID, message, parentSnapshotID, claudeSessionID, interactionType, startedAt, endedAt,
	).Scan(&snap.ID, &snap.ProjectID, &snap.Message, &snap.ParentSnapshotID,
		&snap.ClaudeSessionID, &snap.InteractionType, &snap.StartedAt, &snap.EndedAt, &snap.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert snapshot: %w", err)
	}

	return &snap, nil
}

// InsertSnapshotChange inserts a single change record.
func InsertSnapshotChange(db DBTX, snapshotID, filePath, changeType, fileHash, previousFileHash string,
	size int64, linesAdded, linesRemoved int) error {

	_, err := db.Exec(
		`INSERT INTO snapshot_changes (snapshot_id, file_path, change_type, file_hash, previous_file_hash, size, lines_added, lines_removed)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		snapshotID, filePath, changeType, fileHash, previousFileHash, size, linesAdded, linesRemoved,
	)
	if err != nil {
		return fmt.Errorf("insert snapshot change: %w", err)
	}
	return nil
}

// GetSnapshot retrieves a snapshot by ID.
func GetSnapshot(db DBTX, snapshotID string) (*models.Snapshot, error) {
	var snap models.Snapshot
	err := db.QueryRow(
		`SELECT id, project_id, message, parent_snapshot_id, claude_session_id, interaction_type, started_at, ended_at, created_at
		 FROM snapshots WHERE id = $1`,
		snapshotID,
	).Scan(&snap.ID, &snap.ProjectID, &snap.Message, &snap.ParentSnapshotID,
		&snap.ClaudeSessionID, &snap.InteractionType, &snap.StartedAt, &snap.EndedAt, &snap.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query snapshot: %w", err)
	}
	return &snap, nil
}

// GetSnapshotChanges retrieves all changes for a snapshot.
func GetSnapshotChanges(db DBTX, snapshotID string) ([]models.SnapshotChange, error) {
	rows, err := db.Query(
		`SELECT id, snapshot_id, file_path, change_type, file_hash, previous_file_hash, size, lines_added, lines_removed
		 FROM snapshot_changes WHERE snapshot_id = $1 ORDER BY id`,
		snapshotID,
	)
	if err != nil {
		return nil, fmt.Errorf("query snapshot changes: %w", err)
	}
	defer rows.Close()

	var changes []models.SnapshotChange
	for rows.Next() {
		var c models.SnapshotChange
		if err := rows.Scan(&c.ID, &c.SnapshotID, &c.FilePath, &c.ChangeType,
			&c.FileHash, &c.PreviousFileHash, &c.Size, &c.LinesAdded, &c.LinesRemoved); err != nil {
			return nil, fmt.Errorf("scan snapshot change: %w", err)
		}
		changes = append(changes, c)
	}
	return changes, rows.Err()
}

// ListSnapshots returns snapshots for a project with pagination.
func ListSnapshots(db DBTX, projectID string, limit, offset int, orderDesc bool) ([]models.Snapshot, int, error) {
	var total int
	err := db.QueryRow(`SELECT COUNT(*) FROM snapshots WHERE project_id = $1`, projectID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count snapshots: %w", err)
	}

	order := "ASC"
	if orderDesc {
		order = "DESC"
	}

	rows, err := db.Query(
		fmt.Sprintf(
			`SELECT id, project_id, message, parent_snapshot_id, claude_session_id, interaction_type, started_at, ended_at, created_at
			 FROM snapshots WHERE project_id = $1 ORDER BY created_at %s LIMIT $2 OFFSET $3`, order),
		projectID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("query snapshots: %w", err)
	}
	defer rows.Close()

	var snapshots []models.Snapshot
	for rows.Next() {
		var s models.Snapshot
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.Message, &s.ParentSnapshotID,
			&s.ClaudeSessionID, &s.InteractionType, &s.StartedAt, &s.EndedAt, &s.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan snapshot: %w", err)
		}
		snapshots = append(snapshots, s)
	}

	return snapshots, total, rows.Err()
}
