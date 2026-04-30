package tui

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/DKSadx/github-grid-editor/internal/commits"
	"github.com/DKSadx/github-grid-editor/internal/grid"
	"github.com/DKSadx/github-grid-editor/internal/scraper"
)

const (
	labelWidth = 4 // "Mon " = 3 chars + 1 space
	cellStride = 2 // ▄ (1 col) + 1 space gap
)

// Messages
type commitsDoneMsg struct{ err error }
type pushDoneMsg struct{ err error }
type contributionsFetchedMsg struct {
	g   *grid.Grid
	err error
}

// progressUpdate is sent through the progress channel from the commit goroutine.
type progressUpdate struct {
	current int
	total   int
	err     error
	done    bool
}

// commitsProgressMsg carries a progress snapshot and the channel to read the next update from.
type commitsProgressMsg struct {
	current int
	total   int
	ch      <-chan progressUpdate
}

// Model is the bubbletea model.
type Model struct {
	g          *grid.Grid
	cursorRow  int
	cursorCol  int
	repoPath   string
	username   string
	gitName    string
	gitEmail   string
	generating bool
	genCurrent int
	genTotal   int
	status     string
	statusErr  bool
	width      int
	height     int
	// commit-count popup state
	popupOpen  bool
	popupInput string
	// day-exclusion popup state
	dayPopupOpen   bool
	dayPopupCursor int
	// push popup state (asks for remote URL when none is set)
	pushPopupOpen bool
	pushInput     string
	pushing       bool
	committed     bool
	// year popup state
	year          int
	yearPopupOpen bool
	yearInput     string
	fetchingYear  bool
	// identity popup state (set git user name / email)
	identityPopupOpen  bool
	identityField      int // 0 = name, 1 = email
	identityNameInput  string
	identityEmailInput string
	// noHelp suppresses the keybinding help bar (used for --show-final-dashboard)
	noHelp bool
	// cancelCh is closed to signal the commit goroutine to stop.
	cancelCh   chan struct{}
	escPending bool // true after first esc press during generation (waiting for second)
	// export view state
	exportViewOpen bool
	copiedHint     bool
	exportCmd      string
}

