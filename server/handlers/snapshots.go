package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/codetracker/server/db"
	"github.com/codetracker/server/diff"
	"github.com/codetracker/server/middleware"
	"github.com/codetracker/server/models"
	"github.com/codetracker/server/router"
)

// Snapshots groups snapshot-related handlers.
type Snapshots struct {
	DB *sql.DB
}

// Create handles POST /api/snapshots.
func (s *Snapshots) Create(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateSnapshotRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.ProjectHash == "" {
		writeError(w, http.StatusBadRequest, "project_hash is required")
		return
	}

	resp, err := createSnapshotCore(s.DB, user.ID, req.ProjectHash, req.Message, req.Changes,
		req.ParentSnapshotID, req.ClaudeSessionID, "", nil, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

// List handles GET /api/projects/{project_hash}/snapshots.
func (s *Snapshots) List(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	projectHash := router.Param(r, "project_hash")
	project, err := db.FindProjectByHash(s.DB, projectHash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	if project == nil || project.UserID != user.ID {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	orderDesc := r.URL.Query().Get("order") == "desc"

	snapshots, total, err := db.ListSnapshots(s.DB, project.ID, limit, offset, orderDesc)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	var summaries []models.SnapshotSummary
	for _, snap := range snapshots {
		summaries = append(summaries, models.SnapshotSummary{
			ID:              snap.ID,
			Message:         snap.Message,
			InteractionType: snap.InteractionType,
			ClaudeSessionID: snap.ClaudeSessionID,
			CreatedAt:       snap.CreatedAt,
		})
	}

	writeJSON(w, http.StatusOK, models.SnapshotListResponse{
		Snapshots: summaries,
		Total:     total,
		Limit:     limit,
		Offset:    offset,
	})
}

// Detail handles GET /api/snapshots/{snapshot_id}.
func (s *Snapshots) Detail(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	snapshotID := router.Param(r, "snapshot_id")
	snap, err := db.GetSnapshot(s.DB, snapshotID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	if snap == nil {
		writeError(w, http.StatusNotFound, "snapshot not found")
		return
	}

	changes, err := db.GetSnapshotChanges(s.DB, snapshotID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	writeJSON(w, http.StatusOK, models.SnapshotDetailResponse{
		Snapshot: *snap,
		Changes:  changes,
	})
}

// createSnapshotCore is the shared logic for creating snapshots and interactions.
func createSnapshotCore(database *sql.DB, userID, projectHash, message string,
	changes []models.ChangeEntry, parentSnapshotID, claudeSessionID, interactionType string,
	startedAt, endedAt *string) (*models.CreateSnapshotResponse, error) {

	// Look up project
	project, err := db.FindProjectByHash(database, projectHash)
	if err != nil {
		return nil, err
	}
	if project == nil || project.UserID != userID {
		return nil, fmt.Errorf("project not found")
	}

	// Begin transaction
	tx, err := database.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Parse parent snapshot ID
	var parentPtr *string
	if parentSnapshotID != "" {
		parentPtr = &parentSnapshotID
	}

	// Parse timestamps
	var startedAtTime, endedAtTime *time.Time
	if startedAt != nil && *startedAt != "" {
		t, err := time.Parse(time.RFC3339, *startedAt)
		if err == nil {
			startedAtTime = &t
		}
	}
	if endedAt != nil && *endedAt != "" {
		t, err := time.Parse(time.RFC3339, *endedAt)
		if err == nil {
			endedAtTime = &t
		}
	}

	// Create snapshot
	snap, err := db.CreateSnapshot(tx, project.ID, message, parentPtr,
		claudeSessionID, interactionType, startedAtTime, endedAtTime)
	if err != nil {
		return nil, err
	}

	// Process changes
	stats := models.SnapshotStatistics{}
	for _, change := range changes {
		changeType := models.NormalizeChangeType(change.Type)

		// Store file content (content-addressed)
		if change.Content != "" && change.Hash != "" {
			size := change.Size
			if size == 0 {
				size = int64(len(change.Content))
			}
			if err := db.UpsertFileContent(tx, change.Hash, change.Content, size); err != nil {
				return nil, err
			}
		}

		// Calculate diff statistics
		var linesAdded, linesRemoved int
		switch changeType {
		case "A":
			linesAdded = diff.CountLines(change.Content)
			stats.FilesAdded++
		case "M":
			if change.PreviousHash != "" {
				oldContent := ""
				fc, err := db.GetFileContent(tx, change.PreviousHash)
				if err == nil && fc != nil {
					oldContent = fc.Content
				}
				result := diff.Compute(oldContent, change.Content)
				linesAdded = result.LinesAdded
				linesRemoved = result.LinesRemoved
			} else {
				linesAdded = diff.CountLines(change.Content)
			}
			stats.FilesModified++
		case "D":
			if change.PreviousHash != "" {
				fc, err := db.GetFileContent(tx, change.PreviousHash)
				if err == nil && fc != nil {
					linesRemoved = diff.CountLines(fc.Content)
				}
			}
			stats.FilesDeleted++
		}

		stats.LinesAdded += linesAdded
		stats.LinesRemoved += linesRemoved
		stats.TotalFiles++

		size := change.Size
		if size == 0 && change.Content != "" {
			size = int64(len(change.Content))
		}

		if err := db.InsertSnapshotChange(tx, snap.ID, change.FilePath, changeType,
			change.Hash, change.PreviousHash, size, linesAdded, linesRemoved); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return &models.CreateSnapshotResponse{
		SnapshotID:      snap.ID,
		ProjectID:       project.ID,
		Message:         message,
		InteractionType: interactionType,
		CreatedAt:       snap.CreatedAt,
		Statistics:      stats,
	}, nil
}
