package models

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/elxgy/centipede/internal/tui/commands"
)

type InputModel struct {
	input           textinput.Model
	history         []string
	historyIndex    int
	suggestions     []string
	showSuggestions bool
}

func NewInputModel() *InputModel {
	ti := textinput.New()
	ti.Placeholder = "Type a command (search, ask, help, quit)..."
	ti.Focus()
	ti.Width = 50

	return &InputModel{
		input:           ti,
		history:         make([]string, 0, 10),
		historyIndex:    -1,
		suggestions:     make([]string, 0, 6),
		showSuggestions: false,
	}
}

func (m *InputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m *InputModel) Update(msg tea.Msg) (*InputModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if len(m.history) > 0 && m.historyIndex < len(m.history)-1 {
				m.historyIndex++
				m.input.SetValue(m.history[len(m.history)-1-m.historyIndex])
			}
			return m, nil
		case "down":
			if m.historyIndex > 0 {
				m.historyIndex--
				m.input.SetValue(m.history[len(m.history)-1-m.historyIndex])
			} else if m.historyIndex == 0 {
				m.historyIndex = -1
				m.input.SetValue("")
			}
			return m, nil
		case "tab":
			suggestions := commands.GetSuggestions(m.input.Value())
			if len(suggestions) > 0 {
				m.input.SetValue(suggestions[0])
			}
			return m, nil
		case "enter":
			break
		case "esc":
			m.input.SetValue("")
			m.historyIndex = -1
			return m, nil
		}
	}

	m.input, cmd = m.input.Update(msg)

	current := m.input.Value()
	m.suggestions = commands.GetSuggestions(current)
	m.showSuggestions = len(m.suggestions) > 0 && current != ""

	return m, cmd
}

func (m *InputModel) Value() string {
	return m.input.Value()
}

func (m *InputModel) View() string {
	return m.input.View()
}

func (m *InputModel) SetWidth(width int) {
	m.input.Width = width
}

func (m *InputModel) Focus() tea.Cmd {
	return m.input.Focus()
}

func (m *InputModel) Blur() {
	m.input.Blur()
}

func (m *InputModel) GetSuggestions() []string {
	return m.suggestions
}

func (m *InputModel) ShowSuggestions() bool {
	return m.showSuggestions
}

func (m *InputModel) Clear() {
	m.input.SetValue("")
	m.historyIndex = -1
}

func (m *InputModel) AddToHistory(value string) {
	if value != "" {
		m.history = append(m.history, value)
		m.historyIndex = -1
	}
}