// NewModel creates a new TUI model.
func NewModel(g *grid.Grid, repoPath, username, gitName, gitEmail string, year int) Model {
	return Model{
		g:         g,
		cursorRow: 0,
		cursorCol: g.NumCols - 1, // start at most recent week
		repoPath:  repoPath,
		username:  username,
		gitName:   gitName,
		gitEmail:  gitEmail,
		year:      year,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.EnableBracketedPaste
}

// Committed reports whether commits were successfully generated during this session.
func (m Model) Committed() bool { return m.committed }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		// Year popup: route all keys to it.
		if m.yearPopupOpen {
			switch msg.String() {
			case "esc":
				m.yearPopupOpen = false
				m.yearInput = ""
			case "enter":
				y, err := strconv.Atoi(m.yearInput)
				currentYear := time.Now().Year()
				if err != nil || y < 2005 || y > currentYear {
					m.status = fmt.Sprintf("Invalid year — enter a year between 2005 and %d", currentYear)
					m.statusErr = true
					m.yearPopupOpen = false
					m.yearInput = ""
				} else {
					m.year = y
					m.yearPopupOpen = false
					m.yearInput = ""
					if m.username != "" {
						m.fetchingYear = true
						m.status = fmt.Sprintf("Fetching contributions for %d…", y)
						m.statusErr = false
						return m, m.fetchContributionsCmd(y)
					}
					m.g = grid.NewBlankGridForYear(y)
					m.cursorCol = m.g.NumCols - 1
					m.cursorRow = 0
				}
			case "backspace":
				if len(m.yearInput) > 0 {
					m.yearInput = m.yearInput[:len(m.yearInput)-1]
				}
			default:
				if len(msg.String()) == 1 && msg.String()[0] >= '0' && msg.String()[0] <= '9' && len(m.yearInput) < 4 {
					m.yearInput += msg.String()
				}
			}
			return m, nil
		}

		// Exclude days/months popup: handle before everything else.
		// Cursor 0-6 = days (Sun-Sat), 7-18 = months (Jan-Dec).
		if m.dayPopupOpen {
			const totalItems = grid.Rows + 12
			switch msg.String() {
			case "esc", "enter", "X":
				m.dayPopupOpen = false
			case "up", "k":
				if m.dayPopupCursor > 0 {
					m.dayPopupCursor--
				}
			case "down", "j":
				if m.dayPopupCursor < totalItems-1 {
					m.dayPopupCursor++
				}
			case " ":
				if m.dayPopupCursor < grid.Rows {
					m.g.ExcludedDays[m.dayPopupCursor] = !m.g.ExcludedDays[m.dayPopupCursor]
				} else {
					m.g.ExcludedMonths[m.dayPopupCursor-grid.Rows] = !m.g.ExcludedMonths[m.dayPopupCursor-grid.Rows]
				}
			}
			return m, nil
		}

		// When push-URL popup is open, route all keys to it.
		if m.pushPopupOpen {
			switch msg.String() {
			case "esc":
				m.pushPopupOpen = false
				m.pushInput = ""
			case "enter":
				url := strings.TrimSpace(m.pushInput)
				if url == "" {
					m.status = "No URL entered"
					m.statusErr = true
					m.pushPopupOpen = false
				} else if err := commits.SetRemoteURL(m.repoPath, url); err != nil {
					m.status = fmt.Sprintf("Error: %v", err)
					m.statusErr = true
					m.pushPopupOpen = false
				} else {
					m.pushPopupOpen = false
					m.pushing = true
					m.status = "Pushing to GitHub..."
					m.statusErr = false
					return m, m.pushCmd()
				}
			case "backspace":
				if len(m.pushInput) > 0 {
					m.pushInput = m.pushInput[:len(m.pushInput)-1]
				}
			default:
				if msg.Paste {
					m.pushInput += string(msg.Runes)
				} else if len(msg.String()) == 1 {
					m.pushInput += msg.String()
				}
			}
			return m, nil
		}

		// When identity popup is open, route all keys to it.
		if m.identityPopupOpen {
			switch msg.String() {
			case "esc":
				m.identityPopupOpen = false
			case "tab", "down", "up":
				m.identityField = 1 - m.identityField
			case "enter":
				if m.identityField == 0 {
					m.identityField = 1
				} else {
					m.gitName = strings.TrimSpace(m.identityNameInput)
					m.gitEmail = strings.TrimSpace(m.identityEmailInput)
					m.identityPopupOpen = false
				}
			case "backspace":
				if m.identityField == 0 {
					if len(m.identityNameInput) > 0 {
						m.identityNameInput = m.identityNameInput[:len(m.identityNameInput)-1]
					}
				} else {
					if len(m.identityEmailInput) > 0 {
						m.identityEmailInput = m.identityEmailInput[:len(m.identityEmailInput)-1]
					}
				}
			default:
				var text string
				if msg.Paste {
					text = string(msg.Runes)
				} else if len(msg.String()) == 1 {
					text = msg.String()
				}
				if text != "" {
					if m.identityField == 0 {
						m.identityNameInput += text
					} else {
						m.identityEmailInput += text
					}
				}
			}
			return m, nil
		}

		// Export view: c copies, esc closes.
		if m.exportViewOpen {
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "esc":
				m.exportViewOpen = false
				m.exportCmd = ""
				m.copiedHint = false
			case "c":
				if m.exportCmd != "" {
					clipboard.WriteAll(m.exportCmd) //nolint:errcheck
					m.copiedHint = true
				} else {
					m.copiedHint = false
				}
			default:
				m.copiedHint = false
			}
			return m, nil
		}

		// When commit-count popup is open, route all keys to popup handling.
		if m.popupOpen {
			switch msg.String() {
			case "esc":
				m.popupOpen = false
				m.popupInput = ""
			case "enter":
				if n, err := strconv.Atoi(m.popupInput); err == nil && n >= 0 {
					if c := m.g.CellAt(m.cursorRow, m.cursorCol); c != nil {
						c.CommitCount = n
					}
				}
				m.popupOpen = false
				m.popupInput = ""
			case "backspace":
				if len(m.popupInput) > 0 {
					m.popupInput = m.popupInput[:len(m.popupInput)-1]
				}
			default:
				// Accept digit characters only.
				if msg.Paste {
					for _, ch := range msg.Runes {
						if ch >= '0' && ch <= '9' {
							m.popupInput += string(ch)
						}
					}
				} else if len(msg.String()) == 1 && msg.String()[0] >= '0' && msg.String()[0] <= '9' {
					m.popupInput += msg.String()
				}
			}
			return m, nil
		}

		// Esc-esc cancels an in-progress generation.
		if msg.String() == "esc" && m.generating {
			if m.escPending {
				if m.cancelCh != nil {
					close(m.cancelCh)
					m.cancelCh = nil
				}
				m.escPending = false
			} else {
				m.escPending = true
			}
			return m, nil
		}
		// Any other key resets the pending-esc state.
		if m.generating {
			m.escPending = false
		}

		if isQuitKey(msg) {
			return m, tea.Quit
		}
		switch msg.String() {
		case "up", "k":
			if m.cursorRow > 0 {
				m.cursorRow--
			}
		case "down", "j":
			if m.cursorRow < grid.Rows-1 {
				m.cursorRow++
			}
		case "left", "h":
			if m.cursorCol > 0 {
				m.cursorCol--
			}
		case "right", "l":
			if m.cursorCol < m.g.NumCols-1 {
				m.cursorCol++
			}
		case "+", "=":
			if !m.g.IsCellExcluded(m.cursorRow, m.cursorCol) {
				m.g.IncrementCommitCount(m.cursorRow, m.cursorCol)
			}
		case "-":
			if !m.g.IsCellExcluded(m.cursorRow, m.cursorCol) {
				c := m.g.CellAt(m.cursorRow, m.cursorCol)
				if c != nil && c.CommitCount > 0 {
					m.g.DecrementCommitCount(m.cursorRow, m.cursorCol)
				}
			}
		case "s":
			if !m.g.IsCellExcluded(m.cursorRow, m.cursorCol) {
				if c := m.g.CellAt(m.cursorRow, m.cursorCol); c != nil {
					m.popupOpen = true
					m.popupInput = ""
				}
			}
		case "r":
			if !m.g.IsCellExcluded(m.cursorRow, m.cursorCol) {
				if c := m.g.CellAt(m.cursorRow, m.cursorCol); c != nil {
					c.CommitCount = 1 + rand.Intn(50)
				}
			}
		case "R":
			for row := 0; row < grid.Rows; row++ {
				for col := 0; col < m.g.NumCols; col++ {
					if !m.g.IsCellExcluded(row, col) {
						if c := m.g.CellAt(row, col); c != nil {
							c.CommitCount = 1 + rand.Intn(50)
						}
					}
				}
			}
			m.status = "Randomized all cells"
			m.statusErr = false
		case "X":
			m.dayPopupOpen = true
			m.dayPopupCursor = m.cursorRow
		case "c":
			m.g.ClearAllCommits()
			m.status = "Cleared all"
			m.statusErr = false
		case "g":
			if !m.generating {
				painted := m.g.PaintedCells()
				if len(painted) == 0 {
					m.status = "Nothing to generate — paint some cells first"
					m.statusErr = true
				} else {
					m.cancelCh = make(chan struct{})
					m.generating = true
					m.escPending = false
					m.genCurrent = 0
					m.genTotal = 0
					m.status = ""
					m.statusErr = false
					return m, m.generateCmd()
				}
			}
		case "e":
			m.exportCmd = buildExportCommand(m)
			m.exportViewOpen = true
			m.copiedHint = false
		case "I":
			m.identityPopupOpen = true
			m.identityField = 0
			m.identityNameInput = m.gitName
			m.identityEmailInput = m.gitEmail
		case "y":
			if !m.generating && !m.fetchingYear {
				m.yearPopupOpen = true
				if m.year != 0 {
					m.yearInput = fmt.Sprintf("%d", m.year)
				} else {
					m.yearInput = fmt.Sprintf("%d", time.Now().Year())
				}
			}
		case "P":
			if m.generating || m.pushing {
				m.status = "Wait for current operation to finish"
				m.statusErr = true
			} else if _, err := commits.GetRemoteURL(m.repoPath); err != nil {
				m.pushPopupOpen = true
				m.pushInput = ""
			} else {
				m.pushing = true
				m.status = "Pushing to GitHub..."
				m.statusErr = false
				return m, m.pushCmd()
			}
		}

	case commitsProgressMsg:
		m.genCurrent = msg.current
		m.genTotal = msg.total
		m.status = ""
		return m, listenProgress(msg.ch)

	case commitsDoneMsg:
		m.generating = false
		m.escPending = false
		if msg.err != nil {
			if msg.err.Error() == "generation cancelled" {
				m.status = "cancelled"
				m.statusErr = false
			} else {
				m.status = fmt.Sprintf("Error: %v", msg.err)
				m.statusErr = true
			}
		} else {
			m.committed = true
			m.status = fmt.Sprintf("Done! Commits written to: %s", m.repoPath)
			m.statusErr = false
		}

	case pushDoneMsg:
		m.pushing = false
		if msg.err != nil {
			m.status = fmt.Sprintf("Push failed: %v", msg.err)
			m.statusErr = true
		} else {
			m.status = "Pushed to GitHub successfully!"
			m.statusErr = false
		}

	case contributionsFetchedMsg:
		m.fetchingYear = false
		if msg.err != nil {
			m.status = fmt.Sprintf("Error fetching contributions: %v", msg.err)
			m.statusErr = true
		} else {
			m.g = msg.g
			m.cursorCol = m.g.NumCols - 1
			m.cursorRow = 0
			m.status = fmt.Sprintf("Loaded contributions for %d", m.year)
			m.statusErr = false
		}
	}

	return m, nil
}

