package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// AppBgColor is the overall application background color.
var AppBgColor = lipgloss.Color("#1e2130")

// appStyle wraps the entire UI with the app background color.
var appStyle = lipgloss.NewStyle().Background(AppBgColor)

// GitHub dark-theme contribution green shades (level 0-4).
var LevelColors = [5]lipgloss.Color{
	lipgloss.Color("#2e3a4e"), // 0 - no contributions
	lipgloss.Color("#1a6b40"), // 1 - low
	lipgloss.Color("#22a44a"), // 2 - medium-low
	lipgloss.Color("#3eca5a"), // 3 - medium-high
	lipgloss.Color("#56f070"), // 4 - high
}

// CursorBorderColor is the cursor highlight color.
var CursorBorderColor = lipgloss.Color("#f78166")

// cellChar is a lower-half block: looks like a small square in most terminal fonts.
// It renders as 1 visual column wide. With the 1-space gap, cellStride=2.
const cellChar = "▄"
const cursorCellChar = "▄"

// cellStyle returns the style for a base (unmodified) cell.
func cellStyle(level int) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(LevelColors[level])
}

// cellStylePainted returns the style for a user-painted cell.
func cellStylePainted(level int) lipgloss.Style {
	fg := LevelColors[level]
	if level == 0 {
		fg = lipgloss.Color("#5a6a80")
	}
	return lipgloss.NewStyle().Foreground(fg)
}

// cellStyleCursor returns the style for the keyboard cursor position.
func cellStyleCursor(level int) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(CursorBorderColor)
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#cdd9e5"))

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#96a8b8")).
			Width(4)

	monthLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#96a8b8"))

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#57ab5a"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#f47067"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8090a8"))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5a6a80"))

	keyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#cdd9e5")).
			Bold(true)

	keyDescStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8090a8"))

	popupStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#f78166")).
			Padding(1, 3).
			Background(AppBgColor)

	popupTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#cdd9e5"))

	popupInputStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#56f070")).
				Bold(true)

	popupHintStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#8090a8"))
)

// renderPopup renders the "set commit count" popup for the given date.
// input is the digits typed so far (may be empty).
func renderPopup(date, input string) string {
	cursor := popupInputStyle.Render("█")
	inputDisplay := popupInputStyle.Render(input) + cursor

	title := popupTitleStyle.Render("Set commit count")
	subtitle := popupHintStyle.Render(date)
	field := fmt.Sprintf("Commits: %s", inputDisplay)
	hint := popupHintStyle.Render("enter  confirm  •  esc  cancel")

	body := fmt.Sprintf("%s\n%s\n\n%s\n\n%s", title, subtitle, field, hint)
	return popupStyle.Render(body)
}
