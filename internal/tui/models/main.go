package models

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/elxgy/centipede/internal/app"
	"github.com/elxgy/centipede/internal/tui/commands"
	"github.com/elxgy/centipede/internal/tui/styles"
)

type MainModel struct {
	input        *InputModel
	search       *SearchModel
	app          *app.Application
	width        int
	height       int
	status       string
	showHelp     bool
	prevShowHelp bool
	quitting     bool
	executing    bool
}

type spinnerTickMsg time.Time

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
		input:        NewInputModel(),
		search:       NewSearchModel(),
		app:          application,
		width:        80,
		height:       24,
		status:       "Ready",
		showHelp:     false,
		prevShowHelp: false,
		quitting:     false,
		executing:    false,
	}
}

func (m *MainModel) Init() tea.Cmd {
	return tea.Batch(
		m.input.Init(),
		m.search.Init(),
	)
}

func (m *MainModel) spinnerTick() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		return spinnerTickMsg(t)
	})
}

func (m *MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case spinnerTickMsg:
		if m.executing {
			cmds = append(cmds, m.spinnerTick())
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateSizes()

	case tea.KeyMsg:
		if handled, model, cmd := m.handleSpecialKeys(msg); handled {
			return model, cmd
		}

	case aiResultMsg:
		return m.handleAIResult(msg)

	case indexResultMsg:
		return m.handleIndexResult(msg)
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

func (m *MainModel) handleSpecialKeys(msg tea.KeyMsg) (handled bool, model tea.Model, cmd tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return true, m, tea.Sequence(
			tea.Printf("Thanks for using Centipede!"),
			tea.Quit,
		)
	case "ctrl+r":
		if !m.executing {
			model, cmd := m.executeAsyncCommand("Re-indexing...", func() tea.Msg {
				err := m.app.IndexService().IndexDirectory(".")
				return indexResultMsg{message: "Re-indexing completed successfully", err: err}
			})
			return true, model, cmd
		}
	case "ctrl+h":
		m.showHelp = !m.showHelp
		return true, m, nil
	case "enter":
		if !m.executing {
			model, cmd := m.executeCommand()
			return true, model, cmd
		}
		return true, m, nil
	case "esc":
		if m.showHelp {
			m.showHelp = false
			return true, m, nil
		}
	case "pgup", "pgdn":
		if !m.executing {
			var cmd tea.Cmd
			m.search, cmd = m.search.Update(msg)
			return true, m, cmd
		}
	}
	return false, m, nil
}

func (m *MainModel) handleAIResult(msg aiResultMsg) (tea.Model, tea.Cmd) {
	m.executing = false
	m.status = "Ready"
	m.search.SetLoading(false)
	if msg.err != nil {
		m.search.SetError(msg.err.Error())
	} else {
		m.search.SetAIResponse(msg.response)
	}
	return m, nil
}

func (m *MainModel) handleIndexResult(msg indexResultMsg) (tea.Model, tea.Cmd) {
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

func (m *MainModel) View() string {
	if m.quitting {
		return ""
	}

	header := m.renderHeader()
	inputSection := m.renderInputSection()
	results := m.renderResults()
	statusBar := m.renderStatusBar()

	if m.showHelp != m.prevShowHelp {
		if m.showHelp {
			m.search.SetHelp(m.getHelpText())
		} else {
			m.search.RestoreFromHelp()
		}
		m.prevShowHelp = m.showHelp
		results = m.renderResults()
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

	return styles.BorderStyle.Width(m.width - 4).Height(m.height - 2).Render(content)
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

func (m *MainModel) getHelpText() string {
	return `CENTIPEDE TUI HELP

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
}

func (m *MainModel) renderStatusBar() string {
	parts := []string{"Status: " + m.status}
	
	if m.executing {
		parts = append(parts, "Executing...")
	}
	
	parts = append(parts, "Press Ctrl+C to quit")
	
	return styles.HelpStyle.Render(strings.Join(parts, " | "))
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

	return m.handleCommand(cmd)
}

func (m *MainModel) handleCommand(cmd *commands.Command) (tea.Model, tea.Cmd) {
	switch cmd.Type {
	case commands.CmdQuit, commands.CmdQ:
		return m.handleQuit()
	case commands.CmdHelp:
		return m.handleHelpCommand()
	case commands.CmdSearch:
		return m.handleSearchCommand(cmd.Args)
	case commands.CmdAsk:
		return m.handleAskCommand(cmd.Args)
	case commands.CmdIndex:
		return m.handleIndexCommand()
	case commands.CmdStatus:
		return m.handleStatusCommand()
	}
	return m, nil
}

func (m *MainModel) handleQuit() (tea.Model, tea.Cmd) {
	m.quitting = true
	return m, tea.Sequence(
		tea.Printf("Thanks for using Centipede!"),
		tea.Quit,
	)
}

func (m *MainModel) handleHelpCommand() (tea.Model, tea.Cmd) {
	m.showHelp = !m.showHelp
	return m, nil
}

func (m *MainModel) handleSearchCommand(args []string) (tea.Model, tea.Cmd) {
	if len(args) == 0 {
		m.search.SetError("Search command requires a query. Example: search handleLogin")
		return m, nil
	}
	query := strings.Join(args, " ")
	return m.performSearch(query)
}

func (m *MainModel) handleAskCommand(args []string) (tea.Model, tea.Cmd) {
	if len(args) == 0 {
		m.search.SetError("Ask command requires a question. Example: ask \"What does main function do?\"")
		return m, nil
	}
	question := strings.Join(args, " ")
	return m.executeAsyncCommand("Asking AI...", func() tea.Msg {
		answer, err := m.app.SearchService().Ask(question)
		return aiResultMsg{response: answer, err: err}
	})
}

func (m *MainModel) handleIndexCommand() (tea.Model, tea.Cmd) {
	return m.executeAsyncCommand("Indexing...", func() tea.Msg {
		err := m.app.IndexService().IndexDirectory(".")
		return indexResultMsg{message: "Indexing completed successfully", err: err}
	})
}

func (m *MainModel) executeAsyncCommand(statusMsg string, cmdFunc func() tea.Msg) (tea.Model, tea.Cmd) {
	m.executing = true
	m.status = statusMsg
	m.search.SetLoading(true)
	return m, tea.Batch(cmdFunc, m.spinnerTick())
}

func (m *MainModel) handleStatusCommand() (tea.Model, tea.Cmd) {
	status, err := m.app.IndexService().GetStatus()
	if err != nil {
		m.search.SetError("Failed to get status: " + err.Error())
	} else {
		statusText := fmt.Sprintf("CENTIPEDE STATUS\n\n%s\nTUI functioning properly", status)
		m.search.SetStatus(statusText)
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