func (m Model) generateCmd() tea.Cmd {
	name, email := m.gitName, m.gitEmail
	cancelCh := m.cancelCh
	ch := make(chan progressUpdate, 4)
	go func() {
		err := commits.Generate(m.repoPath, m.g, name, email, func(current, total int) bool {
			select {
			case <-cancelCh:
				return false
			default:
				ch <- progressUpdate{current: current, total: total}
				return true
			}
		})
		ch <- progressUpdate{done: true, err: err}
	}()
	return listenProgress(ch)
}

// listenProgress returns a Cmd that reads the next progress update from ch.
func listenProgress(ch <-chan progressUpdate) tea.Cmd {
	return func() tea.Msg {
		u := <-ch
		if u.done {
			return commitsDoneMsg{err: u.err}
		}
		return commitsProgressMsg{current: u.current, total: u.total, ch: ch}
	}
}

func (m Model) pushCmd() tea.Cmd {
	return func() tea.Msg {
		err := commits.DoPush(m.repoPath)
		return pushDoneMsg{err: err}
	}
}

func (m Model) fetchContributionsCmd(year int) tea.Cmd {
	username := m.username
	return func() tea.Msg {
		counts, err := scraper.FetchContributions(username, year)
		if err != nil {
			return contributionsFetchedMsg{err: err}
		}
		levels := scraper.ComputeLevels(counts)
		g := grid.NewGridFromCellsForYear(levels, counts, year)
		return contributionsFetchedMsg{g: g}
	}
}

