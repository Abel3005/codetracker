package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config mirrors .codetracker/config.json
type Config struct {
	Version              string              `json:"version"`
	ServerURL            string              `json:"server_url"`
	ConversationTracking *ConversationConfig `json:"conversation_tracking,omitempty"`
	IgnorePatterns       []string            `json:"ignore_patterns"`
	TrackExtensions      []string            `json:"track_extensions"`
	MaxFileSize          int64               `json:"max_file_size"`
	AutoSnapshot         AutoSnapshot        `json:"auto_snapshot"`
}

// ConversationConfig holds conversation tracking settings
type ConversationConfig struct {
	Enabled            *bool `json:"enabled,omitempty"`
	MaxEntriesPerReq   int   `json:"max_entries_per_request,omitempty"`
}

// AutoSnapshot holds auto-snapshot configuration
type AutoSnapshot struct {
	Enabled          *bool    `json:"enabled,omitempty"`
	MinInterval      int      `json:"min_interval_seconds,omitempty"`
	SkipPatterns     []string `json:"skip_patterns,omitempty"`
	OnlyOnChanges    bool     `json:"only_on_changes"`
}

// Credentials mirrors .codetracker/credentials.json
type Credentials struct {
	APIKey             string `json:"api_key"`
	Username           string `json:"username"`
	Email              string `json:"email"`
	CurrentProjectHash string `json:"current_project_hash"`
}

// SessionData represents the current_session.json cache file
type SessionData struct {
	PreSnapshotID  string `json:"pre_snapshot_id"`
	Prompt         string `json:"prompt"`
	ClaudeSessionID string `json:"claude_session_id"`
	StartedAt      string `json:"started_at"`
}

// FindProjectRoot walks up from cwd looking for .codetracker/ directory
func FindProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		trackerDir := filepath.Join(dir, ".codetracker")
		info, err := os.Stat(trackerDir)
		if err == nil && info.IsDir() {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached filesystem root
			return "", os.ErrNotExist
		}
		dir = parent
	}
}

// LoadConfig reads and parses .codetracker/config.json
func LoadConfig(projectRoot string) (*Config, error) {
	configPath := filepath.Join(projectRoot, ".codetracker", "config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// Set defaults
	if config.MaxFileSize == 0 {
		config.MaxFileSize = 1024 * 1024 // 1MB
	}
	if config.ServerURL == "" {
		config.ServerURL = "http://localhost:5000"
	}

	return &config, nil
}

// LoadCredentials reads and parses .codetracker/credentials.json
func LoadCredentials(projectRoot string) (*Credentials, error) {
	credPath := filepath.Join(projectRoot, ".codetracker", "credentials.json")
	data, err := os.ReadFile(credPath)
	if err != nil {
		return nil, err
	}

	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, err
	}

	return &creds, nil
}

// LoadSessionData reads the current session cache file
func LoadSessionData(projectRoot string) (*SessionData, error) {
	sessionPath := filepath.Join(projectRoot, ".codetracker", "cache", "current_session.json")
	data, err := os.ReadFile(sessionPath)
	if err != nil {
		return nil, err
	}

	var session SessionData
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}

	return &session, nil
}

// SaveSessionData writes session data to cache
func SaveSessionData(projectRoot string, session *SessionData) error {
	cacheDir := filepath.Join(projectRoot, ".codetracker", "cache")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(cacheDir, "current_session.json"), data, 0644)
}

// DeleteSessionData removes the current session cache file
func DeleteSessionData(projectRoot string) {
	sessionPath := filepath.Join(projectRoot, ".codetracker", "cache", "current_session.json")
	os.Remove(sessionPath)
}

// SaveJSON writes any JSON-serializable data to a file, creating parent dirs
func SaveJSON(filePath string, data interface{}) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, jsonData, 0644)
}

// LoadJSON reads and parses any JSON file into a map
func LoadJSON(filePath string) (map[string]interface{}, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}
