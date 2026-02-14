package handlers

import (
	"database/sql"
	"net/http"

	"github.com/codetracker/server/db"
	"github.com/codetracker/server/middleware"
)

// Stats groups stats-related handlers.
type Stats struct {
	DB *sql.DB
}

// UserStats handles GET /api/stats/user.
func (s *Stats) UserStats(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stats, err := db.GetUserStats(s.DB, user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch stats")
		return
	}

	writeJSON(w, http.StatusOK, stats)
}
