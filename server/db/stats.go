package db

import (
	"fmt"

	"github.com/codetracker/server/models"
)

// GetUserStats returns aggregated statistics for a user across all projects.
func GetUserStats(db DBTX, userID string) (*models.UserStats, error) {
	// Per-project stats
	rows, err := db.Query(
		`SELECT
			p.id, p.project_hash, p.name,
			COUNT(DISTINCT s.id) AS snapshots,
			COUNT(DISTINCT CASE WHEN s.interaction_type = 'post' THEN s.id END) AS interactions,
			COALESCE(SUM(sc.lines_added), 0) AS lines_added,
			COALESCE(SUM(sc.lines_removed), 0) AS lines_removed,
			COUNT(DISTINCT sc.file_path) AS files_changed
		 FROM projects p
		 LEFT JOIN snapshots s ON s.project_id = p.id
		 LEFT JOIN snapshot_changes sc ON sc.snapshot_id = s.id
		 WHERE p.user_id = $1
		 GROUP BY p.id, p.project_hash, p.name
		 ORDER BY p.created_at`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query project stats: %w", err)
	}
	defer rows.Close()

	stats := &models.UserStats{}
	for rows.Next() {
		var ps models.ProjectStats
		if err := rows.Scan(&ps.ProjectID, &ps.ProjectHash, &ps.Name,
			&ps.Snapshots, &ps.Interactions,
			&ps.LinesAdded, &ps.LinesRemoved, &ps.FilesChanged); err != nil {
			return nil, fmt.Errorf("scan project stats: %w", err)
		}
		stats.TotalSnapshots += ps.Snapshots
		stats.TotalInteractions += ps.Interactions
		stats.TotalLinesAdded += ps.LinesAdded
		stats.TotalLinesRemoved += ps.LinesRemoved
		stats.TotalFilesChanged += ps.FilesChanged
		stats.Projects = append(stats.Projects, ps)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return stats, nil
}
