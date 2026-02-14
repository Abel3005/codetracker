package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/codetracker/server/db"
	"github.com/codetracker/server/middleware"
	"github.com/codetracker/server/models"
)

// Conversations groups conversation-related handlers.
type Conversations struct {
	DB *sql.DB
}

// Create handles POST /api/conversations.
func (c *Conversations) Create(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateConversationRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.ProjectHash == "" || req.SessionID == "" {
		writeError(w, http.StatusBadRequest, "project_hash and session_id are required")
		return
	}

	project, err := db.FindProjectByHash(c.DB, req.ProjectHash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	if project == nil || project.UserID != user.ID {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}

	// Begin transaction for batch upsert
	tx, err := c.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer tx.Rollback()

	for _, raw := range req.Entries {
		// Parse each entry to extract line_index and type
		var entry struct {
			LineIndex int    `json:"line_index"`
			Type      string `json:"type"`
		}
		if err := json.Unmarshal(raw, &entry); err != nil {
			continue
		}

		// Store the entire raw entry as the message
		if err := db.UpsertConversationEntry(tx, project.ID, req.SessionID,
			entry.LineIndex, entry.Type, raw); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to store conversation entry")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"entries": len(req.Entries),
	})
}
