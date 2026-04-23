package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbletea"
)

// helpText returns a formatted multi-line help and legend block.
func helpText() string {
	bindings := []struct{ key, desc string }{
		{"+ / -", "inc/dec commit count"},
		{"s", "set exact commit count"},
		{"r", "random commits (1-50)"},
		{"R", "randomize all cells (1-50)"},
		{"X", "exclude days (popup)"},
		{"c", "clear all"},
		{"g", "generate commits"},
		{"e", "export command"},
		{"P", "push to GitHub"},
		{"I", "set git identity"},
		{"y", "change year"},
		{"↑↓←→  hjkl", "navigate"},
		{"q", "quit"},
	}

	var sb strings.Builder

	const keyWidth = 12
	for _, b := range bindings {
		key := keyStyle.Render(fmt.Sprintf("%*s", keyWidth, b.key))
		desc := keyDescStyle.Render("  " + b.desc)
		sb.WriteString(key + desc + "\n")
	}

	return sb.String()
}

// isQuitKey returns true if the key message should quit the app.
func isQuitKey(msg tea.KeyMsg) bool {
	return msg.String() == "q" || msg.String() == "ctrl+c"
}
