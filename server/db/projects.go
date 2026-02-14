package db

import (
	"crypto/sha256"
	"database/sql"
	"fmt"

	"github.com/codetracker/server/models"
	"github.com/google/uuid"
)

// CreateProject inserts a new project for the given user.
func CreateProject(db DBTX, userID, name, description string) (*models.Project, error) {
	id := uuid.New().String()
	projectHash := generateProjectHash(id)

	var project models.Project
	err := db.QueryRow(
		`INSERT INTO projects (id, project_hash, user_id, name, description)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, project_hash, user_id, name, description, created_at`,
		id, projectHash, userID, name, description,
	).Scan(&project.ID, &project.ProjectHash, &project.UserID, &project.Name, &project.Description, &project.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert project: %w", err)
	}

	return &project, nil
}

// FindProjectByHash returns a project by its hash.
func FindProjectByHash(db DBTX, projectHash string) (*models.Project, error) {
	var project models.Project
	err := db.QueryRow(
		`SELECT id, project_hash, user_id, name, description, created_at
		 FROM projects WHERE project_hash = $1`,
		projectHash,
	).Scan(&project.ID, &project.ProjectHash, &project.UserID, &project.Name, &project.Description, &project.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query project: %w", err)
	}

	return &project, nil
}

// ListProjectsByUser returns all projects owned by the given user.
func ListProjectsByUser(db DBTX, userID string) ([]models.Project, error) {
	rows, err := db.Query(
		`SELECT id, project_hash, user_id, name, description, created_at
		 FROM projects WHERE user_id = $1 ORDER BY created_at`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query projects: %w", err)
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.ProjectHash, &p.UserID, &p.Name, &p.Description, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		projects = append(projects, p)
	}

	return projects, rows.Err()
}

// generateProjectHash creates a 16-char hex hash from the project UUID.
func generateProjectHash(projectID string) string {
	h := sha256.Sum256([]byte(projectID))
	return fmt.Sprintf("%x", h[:8])
}
