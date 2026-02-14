package diff

import "strings"

// Result holds line-level diff statistics.
type Result struct {
	LinesAdded   int
	LinesRemoved int
}

// maxLinesForLCS is the threshold above which we use a faster approximation.
const maxLinesForLCS = 5000

// Compute calculates the diff between old and new content.
func Compute(oldContent, newContent string) Result {
	oldLines := splitLines(oldContent)
	newLines := splitLines(newContent)

	if len(oldLines) > maxLinesForLCS || len(newLines) > maxLinesForLCS {
		return approximateDiff(oldLines, newLines)
	}

	return lcsDiff(oldLines, newLines)
}

// CountLines returns the number of lines in content.
func CountLines(content string) int {
	if content == "" {
		return 0
	}
	return len(splitLines(content))
}

// splitLines splits content into lines, handling empty content.
func splitLines(content string) []string {
	if content == "" {
		return nil
	}
	lines := strings.Split(content, "\n")
	// Remove trailing empty line from final newline
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// lcsDiff computes an exact line diff using LCS dynamic programming.
// O(n*m) time and space.
func lcsDiff(oldLines, newLines []string) Result {
	n := len(oldLines)
	m := len(newLines)

	// Build LCS table
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}

	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			if oldLines[i-1] == newLines[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else if dp[i-1][j] >= dp[i][j-1] {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = dp[i][j-1]
			}
		}
	}

	lcsLen := dp[n][m]

	return Result{
		LinesAdded:   m - lcsLen,
		LinesRemoved: n - lcsLen,
	}
}

// approximateDiff uses set-based comparison for large files.
// Counts lines in old not in new (removed) and lines in new not in old (added).
func approximateDiff(oldLines, newLines []string) Result {
	oldCounts := lineCounts(oldLines)
	newCounts := lineCounts(newLines)

	var added, removed int
	for line, count := range oldCounts {
		nc := newCounts[line]
		if count > nc {
			removed += count - nc
		}
	}
	for line, count := range newCounts {
		oc := oldCounts[line]
		if count > oc {
			added += count - oc
		}
	}

	return Result{
		LinesAdded:   added,
		LinesRemoved: removed,
	}
}

func lineCounts(lines []string) map[string]int {
	counts := make(map[string]int, len(lines))
	for _, line := range lines {
		counts[line]++
	}
	return counts
}
