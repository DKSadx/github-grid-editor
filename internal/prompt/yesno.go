package prompt

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#56f070")).Bold(true)
	itemStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#cdd9e5"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#e8c84a"))
)

type yesNoModel struct {
	question string
	detail   string
	cursor   int // 0 = Yes, 1 = No
	done     bool
	result   bool
}

func (m yesNoModel) Init() tea.Cmd { return nil }

func (m yesNoModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			m.cursor = 0
		case "down", "j":
			m.cursor = 1
		case "y", "Y":
			m.cursor = 0
		case "n", "N":
			m.cursor = 1
		case "enter", " ":
			m.done = true
			m.result = m.cursor == 0
			return m, tea.Quit
		case "q", "ctrl+c":
			m.done = true
			m.result = false
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m yesNoModel) View() string {
	if m.done {
		return ""
	}
	s := m.question + "\n"
	s += dimStyle.Render("  "+m.detail) + "\n\n"
	options := []string{"Yes", "No"}
	for i, opt := range options {
		if m.cursor == i {
			s += cursorStyle.Render("  > "+opt) + "\n"
		} else {
			s += itemStyle.Render("    "+opt) + "\n"
		}
	}
	return s
}

// YesNo shows an interactive two-row prompt and returns true if the user chose Yes.
// Renders inline (no alt-screen). q / Ctrl+C returns false.
func YesNo(question, detail string) (bool, error) {
	m := yesNoModel{question: question, detail: detail}
	p := tea.NewProgram(m)
	result, err := p.Run()
	if err != nil {
		return false, err
	}
	return result.(yesNoModel).result, nil
}
