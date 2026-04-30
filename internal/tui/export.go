package tui

import (
	"fmt"
	"strings"

	"github.com/DKSadx/github-grid-editor/internal/grid"
)

const setCellsMaxLineLen = 80

// buildExportCommand assembles a github-grid-editor CLI command that reproduces
// the user's edits. Each flag is on its own line separated by " \" for
// shell readability. The --set-cells value is chunked to keep lines ≤ 80 chars.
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

	var lines []string
	lines = append(lines, "github-grid-editor")
	if m.username != "" {
		lines = append(lines, "  --user "+m.username)
	}
	if m.repoPath != "" {
		lines = append(lines, "  --path "+quoteArg(m.repoPath))
	}
	if m.year != 0 {
		lines = append(lines, fmt.Sprintf("  --year %d", m.year))
	}
	if m.gitName != "" {
		lines = append(lines, "  --git-name "+quoteArg(m.gitName))
	}
	if m.gitEmail != "" {
		lines = append(lines, "  --git-email "+quoteArg(m.gitEmail))
	}
	lines = append(lines, buildSetCellsArg(specs))

	return strings.Join(lines, " \\\n")
}

// buildSetCellsArg builds the --set-cells flag with its value wrapped in single
// quotes. When the value exceeds setCellsMaxLineLen chars, it is split across
// multiple lines using a quoted newline so the shell keeps the whole value as
// one argument. Continuation lines are indented 4 spaces.
func buildSetCellsArg(specs []string) string {
	const firstPrefix = "  --set-cells '"
	const contPrefix = "    "

	all := strings.Join(specs, ",")
	if len(firstPrefix)+len(all)+1 <= setCellsMaxLineLen { // +1 for closing '
		return firstPrefix + all + "'"
	}

	var b strings.Builder
	prefix := firstPrefix
	current := prefix

	for i, spec := range specs {
		isLast := i == len(specs)-1
		entry := spec
		if !isLast {
			entry += ","
		}
		if current == prefix {
			current += entry
		} else if len(current)+len(entry) <= setCellsMaxLineLen {
			current += entry
		} else {
			b.WriteString(current + "\n")
			prefix = contPrefix
			current = prefix + entry
		}
	}
	b.WriteString(current + "'")
	return b.String()
}

// quoteArg wraps s in double quotes if it contains whitespace.
func quoteArg(s string) string {
	if strings.ContainsAny(s, " \t") {
		return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	return s
}
