package tui

import (
	"fmt"
	"strings"
	"time"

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
	return lipgloss.NewStyle().Foreground(LevelColors[level]).Background(AppBgColor)
}

// cellStylePainted returns the style for a user-painted cell.
func cellStylePainted(level int) lipgloss.Style {
	fg := LevelColors[level]
	if level == 0 {
		fg = lipgloss.Color("#5a6a80")
	}
	return lipgloss.NewStyle().Foreground(fg).Background(AppBgColor)
}

// cellStyleCursor returns the style for the keyboard cursor position.
func cellStyleCursor(level int) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(CursorBorderColor).Background(AppBgColor)
}

// excludedLabelStyle is the day label style for excluded (non-editable) rows.
var excludedLabelStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#3d4a5c")).
	Background(AppBgColor).
	Width(4)

// Dimmed level colors for excluded cells — same hue as LevelColors but darker.
var excludedLevelColors = [5]lipgloss.Color{
	lipgloss.Color("#1e2a38"), // 0
	lipgloss.Color("#0f3d25"), // 1
	lipgloss.Color("#134d2b"), // 2
	lipgloss.Color("#1a6535"), // 3
	lipgloss.Color("#1f7a3d"), // 4
}

// cellStyleExcluded returns a dimmed style for excluded cells that still conveys level.
func cellStyleExcluded(level int) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(excludedLevelColors[level]).Background(AppBgColor)
}

// cellStyleExcludedCursor is the cursor style when the cursor is on an excluded cell.
var cellStyleExcludedCursor = lipgloss.NewStyle().Foreground(lipgloss.Color("#5a6a80")).Background(AppBgColor)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#cdd9e5")).
			Background(AppBgColor)

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#96a8b8")).
			Background(AppBgColor).
			Width(4)

	monthLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#96a8b8")).
			Background(AppBgColor)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#57ab5a")).
			Background(AppBgColor)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#f47067")).
			Background(AppBgColor)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8090a8")).
			Background(AppBgColor)

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5a6a80")).
			Background(AppBgColor)

	keyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#cdd9e5")).
			Bold(true).
			Background(AppBgColor)

	keyDescStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8090a8")).
			Background(AppBgColor)

	popupStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#f78166")).
			Padding(1, 3).
			Background(AppBgColor)

	popupTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#cdd9e5")).
				Background(AppBgColor)

	popupInputStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#56f070")).
				Bold(true).
				Background(AppBgColor)

	popupHintStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#8090a8")).
				Background(AppBgColor)
)

var dayPopupDayNames = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
var dayPopupMonthNames = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

var popupCursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#f78166")).Background(AppBgColor)
var popupSectionStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#cdd9e5")).Bold(true).Background(AppBgColor)

// bgSpaceStyle is a single space with the app background — used to fill gaps between grid cells.
var bgSpaceStyle = lipgloss.NewStyle().Background(AppBgColor)

// BgSpace is a pre-rendered single background-colored space.
var BgSpace = bgSpaceStyle.Render(" ")

// BgSpaces returns n background-colored spaces.
func BgSpaces(n int) string {
	return bgSpaceStyle.Render(strings.Repeat(" ", n))
}

func renderCheckItem(name string, checked bool, active bool) string {
	var check string
	if checked {
		check = popupInputStyle.Render("[x]")
	} else {
		check = popupHintStyle.Render("[ ]")
	}
	if active {
		return popupCursorStyle.Render(fmt.Sprintf("> %s %s", check, name))
	}
	return fmt.Sprintf("  %s %s", check, name)
}

