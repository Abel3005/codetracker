package handlers

import (
	"database/sql"
	"net/http"

	"github.com/codetracker/server/db"
	"github.com/codetracker/server/middleware"
	"github.com/codetracker/server/models"
)

// Projects groups project-related handlers.
type Projects struct {
	DB *sql.DB
}

// Create handles POST /api/projects.
func (p *Projects) Create(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateProjectRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	project, err := db.CreateProject(p.DB, user.ID, req.Name, req.Description)
	if err != nil {
		writeError(w, http.StatusConflict, "project with this name already exists")
		return
	}

	writeJSON(w, http.StatusCreated, models.CreateProjectResponse{
		ProjectID:   project.ID,
		ProjectHash: project.ProjectHash,
		Name:        project.Name,
		Description: project.Description,
		CreatedAt:   project.CreatedAt,
	})
}
