package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
)

// logOutput is where diagnostic messages go (stderr, never stdout)
var logOutput io.Writer = os.Stderr

func main() {
	// Always exit 0 — never block the caller
	code := run()
	os.Exit(code)
}

func run() int {
	if len(os.Args) < 2 {
		fmt.Fprintln(logOutput, "usage: codetracker <pre|post> [flags]")
		return 0
	}

	subcommand := os.Args[1]
	switch subcommand {
	case "pre":
		runPre(os.Args[2:])
	case "post":
		runPost(os.Args[2:])
	default:
		fmt.Fprintf(logOutput, "unknown command: %s\n", subcommand)
	}

	return 0
}

// stdinInput holds JSON data read from stdin
type stdinInput struct {
	Prompt    string `json:"prompt"`
	SessionID string `json:"session_id"`
	Timestamp string `json:"timestamp"`
}

// readStdin attempts to read JSON from stdin.
// Only reads if stdin is a pipe or has redirected input (not a terminal).
func readStdin() *stdinInput {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return nil
	}
	// Only read stdin if data is being piped in (named pipe or regular file)
	if (stat.Mode()&os.ModeCharDevice) != 0 || (stat.Mode()&(os.ModeNamedPipe|os.ModeIrregular)) == 0 && stat.Size() == 0 {
		return nil
	}

	data, err := io.ReadAll(os.Stdin)
	if err != nil || len(data) == 0 {
		return nil
	}

	var input stdinInput
	if err := json.Unmarshal(data, &input); err != nil {
		return nil
	}

	return &input
}

// runPre handles the "pre" subcommand — creates a pre-prompt snapshot.
func runPre(args []string) {
	fs := flag.NewFlagSet("pre", flag.ContinueOnError)
	fs.SetOutput(logOutput)
	promptFlag := fs.String("prompt", "", "User prompt text")
	sessionFlag := fs.String("session-id", "", "Claude session ID")
	_ = fs.Parse(args)

	// Read from stdin if available, flags override
	stdin := readStdin()

	prompt := *promptFlag
	sessionID := *sessionFlag
	timestamp := time.Now().UTC().Format(time.RFC3339)

	if stdin != nil {
		if prompt == "" {
			prompt = stdin.Prompt
		}
		if sessionID == "" {
			sessionID = stdin.SessionID
		}
		if stdin.Timestamp != "" {
			timestamp = stdin.Timestamp
		}
	}

	// Skip empty prompts
	if strings.TrimSpace(prompt) == "" {
		return
	}

	// Find project root
	projectRoot, err := FindProjectRoot()
	if err != nil {
		fmt.Fprintf(logOutput, "project root not found: %v\n", err)
		return
	}

	// Load config and credentials
	config, err := LoadConfig(projectRoot)
	if err != nil {
		fmt.Fprintf(logOutput, "config load error: %v\n", err)
		return
	}

	creds, err := LoadCredentials(projectRoot)
	if err != nil {
		fmt.Fprintf(logOutput, "credentials load error: %v\n", err)
		return
	}

	if creds.APIKey == "" || creds.CurrentProjectHash == "" {
		return
	}

	// Check if auto-snapshot is enabled
	if config.AutoSnapshot.Enabled != nil && !*config.AutoSnapshot.Enabled {
		return
	}

	// Check skip patterns
	for _, pattern := range config.AutoSnapshot.SkipPatterns {
		re, err := regexp.Compile("(?i)" + pattern)
		if err != nil {
			continue
		}
		if re.MatchString(prompt) {
			return
		}
	}

	// Scan tracked files
	currentFiles := GetTrackedFiles(projectRoot, config)

	// Load previous snapshot cache
	previousCache := LoadSnapshotCache(projectRoot)
	var previousFiles map[string]FileCacheEntry
	if previousCache != nil {
		previousFiles = previousCache.Files
	}

	// Calculate diff
	changes := CalculateDiff(currentFiles, previousFiles)

	// Send pre-prompt snapshot to server
	snapshotID := CreateSnapshot(config.ServerURL, creds.APIKey, SnapshotRequest{
		ProjectHash:     creds.CurrentProjectHash,
		Message:         "[AUTO-PRE] " + prompt,
		Changes:         changes,
		ClaudeSessionID: sessionID,
	})

	if snapshotID == "" {
		fmt.Fprintln(logOutput, "snapshot creation failed")
		return
	}

	// Save session data for post command
	err = SaveSessionData(projectRoot, &SessionData{
		PreSnapshotID:   snapshotID,
		Prompt:          prompt,
		ClaudeSessionID: sessionID,
		StartedAt:       timestamp,
	})
	if err != nil {
		fmt.Fprintf(logOutput, "session save error: %v\n", err)
	}

	// Update snapshot cache (preserve transcript state)
	var transcriptState *TranscriptState
	if previousCache != nil {
		transcriptState = previousCache.Transcript
	}
	err = SaveSnapshotCache(projectRoot, &SnapshotCache{
		Files:      BuildFilesCache(currentFiles),
		Transcript: transcriptState,
	})
	if err != nil {
		fmt.Fprintf(logOutput, "cache save error: %v\n", err)
	}
}

