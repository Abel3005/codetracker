package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// SnapshotRequest is the payload for POST /api/snapshots
type SnapshotRequest struct {
	ProjectHash    string   `json:"project_hash"`
	Message        string   `json:"message"`
	Changes        []Change `json:"changes"`
	ClaudeSessionID string  `json:"claude_session_id,omitempty"`
}

// SnapshotResponse is the response from POST /api/snapshots
type SnapshotResponse struct {
	SnapshotID string `json:"snapshot_id"`
}

// InteractionRequest is the payload for POST /api/interactions
type InteractionRequest struct {
	ProjectHash      string   `json:"project_hash"`
	Message          string   `json:"message"`
	Changes          []Change `json:"changes"`
	ParentSnapshotID string   `json:"parent_snapshot_id,omitempty"`
	ClaudeSessionID  string   `json:"claude_session_id,omitempty"`
	StartedAt        string   `json:"started_at,omitempty"`
	EndedAt          string   `json:"ended_at,omitempty"`
}

// InteractionResponse is the response from POST /api/interactions
type InteractionResponse struct {
	SnapshotID string `json:"snapshot_id"`
}

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// CreateSnapshot sends a pre-prompt snapshot to POST /api/snapshots.
// Returns snapshot ID on success, empty string on failure.
func CreateSnapshot(serverURL, apiKey string, req SnapshotRequest) string {
	body, err := json.Marshal(req)
	if err != nil {
		return ""
	}

	httpReq, err := http.NewRequest("POST", serverURL+"/api/snapshots", bytes.NewReader(body))
	if err != nil {
		return ""
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-API-Key", apiKey)

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ""
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}

	var result SnapshotResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return ""
	}

	return result.SnapshotID
}

// RecordInteraction sends a post-prompt interaction to POST /api/interactions.
// Returns snapshot ID on success, empty string on failure.
func RecordInteraction(serverURL, apiKey string, req InteractionRequest) string {
	body, err := json.Marshal(req)
	if err != nil {
		fmt.Fprintf(logOutput, "marshal error: %v\n", err)
		return ""
	}

	httpReq, err := http.NewRequest("POST", serverURL+"/api/interactions", bytes.NewReader(body))
	if err != nil {
		fmt.Fprintf(logOutput, "request error: %v\n", err)
		return ""
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-API-Key", apiKey)

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		fmt.Fprintf(logOutput, "http error: %v\n", err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fmt.Fprintf(logOutput, "server returned status %d\n", resp.StatusCode)
		return ""
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}

	var result InteractionResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return ""
	}

	return result.SnapshotID
}
