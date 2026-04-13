package prompt

import (
	tea "github.com/charmbracelet/bubbletea"
)

type textInputModel struct {
	question string
	value    string
	done     bool
	aborted  bool
}

func (m textInputModel) Init() tea.Cmd { return nil }

func (m textInputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			m.done = true
			return m, tea.Quit
		case "ctrl+c", "esc":
			m.aborted = true
			m.done = true
			return m, tea.Quit
		case "backspace":
			if len(m.value) > 0 {
				m.value = m.value[:len(m.value)-1]
			}
		default:
			if len(msg.Runes) > 0 {
				m.value += string(msg.Runes)
			}
		}
	}
	return m, nil
}

func (m textInputModel) View() string {
	if m.done {
		return ""
	}
	return m.question + "\n" +
		dimStyle.Render("  > ") + itemStyle.Render(m.value) + cursorStyle.Render("█") + "\n"
}

// Input shows an interactive single-line text prompt and returns the entered value.
// Returns ("", false, nil) if the user aborted with Esc or Ctrl+C.
func Input(question string) (value string, ok bool, err error) {
	m := textInputModel{question: question}
	p := tea.NewProgram(m)
	result, err := p.Run()
	if err != nil {
		return "", false, err
	}
	final := result.(textInputModel)
	if final.aborted {
		return "", false, nil
	}
	return final.value, true, nil
}
