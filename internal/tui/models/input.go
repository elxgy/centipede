package models

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type InputModel struct {
	input        textinput.Model
	history      []string
	historyIndex int
}

func NewInputModel() *InputModel {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = "Type a command (search, ask, help, quit)..."
	ti.Width = 50

	return &InputModel{
		input:        ti,
		history:      make([]string, 0, 10),
		historyIndex: -1,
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

func (m *InputModel) SetPlaceholder(s string) {
	m.input.Placeholder = s
}

func (m *InputModel) Focus() tea.Cmd {
	return m.input.Focus()
}

func (m *InputModel) Blur() {
	m.input.Blur()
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
