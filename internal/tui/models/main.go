package models

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/elxgy/centipede/internal/app"
	"github.com/elxgy/centipede/internal/tui/commands"
	"github.com/elxgy/centipede/internal/tui/styles"
)

type MainModel struct {
	input     *InputModel
	search    *SearchModel
	app       *app.Application
	width     int
	height    int
	status    string
	showHelp  bool
	quitting  bool
	executing bool
}

type tickMsg time.Time

type aiResultMsg struct {
	response string
	err      error
}

type indexResultMsg struct {
	message string
	err     error
}

func NewMainModel(application *app.Application) *MainModel {
	return &MainModel{
		input:     NewInputModel(),
		search:    NewSearchModel(),
		app:       application,
		width:     80,
		height:    24,
		status:    "Ready",
		showHelp:  false,
		quitting:  false,
		executing: false,
	}
}

func (m *MainModel) Init() tea.Cmd {
	return tea.Batch(
		m.input.Init(),
		m.search.Init(),
		m.tick(),
	)
}

func (m *MainModel) tick() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m *MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tickMsg:
		cmds = append(cmds, m.tick())
		
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateSizes()

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.quitting = true
			return m, tea.Sequence(
				tea.Printf("Thanks for using Centipede!"),
				tea.Quit,
			)
		case "ctrl+r":
			if !m.executing {
				m.executing = true
				m.status = "Re-indexing..."
				m.search.SetLoading(true)
				return m, m.performIndex()
			}
		case "ctrl+h":
			m.showHelp = !m.showHelp
			return m, nil
		case "enter":
			if !m.executing {
				return m.executeCommand()
			}
			return m, nil
		case "esc":
			if m.showHelp {
				m.showHelp = false
				return m, nil
			}
		case "pgup", "pgdn":
			if !m.executing {
				var cmd tea.Cmd
				m.search, cmd = m.search.Update(msg)
				return m, cmd
			}
		}

	case aiResultMsg:
		m.executing = false
		m.status = "Ready"
		m.search.SetLoading(false)
		if msg.err != nil {
			m.search.SetError(msg.err.Error())
		} else {
			m.search.SetAIResponse(msg.response)
		}
		return m, nil

	case indexResultMsg:
		m.executing = false
		m.status = "Ready"
		m.search.SetLoading(false)
		if msg.err != nil {
			m.search.SetError(msg.err.Error())
		} else {
			m.search.SetSuccess(msg.message)
		}
		return m, nil
	}

	if !m.executing {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	if cmd != nil {
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *MainModel) View() string {
	if m.quitting {
		return ""
	}

	header := m.renderHeader()
	inputSection := m.renderInputSection()
	results := m.renderResults()
	statusBar := m.renderStatusBar()

	if m.showHelp {
		results = m.renderHelp()
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		"",
		inputSection,
		"",
		results,
		"",
		statusBar,
	)

	return styles.BorderStyle.Width(m.width-4).Height(m.height-2).Render(content)
}

func (m *MainModel) renderHeader() string {
	return styles.HeaderStyle.Render(styles.GetCentipedeTitle())
}

func (m *MainModel) renderInputSection() string {
	prompt := styles.PromptStyle.Render("Search: ")
	input := m.input.View()
	
	inputLine := lipgloss.JoinHorizontal(lipgloss.Left, prompt, input)
	
	var suggestions string
	if m.input.ShowSuggestions() {
		suggestionList := m.input.GetSuggestions()
		if len(suggestionList) > 0 {
			suggestions = styles.HelpStyle.Render("Commands: " + strings.Join(suggestionList, " | "))
		}
	} else {
		suggestions = styles.HelpStyle.Render("Commands: search <query> | ask <question> | index | help | quit")
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		"",
		inputLine,
		suggestions,
		"",
	)
}

func (m *MainModel) renderResults() string {
	return m.search.View()
}

func (m *MainModel) renderHelp() string {
	helpText := `CENTIPEDE TUI HELP

Available Commands:
  search <query>     - Search the codebase for functions and code
  ask <question>     - Ask AI questions about your code
  index             - Re-index the current directory
  status            - Show indexing status and statistics
  help              - Show this help message
  quit, q           - Exit the application

Keyboard Shortcuts:
  Enter             - Execute command
  Up/Down           - Navigate command history
  Tab               - Auto-complete command
  Esc               - Clear input or close help
  Ctrl+C            - Quit application
  Ctrl+R            - Re-index project
  Ctrl+H            - Toggle help
  Page Up/Down      - Scroll through results

Examples:
  search handleLogin
  ask "What does the main function do?"
  index`

	return styles.HelpStyle.Render(helpText)
}

func (m *MainModel) renderStatusBar() string {
	var statusBuilder strings.Builder
	statusBuilder.WriteString("Status: ")
	statusBuilder.WriteString(m.status)
	
	if m.executing {
		statusBuilder.WriteString(" | Executing...")
	}
	statusBuilder.WriteString(" | Press Ctrl+C to quit")
	
	return styles.HelpStyle.Render(statusBuilder.String())
}

func (m *MainModel) updateSizes() {
	inputWidth := m.width - 12
	m.input.SetWidth(inputWidth)
	
	resultsWidth := m.width - 8
	resultsHeight := m.height - 18
	if resultsHeight < 10 {
		resultsHeight = 10
	}
	m.search.SetSize(resultsWidth, resultsHeight)
}

func (m *MainModel) executeCommand() (tea.Model, tea.Cmd) {
	cmdText := strings.TrimSpace(m.input.Value())
	if cmdText == "" {
		return m, nil
	}

	m.input.AddToHistory(cmdText)
	m.input.Clear()

	cmd := commands.Parse(cmdText)
	if cmd == nil {
		m.search.SetError("Invalid command format: " + cmdText)
		return m, nil
	}

	if !commands.IsValid(cmd.Type) {
		m.search.SetError("Unknown command: " + cmd.Type + ". Type 'help' for available commands.")
		return m, nil
	}

	switch cmd.Type {
	case commands.CmdQuit, commands.CmdQ:
		m.quitting = true
		return m, tea.Sequence(
			tea.Printf("Thanks for using Centipede!"),
			tea.Quit,
		)
	case commands.CmdHelp:
		m.showHelp = true
		return m, nil
	case commands.CmdSearch:
		if len(cmd.Args) == 0 {
			m.search.SetError("Search command requires a query. Example: search handleLogin")
			return m, nil
		}
		query := strings.Join(cmd.Args, " ")
		return m.performSearch(query)
	case commands.CmdAsk:
		if len(cmd.Args) == 0 {
			m.search.SetError("Ask command requires a question. Example: ask \"What does main function do?\"")
			return m, nil
		}
		question := strings.Join(cmd.Args, " ")
		m.executing = true
		m.status = "Asking AI..."
		m.search.SetLoading(true)
		return m, m.performAsk(question)
	case commands.CmdIndex:
		m.executing = true
		m.status = "Indexing..."
		m.search.SetLoading(true)
		return m, m.performIndex()
	case commands.CmdStatus:
		status, err := m.app.IndexService().GetStatus()
		if err != nil {
			m.search.SetError("Failed to get status: " + err.Error())
		} else {
			var statusBuilder strings.Builder
			statusBuilder.WriteString("CENTIPEDE STATUS\n\n")
			statusBuilder.WriteString(status)
			statusBuilder.WriteString("\nTUI functioning properly")
			m.search.SetStatus(statusBuilder.String())
		}
		return m, nil
	}

	return m, nil
}

func (m *MainModel) performSearch(query string) (tea.Model, tea.Cmd) {
	if m.app == nil {
		m.search.SetError("Application not properly initialized")
		return m, nil
	}

	results, err := m.app.SearchService().Search(query)
	if err != nil {
		m.search.SetError(err.Error())
		return m, nil
	}

	if len(results) == 0 {
		m.search.SetError("No results found for query: '" + query + "'")
		return m, nil
	}

	m.search.SetResults(results)
	return m, nil
}

func (m *MainModel) performAsk(question string) tea.Cmd {
	return func() tea.Msg {
		if m.app == nil {
			return aiResultMsg{
				response: "",
				err:      fmt.Errorf("application not properly initialized"),
			}
		}

		answer, err := m.app.SearchService().Ask(question)
		if err != nil {
			return aiResultMsg{
				response: "",
				err:      fmt.Errorf("failed to get AI response: %w", err),
			}
		}

		return aiResultMsg{
			response: answer,
			err:      nil,
		}
	}
}

func (m *MainModel) performIndex() tea.Cmd {
	return func() tea.Msg {
		if m.app == nil {
			return indexResultMsg{
				message: "",
				err:     fmt.Errorf("application not properly initialized"),
			}
		}

		rootPath := "."
		absPath, err := filepath.Abs(rootPath)
		if err != nil {
			return indexResultMsg{
				message: "",
				err:     fmt.Errorf("could not determine absolute path for: %s", rootPath),
			}
		}

		err = m.app.IndexService().IndexDirectory(absPath)
		if err != nil {
			return indexResultMsg{
				message: "",
				err:     fmt.Errorf("indexing failed: %w", err),
			}
		}

		return indexResultMsg{
			message: fmt.Sprintf("Successfully indexed directory: %s", absPath),
			err:     nil,
		}
	}
}