var dayLabels = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// RenderGrid renders the contribution grid for g without interactive TUI mode.
// The result can be printed to stdout as a static dashboard preview.
func RenderGrid(g *grid.Grid) string {
	m := NewModel(g, "", "", "", "", 0)
	m.noHelp = true
	return m.View()
}

func (m Model) View() string {
	var sb strings.Builder

	// Title
	title := "GitHub Grid Editor"
	if m.username != "" {
		title += " — " + m.username
	}
	if m.year != 0 {
		title += fmt.Sprintf(" (%d)", m.year)
	}
	sb.WriteString(titleStyle.Render(title))
	sb.WriteString("\n")

	// Month labels row — write labels at the right column offsets.
	// Labels are 3 chars wide but stride is 2, so we build a rune buffer
	// and overlay labels at their column positions (allowed to spill into gaps).
	{
		totalW := m.g.NumCols*cellStride + 3 // +3 so last label never gets clipped
		buf := []rune(strings.Repeat(" ", totalW))
		for col := 0; col < m.g.NumCols; col++ {
			label := m.g.MonthLabel(col)
			if label == "" {
				continue
			}
			pos := col * cellStride
			for i, ch := range []rune(label) {
				if pos+i < totalW {
					buf[pos+i] = ch
				}
			}
		}
		sb.WriteString(BgSpaces(labelWidth))
		sb.WriteString(monthLabelStyle.Render(string(buf)))
		sb.WriteString("\n")
	}

	// Grid rows
	for row := 0; row < grid.Rows; row++ {
		rowExcluded := m.g.IsRowExcluded(row)
		// Day label: explicit "%-3s " format so width is always exactly 4 chars,
		// independent of lipgloss Width() behaviour.
		label := fmt.Sprintf("%-3s ", dayLabels[row])
		if rowExcluded {
			sb.WriteString(excludedLabelStyle.Render(label))
		} else {
			sb.WriteString(labelStyle.Render(label))
		}

		for col := 0; col < m.g.NumCols; col++ {
			c := m.g.CellAt(row, col)
			if c == nil {
				sb.WriteString(BgSpaces(cellStride))
				continue
			}

			excluded := m.g.IsCellExcluded(row, col)
			level := m.g.LevelAt(row, col)
			isCursor := row == m.cursorRow && col == m.cursorCol

			var block string
			if excluded {
				if isCursor {
					block = cellStyleExcludedCursor.Render(cursorCellChar)
				} else {
					block = cellStyleExcluded(level).Render(cellChar)
				}
			} else if isCursor {
				block = cellStyleCursor(level).Render(cursorCellChar)
			} else if c.CommitCount > 0 {
				block = cellStylePainted(level).Render(cellChar)
			} else {
				block = cellStyle(level).Render(cellChar)
			}

			// One space gap. The cell char (▄) renders as 2 visual columns,
			// so total visual stride = 2 + 1 = 3, matching cellStride=3.
			sb.WriteString(block)
			sb.WriteString(BgSpace)
		}
		sb.WriteString("\n")
	}

	// Git identity — right-aligned to grid width, with a blank line gap below the grid
	if !m.noHelp {
		sb.WriteString("\n")
		name := m.gitName
		if name == "" {
			name = "(not set)"
		}
		email := m.gitEmail
		if email == "" {
			email = "(not set)"
		}
		gridWidth := labelWidth + m.g.NumCols*cellStride
		identityText := fmt.Sprintf("git: %s <%s>", name, email)
		identityLine := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#e8c84a")).
			Background(AppBgColor).
			Width(gridWidth).
			Align(lipgloss.Right).
			Render(identityText)
		sb.WriteString(identityLine)
		sb.WriteString("\n")
	}

	// Cursor info line — always show date, level, and commit count for focused cell
	sb.WriteString("\n")
	if c := m.g.CellAt(m.cursorRow, m.cursorCol); c != nil {
		level := m.g.LevelAt(m.cursorRow, m.cursorCol)
		displayCount := c.CommitCount
		if displayCount == 0 {
			displayCount = c.FetchedCount
		}
		info := fmt.Sprintf("%s  level %d  commits: %d",
			c.Date.Format("2006-01-02"), level, displayCount)
		if m.g.IsCellExcluded(m.cursorRow, m.cursorCol) {
			info += "  [excluded]"
		}
		sb.WriteString(statusStyle.Render(info))
		sb.WriteString("\n")
	}

	// Status / help bar
	sb.WriteString("\n")
	if m.generating && m.genTotal > 0 {
		// Progress bar
		const barWidth = 30
		filled := barWidth * m.genCurrent / m.genTotal
		bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
		label := fmt.Sprintf(" %d/%d days", m.genCurrent, m.genTotal)
		var cancelHint string
		if m.escPending {
			cancelHint = dimStyle.Render("  press esc again to cancel")
		} else {
			cancelHint = dimStyle.Render("  (esc esc to cancel)")
		}
		sb.WriteString(statusStyle.Render("Generating... ["+bar+"]"+label) + cancelHint)
		sb.WriteString("\n\n")
	} else if m.generating {
		sb.WriteString(statusStyle.Render("Generating commits...") + dimStyle.Render("  (esc esc to cancel)"))
		sb.WriteString("\n\n")
	} else if m.status == "cancelled" {
		sb.WriteString(statusStyle.Render("Cancelled") + dimStyle.Render("  press g to continue"))
		sb.WriteString("\n\n")
	} else if m.status != "" {
		if m.statusErr {
			sb.WriteString(errorStyle.Render(m.status))
		} else {
			sb.WriteString(statusStyle.Render(m.status))
		}
		sb.WriteString("\n")
	}
	if !m.noHelp {
		sb.WriteString(helpText())
	}

	content := sb.String()

	if m.identityPopupOpen {
		popup := renderIdentityPopup(m.identityNameInput, m.identityEmailInput, m.identityField)
		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(
				m.width, m.height,
				lipgloss.Center, lipgloss.Center,
				popup,
				lipgloss.WithWhitespaceBackground(AppBgColor),
			)
		}
		return popup
	}

	if m.dayPopupOpen {
		popup := renderDayPopup(m.g.ExcludedDays, m.g.ExcludedMonths, m.dayPopupCursor)
		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(
				m.width, m.height,
				lipgloss.Center, lipgloss.Center,
				popup,
				lipgloss.WithWhitespaceBackground(AppBgColor),
			)
		}
		return popup
	}

	if m.popupOpen {
		var date string
		if c := m.g.CellAt(m.cursorRow, m.cursorCol); c != nil {
			date = c.Date.Format("2006-01-02")
		}
		popup := renderPopup(date, m.popupInput)
		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(
				m.width, m.height,
				lipgloss.Center, lipgloss.Center,
				popup,
				lipgloss.WithWhitespaceBackground(AppBgColor),
			)
		}
		return popup
	}

	if m.pushPopupOpen {
		popup := renderPushPopup(m.pushInput)
		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(
				m.width, m.height,
				lipgloss.Center, lipgloss.Center,
				popup,
				lipgloss.WithWhitespaceBackground(AppBgColor),
			)
		}
		return popup
	}

	if m.yearPopupOpen {
		popup := renderYearPopup(m.yearInput)
		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(
				m.width, m.height,
				lipgloss.Center, lipgloss.Center,
				popup,
				lipgloss.WithWhitespaceBackground(AppBgColor),
			)
		}
		return popup
	}

	if m.exportViewOpen {
		content := renderExportView(m.exportCmd, m.copiedHint)
		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(
				m.width, m.height,
				lipgloss.Left, lipgloss.Top,
				content,
				lipgloss.WithWhitespaceBackground(AppBgColor),
			)
		}
		return content
	}

	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(
			m.width, m.height,
			lipgloss.Left, lipgloss.Top,
			content,
			lipgloss.WithWhitespaceBackground(AppBgColor),
		)
	}
	return appStyle.Render(content)
}
