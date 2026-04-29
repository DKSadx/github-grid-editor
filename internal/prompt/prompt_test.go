package prompt

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestYesNoModelUpdate_SelectsAndConfirmsYes(t *testing.T) {
	m := yesNoModel{question: "Continue?", detail: "Detail"}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	got := updated.(yesNoModel)
	if got.cursor != 0 {
		t.Fatalf("cursor after 'y' = %d, want 0", got.cursor)
	}
	if cmd != nil {
		t.Fatalf("command after 'y' = non-nil, want nil")
	}

	updated, cmd = got.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got = updated.(yesNoModel)
	if !got.done {
		t.Fatal("done = false after enter, want true")
	}
	if !got.result {
		t.Fatal("result = false after selecting yes, want true")
	}
	if cmd == nil {
		t.Fatal("command after enter = nil, want tea.Quit")
	}
}

func TestYesNoModelUpdate_SelectsNoAndQuitReturnsFalse(t *testing.T) {
	m := yesNoModel{question: "Continue?", detail: "Detail"}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	got := updated.(yesNoModel)
	if got.cursor != 1 {
		t.Fatalf("cursor after 'n' = %d, want 1", got.cursor)
	}

	updated, cmd := got.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got = updated.(yesNoModel)
	if !got.done {
		t.Fatal("done = false after enter, want true")
	}
	if got.result {
		t.Fatal("result = true after selecting no, want false")
	}
	if cmd == nil {
		t.Fatal("command after enter = nil, want tea.Quit")
	}
}

func TestYesNoModelUpdate_QuitShortcutMarksDoneAndFalse(t *testing.T) {
	m := yesNoModel{question: "Continue?", detail: "Detail"}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	got := updated.(yesNoModel)
	if !got.done {
		t.Fatal("done = false after ctrl+c, want true")
	}
	if got.result {
		t.Fatal("result = true after ctrl+c, want false")
	}
	if cmd == nil {
		t.Fatal("command after ctrl+c = nil, want tea.Quit")
	}
}

func TestYesNoModelView_HidesCompletedPrompt(t *testing.T) {
	m := yesNoModel{done: true}
	if got := m.View(); got != "" {
		t.Fatalf("View() = %q, want empty string when done", got)
	}
}

func TestYesNoModelView_ShowsQuestionDetailAndSelection(t *testing.T) {
	m := yesNoModel{question: "Continue?", detail: "Detail", cursor: 1}
	view := m.View()

	for _, want := range []string{"Continue?", "Detail", "Yes", "No", "> No"} {
		if !contains(view, want) {
			t.Fatalf("View() missing %q in %q", want, view)
		}
	}
}

func TestTextInputModelUpdate_AppendsBackspacesAndSubmits(t *testing.T) {
	m := textInputModel{question: "Name?"}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	got := updated.(textInputModel)
	updated, _ = got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	got = updated.(textInputModel)
	if got.value != "ab" {
		t.Fatalf("value after input = %q, want %q", got.value, "ab")
	}

	updated, _ = got.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	got = updated.(textInputModel)
	if got.value != "a" {
		t.Fatalf("value after backspace = %q, want %q", got.value, "a")
	}

	updated, cmd := got.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got = updated.(textInputModel)
	if !got.done {
		t.Fatal("done = false after enter, want true")
	}
	if got.aborted {
		t.Fatal("aborted = true after enter, want false")
	}
	if cmd == nil {
		t.Fatal("command after enter = nil, want tea.Quit")
	}
}

func TestTextInputModelUpdate_AbortSetsFlags(t *testing.T) {
	m := textInputModel{question: "Name?", value: "abc"}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	got := updated.(textInputModel)
	if !got.done {
		t.Fatal("done = false after esc, want true")
	}
	if !got.aborted {
		t.Fatal("aborted = false after esc, want true")
	}
	if cmd == nil {
		t.Fatal("command after esc = nil, want tea.Quit")
	}
}

func TestTextInputModelView_HidesCompletedPrompt(t *testing.T) {
	m := textInputModel{done: true}
	if got := m.View(); got != "" {
		t.Fatalf("View() = %q, want empty string when done", got)
	}
}

func TestTextInputModelView_ShowsQuestionAndValue(t *testing.T) {
	m := textInputModel{question: "Name?", value: "Alice"}
	view := m.View()

	for _, want := range []string{"Name?", "Alice"} {
		if !contains(view, want) {
			t.Fatalf("View() missing %q in %q", want, view)
		}
	}
}

func contains(s, substr string) bool {
	return len(substr) == 0 || (len(s) >= len(substr) && indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
