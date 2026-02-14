package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// FileInfo holds scanned file data
type FileInfo struct {
	Hash    string `json:"hash"`
	Content string `json:"content,omitempty"`
	Size    int64  `json:"size"`
}

// Change represents a file change between snapshots
type Change struct {
	FilePath     string `json:"file_path"`
	Type         string `json:"type"`
	Hash         string `json:"hash,omitempty"`
	Content      string `json:"content,omitempty"`
	PreviousHash string `json:"previous_hash,omitempty"`
	Size         int64  `json:"size,omitempty"`
}

// SnapshotCache represents the last_snapshot.json structure
// Supports both old format (flat file map) and new format (files + transcript)
type SnapshotCache struct {
	Files      map[string]FileCacheEntry `json:"files"`
	Transcript *TranscriptState          `json:"transcript,omitempty"`
}

// FileCacheEntry stores hash and size for change detection
type FileCacheEntry struct {
	Hash string `json:"hash"`
	Size int64  `json:"size"`
}

// TranscriptState stores conversation tracking state
type TranscriptState struct {
	SessionID   string `json:"session_id"`
	LastSentLine int   `json:"last_sent_line"`
	LastSentAt  string `json:"last_sent_at"`
}

// PatternToRegex converts a gitignore-style glob pattern to a regex string.
// Supports: *, **, ?, and path separators.
func PatternToRegex(pattern string) string {
	var result strings.Builder
	i := 0

	for i < len(pattern) {
		ch := pattern[i]

		if ch == '*' {
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				// Handle **
				if i+2 < len(pattern) && pattern[i+2] == '/' {
					// **/ matches zero or more directories
					result.WriteString("(?:.*/)?")
					i += 3
					continue
				} else if i+2 == len(pattern) {
					// ** at end matches everything
					result.WriteString(".*")
					i += 2
					continue
				}
				// ** in middle
				result.WriteString(".*")
				i += 2
			} else {
				// * matches anything except /
				result.WriteString("[^/]*")
				i++
			}
		} else if ch == '?' {
			// ? matches single character except /
			result.WriteString("[^/]")
			i++
		} else if strings.ContainsRune("[.+^${}()|\\]", rune(ch)) {
			// Escape regex special characters
			result.WriteByte('\\')
			result.WriteByte(ch)
			i++
		} else {
			result.WriteByte(ch)
			i++
		}
	}

	return result.String()
}

// MatchPattern matches a single gitignore pattern against a path.
func MatchPattern(pattern, relativePath, basename string) bool {
	// Normalize path separators to forward slash
	normalizedPath := strings.ReplaceAll(relativePath, "\\", "/")

	// Handle directory patterns (ending with /)
	if strings.HasSuffix(pattern, "/") {
		dirPattern := pattern[:len(pattern)-1]
		regex := PatternToRegex(dirPattern)
		pathRegex, err := regexp.Compile("^" + regex + "(/.*)?$")
		if err != nil {
			return false
		}
		return pathRegex.MatchString(normalizedPath)
	}

	// Pattern with no slash: match against basename or any path component
	if !strings.Contains(pattern, "/") {
		regex := PatternToRegex(pattern)
		nameRegex, err := regexp.Compile("^" + regex + "$")
		if err != nil {
			return false
		}

		// Check basename
		if nameRegex.MatchString(basename) {
			return true
		}

		// Check each path component
		parts := strings.Split(normalizedPath, "/")
		for _, part := range parts {
			if nameRegex.MatchString(part) {
				return true
			}
		}

		return false
	}

	// Pattern with slash: match against full relative path
	regex := PatternToRegex(pattern)
	pathRegex, err := regexp.Compile("^" + regex + "$")
	if err != nil {
		return false
	}
	return pathRegex.MatchString(normalizedPath)
}

// ShouldIgnorePath checks if a path should be ignored based on config ignore_patterns.
func ShouldIgnorePath(filePath, projectRoot string, config *Config) bool {
	relativePath, err := filepath.Rel(projectRoot, filePath)
	if err != nil {
		return true
	}
	// Normalize to forward slashes for pattern matching
	relativePath = filepath.ToSlash(relativePath)
	basename := filepath.Base(filePath)

	for _, pattern := range config.IgnorePatterns {
		if MatchPattern(pattern, relativePath, basename) {
			return true
		}
	}

	return false
}

