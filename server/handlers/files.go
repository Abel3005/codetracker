package handlers

import (
	"database/sql"
	"net/http"

	"github.com/codetracker/server/db"
	"github.com/codetracker/server/middleware"
	"github.com/codetracker/server/router"
)

// Files groups file-related handlers.
type Files struct {
	DB *sql.DB
}

// Get handles GET /api/files/{hash}.
func (f *Files) Get(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	hash := router.Param(r, "hash")
	if hash == "" {
		writeError(w, http.StatusBadRequest, "hash is required")
		return
	}

	fc, err := db.GetFileContent(f.DB, hash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	if fc == nil {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}

	writeJSON(w, http.StatusOK, fc)
}
