package models

import (
	"encoding/json"
	"time"
)

// --- Domain Models ---

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	APIKey       string    `json:"api_key"`
	CreatedAt    time.Time `json:"created_at"`
}

type Project struct {
	ID          string    `json:"id"`
	ProjectHash string    `json:"project_hash"`
	UserID      string    `json:"user_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Snapshot struct {
	ID               string     `json:"id"`
	ProjectID        string     `json:"project_id"`
	Message          string     `json:"message"`
	ParentSnapshotID *string    `json:"parent_snapshot_id,omitempty"`
	ClaudeSessionID  string     `json:"claude_session_id,omitempty"`
	InteractionType  string     `json:"interaction_type,omitempty"`
	StartedAt        *time.Time `json:"started_at,omitempty"`
	EndedAt          *time.Time `json:"ended_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type SnapshotChange struct {
	ID               int64  `json:"id"`
	SnapshotID       string `json:"snapshot_id"`
	FilePath         string `json:"file_path"`
	ChangeType       string `json:"change_type"`
	FileHash         string `json:"file_hash,omitempty"`
	PreviousFileHash string `json:"previous_file_hash,omitempty"`
	Size             int64  `json:"size"`
	LinesAdded       int    `json:"lines_added"`
	LinesRemoved     int    `json:"lines_removed"`
}

type FileContent struct {
	Hash     string    `json:"hash"`
	Content  string    `json:"content"`
	Size     int64     `json:"size"`
	StoredAt time.Time `json:"stored_at"`
}

type Conversation struct {
	ID        int64           `json:"id"`
	ProjectID string          `json:"project_id"`
	SessionID string          `json:"session_id"`
	LineIndex int             `json:"line_index"`
	EntryType string          `json:"entry_type,omitempty"`
	Message   json.RawMessage `json:"message"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// --- Request DTOs ---

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type CreateProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type ChangeEntry struct {
	FilePath     string `json:"file_path"`
	Type         string `json:"type"`
	Hash         string `json:"hash,omitempty"`
	Content      string `json:"content,omitempty"`
	PreviousHash string `json:"previous_hash,omitempty"`
	Size         int64  `json:"size,omitempty"`
}

type CreateSnapshotRequest struct {
	ProjectHash      string        `json:"project_hash"`
	Message          string        `json:"message"`
	Changes          []ChangeEntry `json:"changes"`
	ParentSnapshotID string        `json:"parent_snapshot_id,omitempty"`
	ClaudeSessionID  string        `json:"claude_session_id,omitempty"`
}

type CreateInteractionRequest struct {
	ProjectHash      string        `json:"project_hash"`
	Message          string        `json:"message"`
	Changes          []ChangeEntry `json:"changes"`
	ParentSnapshotID string        `json:"parent_snapshot_id,omitempty"`
	ClaudeSessionID  string        `json:"claude_session_id,omitempty"`
	StartedAt        string        `json:"started_at,omitempty"`
	EndedAt          string        `json:"ended_at,omitempty"`
}

type ConversationEntry struct {
	LineIndex int             `json:"line_index"`
	EntryType string          `json:"type,omitempty"`
	Message   json.RawMessage `json:"message,omitempty"`
	// Allow the entire entry to be stored as the message if no "message" field
}

type CreateConversationRequest struct {
	ProjectHash string              `json:"project_hash"`
	SessionID   string              `json:"session_id"`
	Entries     []json.RawMessage   `json:"entries"`
}

// --- Response DTOs ---

type RegisterResponse struct {
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	APIKey    string    `json:"api_key"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginResponse struct {
	UserID   string           `json:"user_id"`
	Username string           `json:"username"`
	Email    string           `json:"email"`
	APIKey   string           `json:"api_key"`
	Projects []ProjectSummary `json:"projects"`
}

type ProjectSummary struct {
	ProjectID   string `json:"project_id"`
	ProjectHash string `json:"project_hash"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateProjectResponse struct {
	ProjectID   string    `json:"project_id"`
	ProjectHash string    `json:"project_hash"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type SnapshotStatistics struct {
	TotalFiles    int `json:"total_files"`
	FilesAdded    int `json:"files_added"`
	FilesModified int `json:"files_modified"`
	FilesDeleted  int `json:"files_deleted"`
	LinesAdded    int `json:"lines_added"`
	LinesRemoved  int `json:"lines_removed"`
}

type CreateSnapshotResponse struct {
	SnapshotID      string             `json:"snapshot_id"`
	ProjectID       string             `json:"project_id"`
	Message         string             `json:"message"`
	InteractionType string             `json:"interaction_type,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
	Statistics      SnapshotStatistics `json:"statistics"`
}

type SnapshotListResponse struct {
	Snapshots []SnapshotSummary `json:"snapshots"`
	Total     int               `json:"total"`
	Limit     int               `json:"limit"`
	Offset    int               `json:"offset"`
}

type SnapshotSummary struct {
	ID              string    `json:"id"`
	Message         string    `json:"message"`
	InteractionType string    `json:"interaction_type,omitempty"`
	ClaudeSessionID string    `json:"claude_session_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type SnapshotDetailResponse struct {
	Snapshot Snapshot         `json:"snapshot"`
	Changes  []SnapshotChange `json:"changes"`
}

type UserStats struct {
	TotalSnapshots    int              `json:"total_snapshots"`
	TotalInteractions int              `json:"total_interactions"`
	TotalLinesAdded   int              `json:"total_lines_added"`
	TotalLinesRemoved int              `json:"total_lines_removed"`
	TotalFilesChanged int              `json:"total_files_changed"`
	Projects          []ProjectStats   `json:"projects"`
}

type ProjectStats struct {
	ProjectID     string `json:"project_id"`
	ProjectHash   string `json:"project_hash"`
	Name          string `json:"name"`
	Snapshots     int    `json:"snapshots"`
	Interactions  int    `json:"interactions"`
	LinesAdded    int    `json:"lines_added"`
	LinesRemoved  int    `json:"lines_removed"`
	FilesChanged  int    `json:"files_changed"`
}

// NormalizeChangeType converts long-form change types to single-char.
func NormalizeChangeType(t string) string {
	switch t {
	case "added", "A":
		return "A"
	case "modified", "M":
		return "M"
	case "deleted", "D":
		return "D"
	default:
		return t
	}
}