// ShouldTrackFile checks if a file should be tracked based on config rules.
func ShouldTrackFile(filePath, projectRoot string, config *Config) bool {
	if ShouldIgnorePath(filePath, projectRoot, config) {
		return false
	}

	ext := filepath.Ext(filePath)
	for _, trackExt := range config.TrackExtensions {
		if ext == trackExt {
			return true
		}
	}
	return false
}

// GetTrackedFiles recursively scans and collects all tracked files with SHA256 hashes.
func GetTrackedFiles(projectRoot string, config *Config) map[string]FileInfo {
	trackedFiles := make(map[string]FileInfo)
	maxSize := config.MaxFileSize

	var scanDirectory func(dir string)
	scanDirectory = func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return // Skip directories with read errors
		}

		for _, entry := range entries {
			fullPath := filepath.Join(dir, entry.Name())

			if entry.IsDir() {
				if ShouldIgnorePath(fullPath, projectRoot, config) {
					continue
				}
				scanDirectory(fullPath)
			} else if entry.Type().IsRegular() && ShouldTrackFile(fullPath, projectRoot, config) {
				info, err := entry.Info()
				if err != nil {
					continue
				}

				if info.Size() > maxSize {
					continue
				}

				content, err := os.ReadFile(fullPath)
				if err != nil {
					continue
				}

				hash := sha256.Sum256(content)
				relativePath, err := filepath.Rel(projectRoot, fullPath)
				if err != nil {
					continue
				}
				// Normalize to forward slashes for cross-platform consistency
				relativePath = filepath.ToSlash(relativePath)

				trackedFiles[relativePath] = FileInfo{
					Hash:    hex.EncodeToString(hash[:]),
					Content: string(content),
					Size:    info.Size(),
				}
			}
		}
	}

	scanDirectory(projectRoot)
	return trackedFiles
}

// CalculateDiff detects added/modified/deleted files between current and previous snapshots.
func CalculateDiff(current map[string]FileInfo, previous map[string]FileCacheEntry) []Change {
	var changes []Change

	// First snapshot: all files are new
	if previous == nil {
		for filePath, info := range current {
			changes = append(changes, Change{
				FilePath: filePath,
				Type:     "A",
				Hash:     info.Hash,
				Content:  info.Content,
			})
		}
		return changes
	}

	// Detect added and modified files
	for filePath, info := range current {
		prev, exists := previous[filePath]

		if !exists {
			// New file
			changes = append(changes, Change{
				FilePath: filePath,
				Type:     "A",
				Hash:     info.Hash,
				Content:  info.Content,
			})
		} else if prev.Hash != info.Hash {
			// Modified file
			changes = append(changes, Change{
				FilePath:     filePath,
				Type:         "M",
				Hash:         info.Hash,
				Content:      info.Content,
				PreviousHash: prev.Hash,
			})
		}
	}

	// Detect deleted files
	for filePath, prev := range previous {
		if _, exists := current[filePath]; !exists {
			changes = append(changes, Change{
				FilePath:     filePath,
				Type:         "D",
				PreviousHash: prev.Hash,
			})
		}
	}

	return changes
}

// LoadSnapshotCache reads last_snapshot.json, handling both old and new formats.
func LoadSnapshotCache(projectRoot string) *SnapshotCache {
	snapshotPath := filepath.Join(projectRoot, ".codetracker", "cache", "last_snapshot.json")
	data, err := os.ReadFile(snapshotPath)
	if err != nil {
		return nil
	}

	// Try new structure first
	var cache SnapshotCache
	if err := json.Unmarshal(data, &cache); err == nil && cache.Files != nil {
		return &cache
	}

	// Try old structure: flat map of file paths to cache entries
	var oldFormat map[string]FileCacheEntry
	if err := json.Unmarshal(data, &oldFormat); err == nil && len(oldFormat) > 0 {
		return &SnapshotCache{Files: oldFormat}
	}

	return nil
}

// SaveSnapshotCache writes the snapshot cache to last_snapshot.json.
func SaveSnapshotCache(projectRoot string, cache *SnapshotCache) error {
	snapshotPath := filepath.Join(projectRoot, ".codetracker", "cache", "last_snapshot.json")
	return SaveJSON(snapshotPath, cache)
}

// BuildFilesCache creates a FileCacheEntry map from current tracked files (hash + size only).
func BuildFilesCache(currentFiles map[string]FileInfo) map[string]FileCacheEntry {
	filesData := make(map[string]FileCacheEntry, len(currentFiles))
	for filePath, info := range currentFiles {
		filesData[filePath] = FileCacheEntry{
			Hash: info.Hash,
			Size: info.Size,
		}
	}
	return filesData
}