// runPost handles the "post" subcommand — creates a post-prompt snapshot and records interaction.
func runPost(args []string) {
	fs := flag.NewFlagSet("post", flag.ContinueOnError)
	fs.SetOutput(logOutput)
	sessionFlag := fs.String("session-id", "", "Claude session ID")
	_ = fs.Parse(args)

	// Read from stdin if available
	stdin := readStdin()

	sessionID := *sessionFlag
	timestamp := time.Now().UTC().Format(time.RFC3339)

	if stdin != nil {
		if sessionID == "" {
			sessionID = stdin.SessionID
		}
		if stdin.Timestamp != "" {
			timestamp = stdin.Timestamp
		}
	}

	// Find project root
	projectRoot, err := FindProjectRoot()
	if err != nil {
		fmt.Fprintf(logOutput, "project root not found: %v\n", err)
		return
	}

	// Load session data from pre-prompt hook
	sessionData, err := LoadSessionData(projectRoot)
	if err != nil {
		// No session data — pre-prompt snapshot wasn't created
		return
	}

	// Load config and credentials
	config, err := LoadConfig(projectRoot)
	if err != nil {
		fmt.Fprintf(logOutput, "config load error: %v\n", err)
		return
	}

	creds, err := LoadCredentials(projectRoot)
	if err != nil {
		fmt.Fprintf(logOutput, "credentials load error: %v\n", err)
		return
	}

	if creds.APIKey == "" || creds.CurrentProjectHash == "" {
		return
	}

	// Use session ID from session data if not provided
	if sessionID == "" {
		sessionID = sessionData.ClaudeSessionID
	}

	// Scan tracked files
	currentFiles := GetTrackedFiles(projectRoot, config)

	// Load previous snapshot cache
	previousCache := LoadSnapshotCache(projectRoot)
	var previousFiles map[string]FileCacheEntry
	if previousCache != nil {
		previousFiles = previousCache.Files
	}

	// Calculate diff (changes made by AI)
	changes := CalculateDiff(currentFiles, previousFiles)

	// Check only_on_changes setting
	if len(changes) == 0 && config.AutoSnapshot.OnlyOnChanges {
		return
	}

	// Send post-prompt interaction to server
	snapshotID := RecordInteraction(config.ServerURL, creds.APIKey, InteractionRequest{
		ProjectHash:      creds.CurrentProjectHash,
		Message:          "[AUTO-POST] " + sessionData.Prompt,
		Changes:          changes,
		ParentSnapshotID: sessionData.PreSnapshotID,
		ClaudeSessionID:  sessionID,
		StartedAt:        sessionData.StartedAt,
		EndedAt:          timestamp,
	})

	if snapshotID == "" {
		fmt.Fprintln(logOutput, "interaction recording failed")
		return
	}

	// Update snapshot cache (preserve transcript state)
	var transcriptState *TranscriptState
	if previousCache != nil {
		transcriptState = previousCache.Transcript
	}
	err = SaveSnapshotCache(projectRoot, &SnapshotCache{
		Files:      BuildFilesCache(currentFiles),
		Transcript: transcriptState,
	})
	if err != nil {
		fmt.Fprintf(logOutput, "cache save error: %v\n", err)
	}

	// Clean up session file
	DeleteSessionData(projectRoot)
}