// renderDayPopup renders the exclude-days/months checklist popup.
// Cursor 0-6 = days, 7-18 = months.
func renderDayPopup(excludedDays [7]bool, excludedMonths [12]bool, cursor int) string {
	title := popupTitleStyle.Render("Exclude Days & Months")
	hint := popupHintStyle.Render("space  toggle  •  ↑↓ / jk  navigate  •  enter / esc  close")

	var sb strings.Builder

	sb.WriteString(popupSectionStyle.Render("Days") + "\n")
	for i, name := range dayPopupDayNames {
		sb.WriteString(renderCheckItem(name, excludedDays[i], cursor == i) + "\n")
	}

	sb.WriteString("\n")
	sb.WriteString(popupSectionStyle.Render("Months") + "\n")
	for i, name := range dayPopupMonthNames {
		sb.WriteString(renderCheckItem(name, excludedMonths[i], cursor == 7+i) + "\n")
	}

	body := fmt.Sprintf("%s\n\n%s\n%s", title, sb.String(), hint)
	return popupStyle.Render(body)
}

// renderPushPopup renders the modal that asks for a GitHub remote URL.
func renderPushPopup(input string) string {
	cursor := popupInputStyle.Render("█")
	inputDisplay := popupInputStyle.Render(input) + cursor

	title := popupTitleStyle.Render("Push to GitHub")
	subtitle := popupHintStyle.Render("No remote origin set — enter the repo URL:")
	field := fmt.Sprintf("URL: %s", inputDisplay)
	hint := popupHintStyle.Render("enter  confirm  •  esc  cancel")

	body := fmt.Sprintf("%s\n%s\n\n%s\n\n%s", title, subtitle, field, hint)
	return popupStyle.Render(body)
}

// renderIdentityPopup renders the modal for setting git user name and email.
// field 0 = name active, field 1 = email active.
func renderIdentityPopup(nameInput, emailInput string, field int) string {
	cursor := popupInputStyle.Render("█")

	var nameDisplay, emailDisplay string
	if field == 0 {
		nameDisplay = popupInputStyle.Render(nameInput) + cursor
		emailDisplay = popupHintStyle.Render(emailInput)
	} else {
		nameDisplay = popupHintStyle.Render(nameInput)
		emailDisplay = popupInputStyle.Render(emailInput) + cursor
	}

	title := popupTitleStyle.Render("Set Git Identity")
	nameLabel := fmt.Sprintf("Name:   %s", nameDisplay)
	emailLabel := fmt.Sprintf("Email:  %s", emailDisplay)
	hint := popupHintStyle.Render("tab / ↑↓  switch field  •  enter  confirm  •  esc  cancel")

	body := fmt.Sprintf("%s\n\n%s\n%s\n\n%s", title, nameLabel, emailLabel, hint)
	return popupStyle.Render(body)
}

// renderYearPopup renders the year selection modal.
func renderYearPopup(input string) string {
	cursor := popupInputStyle.Render("█")
	inputDisplay := popupInputStyle.Render(input) + cursor

	title := popupTitleStyle.Render("Change year")
	field := fmt.Sprintf("Year: %s", inputDisplay)
	hint := popupHintStyle.Render(fmt.Sprintf("2005–%d  •  enter  confirm  •  esc  cancel", time.Now().Year()))

	body := fmt.Sprintf("%s\n\n%s\n\n%s", title, field, hint)
	return popupStyle.Render(body)
}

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

// renderExportView renders the full-screen export view (not a popup).
// copiedHint swaps the "c copy to clipboard" hint for "copied!".
func renderExportView(cmd string, copiedHint bool) string {
	var b strings.Builder

	b.WriteString(popupTitleStyle.Render("Export command"))
	b.WriteString("\n\n")

	if cmd == "" {
		b.WriteString(popupHintStyle.Render("No edits to export"))
	} else {
		b.WriteString(popupInputStyle.Render(cmd))
	}

	b.WriteString("\n\n")

	if copiedHint {
		b.WriteString(statusStyle.Render("copied!"))
	} else {
		b.WriteString(keyStyle.Render("c") + "    " + keyDescStyle.Render("copy to clipboard"))
	}
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("esc") + "  " + keyDescStyle.Render("close"))

	return appStyle.Render(b.String())
}
