package commits

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"

	"github.com/sadx/github-grid-editor/internal/grid"
)

// LevelCommitCounts maps intensity level (0-4) to number of commits to generate.
var LevelCommitCounts = [5]int{0, 1, 5, 10, 20}

// ProgressFunc is called after each date is processed.
// current is the number of dates processed, total is the total number.
type ProgressFunc func(current, total int)

// Generate creates dummy commits in repoPath for all user-painted cells in g.
// If repoPath does not exist, it will be created and initialized as a git repo.
// progressFn is called after each date's commits are written (may be nil).
func Generate(repoPath string, g *grid.Grid, progressFn ProgressFunc) error {
	painted := g.PaintedCells()
	if len(painted) == 0 {
		return fmt.Errorf("no painted cells to generate commits for")
	}

	// Sort by date ascending (PaintedCells already returns in col-major order,
	// but sort explicitly for safety)
	sort.Slice(painted, func(i, j int) bool {
		return painted[i].Date.Before(painted[j].Date)
	})

	// Initialize repo if needed
	if err := ensureRepo(repoPath); err != nil {
		return fmt.Errorf("initializing repo: %w", err)
	}

	total := len(painted)
	for i, cell := range painted {
		count := LevelCommitCounts[cell.PaintLevel]
		if cell.CommitCount > 0 {
			count = cell.CommitCount
		}
		if count == 0 {
			// Level 0 paint means "clear" — skip
			if progressFn != nil {
				progressFn(i+1, total)
			}
			continue
		}

		dateStr := cell.Date.Format("2006-01-02T12:00:00+00:00")

		for n := 0; n < count; n++ {
			if err := makeCommit(repoPath, dateStr); err != nil {
				return fmt.Errorf("commit for %s: %w", cell.Date.Format("2006-01-02"), err)
			}
		}

		if progressFn != nil {
			progressFn(i+1, total)
		}
	}

	return nil
}

// ensureRepo creates and git-inits repoPath if it doesn't already exist.
func ensureRepo(repoPath string) error {
	if err := os.MkdirAll(repoPath, 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	// Check if already a git repo
	gitDir := filepath.Join(repoPath, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		cmd := exec.Command("git", "init")
		cmd.Dir = repoPath
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git init: %s: %w", out, err)
		}

		// Set a dummy user config so commits don't fail on unconfigured systems
		for _, cfg := range [][]string{
			{"git", "config", "user.email", "grid-editor@example.com"},
			{"git", "config", "user.name", "GitHub Grid Editor"},
		} {
			c := exec.Command(cfg[0], cfg[1:]...)
			c.Dir = repoPath
			if out, err := c.CombinedOutput(); err != nil {
				return fmt.Errorf("git config: %s: %w", out, err)
			}
		}
	}

	return nil
}

// makeCommit creates a single empty commit with the given ISO date.
func makeCommit(repoPath, dateStr string) error {
	cmd := exec.Command(
		"git", "commit",
		"--allow-empty",
		"-m", "contribution",
	)
	cmd.Dir = repoPath
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("GIT_AUTHOR_DATE=%s", dateStr),
		fmt.Sprintf("GIT_COMMITTER_DATE=%s", dateStr),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w", out, err)
	}
	return nil
}
