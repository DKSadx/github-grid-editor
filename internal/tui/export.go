package tui

import (
	"fmt"
	"strings"

	"github.com/sadx/github-grid-editor/internal/grid"
)

// buildExportCommand assembles a github-grid-editor CLI command that reproduces
// the user's edits as delta commits. Only cells with CommitCount > 0 and a
// positive delta (CommitCount - FetchedCount) are included in --set-cells.
// Untouched cells (CommitCount == 0) are omitted — their FetchedCount baseline
// is restored by --user re-fetching when the command is run.
// This assumption only holds when --user is included in the exported command
// (i.e. when the session was started with a username). On a blank canvas with
// no username, untouched cells are simply absent from the generated repo.
// Returns "" if there are no edits with a positive delta.
func buildExportCommand(m Model) string {
	var specs []string
	for col := 0; col < m.g.NumCols; col++ {
		for row := 0; row < grid.Rows; row++ {
			c := m.g.CellAt(row, col)
			if c == nil || c.CommitCount == 0 {
				continue
			}
			delta := c.CommitCount - c.FetchedCount
			if delta <= 0 {
				continue
			}
			idx := col*grid.Rows + row
			specs = append(specs, fmt.Sprintf("%d:%d", idx, delta))
		}
	}
	if len(specs) == 0 {
		return ""
	}

	var parts []string
	parts = append(parts, "github-grid-editor")
	if m.username != "" {
		parts = append(parts, "--user", m.username)
	}
	if m.year != 0 {
		parts = append(parts, "--year", fmt.Sprintf("%d", m.year))
	}
	if m.gitName != "" {
		parts = append(parts, "--git-name", quoteArg(m.gitName))
	}
	if m.gitEmail != "" {
		parts = append(parts, "--git-email", quoteArg(m.gitEmail))
	}
	parts = append(parts, "--set-cells", strings.Join(specs, ","))
	parts = append(parts, "--generate")
	return strings.Join(parts, " ")
}

// quoteArg wraps s in double quotes if it contains whitespace.
func quoteArg(s string) string {
	if strings.ContainsAny(s, " \t") {
		return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	return s
}
