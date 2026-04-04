package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/sadx/github-grid-editor/internal/commits"
	"github.com/sadx/github-grid-editor/internal/grid"
)

const (
	labelWidth = 4 // "Mon " = 3 chars + 1 space
	cellStride = 2 // ▄ (1 col) + 1 space gap
)

// Messages
type commitsDoneMsg struct{ err error }
type commitsProgressMsg struct {
	current int
	total   int
}

// Model is the bubbletea model.
type Model struct {
	g          *grid.Grid
	cursorRow  int
	cursorCol  int
	repoPath   string
	username   string
	generating bool
	genCurrent int
	genTotal   int
	status     string
	statusErr  bool
	width      int
	height     int
}

// NewModel creates a new TUI model.
func NewModel(g *grid.Grid, repoPath, username string) Model {
	return Model{
		g:         g,
		cursorRow: 0,
		cursorCol: g.NumCols - 1, // start at most recent week
		repoPath:  repoPath,
		username:  username,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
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
		case " ":
			m.g.CyclePaint(m.cursorRow, m.cursorCol)
			m.status = ""
		case "1":
			m.g.SetPaint(m.cursorRow, m.cursorCol, 1)
		case "2":
			m.g.SetPaint(m.cursorRow, m.cursorCol, 2)
		case "3":
			m.g.SetPaint(m.cursorRow, m.cursorCol, 3)
		case "4":
			m.g.SetPaint(m.cursorRow, m.cursorCol, 4)
		case "0", "d":
			m.g.SetPaint(m.cursorRow, m.cursorCol, 0)
		case "+", "=":
			m.g.IncrementCommitCount(m.cursorRow, m.cursorCol)
			c := m.g.CellAt(m.cursorRow, m.cursorCol)
			m.status = fmt.Sprintf("Commit count: %d", c.CommitCount)
			m.statusErr = false
		case "-":
			c := m.g.CellAt(m.cursorRow, m.cursorCol)
			if c != nil && c.CommitCount > 0 {
				m.g.DecrementCommitCount(m.cursorRow, m.cursorCol)
				c = m.g.CellAt(m.cursorRow, m.cursorCol)
				if c.CommitCount == 0 {
					m.status = "Cell cleared"
				} else {
					m.status = fmt.Sprintf("Commit count: %d", c.CommitCount)
				}
				m.statusErr = false
			}
		case "c":
			m.g.ClearAllPaint()
			m.status = "Cleared all paint"
			m.statusErr = false
		case "g":
			if !m.generating {
				painted := m.g.PaintedCells()
				if len(painted) == 0 {
					m.status = "Nothing to generate — paint some cells first"
					m.statusErr = true
				} else {
					m.generating = true
					m.genCurrent = 0
					m.genTotal = 0
					m.status = "Generating commits..."
					m.statusErr = false
					return m, m.generateCmd()
				}
			}
		}

	case commitsProgressMsg:
		m.genCurrent = msg.current
		m.genTotal = msg.total
		m.status = fmt.Sprintf("Generating... %d/%d days", msg.current, msg.total)

	case commitsDoneMsg:
		m.generating = false
		if msg.err != nil {
			m.status = fmt.Sprintf("Error: %v", msg.err)
			m.statusErr = true
		} else {
			m.status = fmt.Sprintf("Done! Commits written to: %s", m.repoPath)
			m.statusErr = false
		}
	}

	return m, nil
}

func (m Model) generateCmd() tea.Cmd {
	return func() tea.Msg {
		err := commits.Generate(m.repoPath, m.g, nil)
		return commitsDoneMsg{err: err}
	}
}

var dayLabels = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

func (m Model) View() string {
	var sb strings.Builder

	// Title
	title := "GitHub Grid Editor"
	if m.username != "" {
		title += " — " + m.username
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
		sb.WriteString(strings.Repeat(" ", labelWidth))
		sb.WriteString(monthLabelStyle.Render(string(buf)))
		sb.WriteString("\n")
	}

	// Grid rows
	for row := 0; row < grid.Rows; row++ {
		// Day label: explicit "%-3s " format so width is always exactly 4 chars,
		// independent of lipgloss Width() behaviour.
		sb.WriteString(labelStyle.Render(fmt.Sprintf("%-3s ", dayLabels[row])))

		for col := 0; col < m.g.NumCols; col++ {
			c := m.g.CellAt(row, col)
			if c == nil {
				sb.WriteString(strings.Repeat(" ", cellStride))
				continue
			}

			level := c.EffectiveLevel()
			isCursor := row == m.cursorRow && col == m.cursorCol

			var block string
			if isCursor {
				block = cellStyleCursor(level).Render(cursorCellChar)
			} else if c.IsPainted() {
				block = cellStylePainted(level).Render(paintedCellChar)
			} else {
				block = cellStyle(level).Render(cellChar)
			}

			// One space gap. The cell char (▄) renders as 2 visual columns,
			// so total visual stride = 2 + 1 = 3, matching cellStride=3.
			sb.WriteString(block)
			sb.WriteString(" ")
		}
		sb.WriteString("\n")
	}

	// Status / help bar
	sb.WriteString("\n")
	if m.status != "" {
		if m.statusErr {
			sb.WriteString(errorStyle.Render(m.status))
		} else {
			sb.WriteString(statusStyle.Render(m.status))
		}
		sb.WriteString("\n")
	}
	sb.WriteString(helpText())

	content := sb.String()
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
