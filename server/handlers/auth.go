package handlers

import (
	"database/sql"
	"net/http"

	"github.com/codetracker/server/db"
	"github.com/codetracker/server/models"
)

// Auth groups auth-related handlers.
type Auth struct {
	DB         *sql.DB
	BcryptCost int
}

// Register handles POST /api/auth/register.
func (a *Auth) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "username, email, and password are required")
		return
	}

	user, err := db.CreateUser(a.DB, req, a.BcryptCost)
	if err != nil {
		writeError(w, http.StatusConflict, "username or email already exists")
		return
	}

	writeJSON(w, http.StatusCreated, models.RegisterResponse{
		UserID:    user.ID,
		Username:  user.Username,
		Email:     user.Email,
		APIKey:    user.APIKey,
		CreatedAt: user.CreatedAt,
	})
}

// Login handles POST /api/auth/login.
func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	user, err := db.AuthenticateUser(a.DB, req.Username, req.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	projects, err := db.ListProjectsByUser(a.DB, user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch projects")
		return
	}

	var projectSummaries []models.ProjectSummary
	for _, p := range projects {
		projectSummaries = append(projectSummaries, models.ProjectSummary{
			ProjectID:   p.ID,
			ProjectHash: p.ProjectHash,
			Name:        p.Name,
			Description: p.Description,
		})
	}

	writeJSON(w, http.StatusOK, models.LoginResponse{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		APIKey:   user.APIKey,
		Projects: projectSummaries,
	})
}
