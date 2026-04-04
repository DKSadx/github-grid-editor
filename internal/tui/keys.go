package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/sadx/github-grid-editor/internal/commits"
)

// helpText returns a formatted multi-line help and legend block.
func helpText() string {
	bindings := []struct{ key, desc string }{
		{"space", "cycle level"},
		{"1 – 4", "set level"},
		{"0 / d", "clear cell"},
		{"+ / -", "inc/dec commit count"},
		{"c", "clear all"},
		{"g", "generate commits"},
		{"↑↓←→  hjkl", "navigate"},
		{"q", "quit"},
	}

	var sb strings.Builder

	// Key bindings — two columns: key (right-aligned) | description
	const keyWidth = 12
	for _, b := range bindings {
		key := keyStyle.Render(fmt.Sprintf("%*s", keyWidth, b.key))
		desc := keyDescStyle.Render("  " + b.desc)
		sb.WriteString(key + desc + "\n")
	}

	// Level legend
	sb.WriteString("\n")
	sb.WriteString(keyDescStyle.Render(fmt.Sprintf("%*s  ", keyWidth, "levels")))
	for level := 0; level <= 4; level++ {
		tile := lipgloss.NewStyle().Foreground(LevelColors[level]).Render("▄")
		count := commits.LevelCommitCounts[level]
		var label string
		if count == 0 {
			label = "none"
		} else if count == 1 {
			label = "1 commit"
		} else {
			label = fmt.Sprintf("%d commits", count)
		}
		sb.WriteString(tile + " " + keyDescStyle.Render(label) + "   ")
	}
	sb.WriteString("\n")

	return sb.String()
}

// isQuitKey returns true if the key message should quit the app.
func isQuitKey(msg tea.KeyMsg) bool {
	return msg.String() == "q" || msg.String() == "ctrl+c"
}
