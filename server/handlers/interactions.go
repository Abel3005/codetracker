package handlers

import (
	"database/sql"
	"net/http"

	"github.com/codetracker/server/middleware"
	"github.com/codetracker/server/models"
)

// Interactions groups interaction-related handlers.
type Interactions struct {
	DB *sql.DB
}

// Create handles POST /api/interactions.
func (i *Interactions) Create(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateInteractionRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.ProjectHash == "" {
		writeError(w, http.StatusBadRequest, "project_hash is required")
		return
	}

	resp, err := createSnapshotCore(i.DB, user.ID, req.ProjectHash, req.Message, req.Changes,
		req.ParentSnapshotID, req.ClaudeSessionID, "post", &req.StartedAt, &req.EndedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}
