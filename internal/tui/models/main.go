package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/elxgy/centipede/internal/app"
	"github.com/elxgy/centipede/internal/tui/commands"
	"github.com/elxgy/centipede/internal/tui/styles"
)

type focusMode int

const (
	focusInput focusMode = iota
	focusResults
	focusDetails
)

type mainKeyMap struct {
	Quit         key.Binding
	Reindex      key.Binding
	Help         key.Binding
	KeysHelp     key.Binding
	Enter        key.Binding
	Esc          key.Binding
	Complete     key.Binding
	FocusInput   key.Binding
	FocusResults key.Binding
	FocusDetails key.Binding
	FocusNext    key.Binding
	PgUp         key.Binding
	PgDn         key.Binding
	Up           key.Binding
	Down         key.Binding
	CursorUp     key.Binding
	CursorDn     key.Binding
}

func (k mainKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Complete, k.FocusNext, k.FocusResults, k.FocusDetails, k.FocusInput, k.KeysHelp, k.Quit}
}

func (k mainKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.CursorUp, k.CursorDn},
		{k.Complete, k.FocusNext, k.FocusResults, k.FocusDetails, k.FocusInput},
		{k.Enter, k.Esc},
		{k.Help, k.KeysHelp, k.Reindex, k.Quit},
		{k.PgUp, k.PgDn},
	}
}

var defaultKeyMap = mainKeyMap{
	Quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
	Reindex: key.NewBinding(
		key.WithKeys("ctrl+r"),
		key.WithHelp("ctrl+r", "re-index"),
	),
	Help: key.NewBinding(
		key.WithKeys("ctrl+h"),
		key.WithHelp("ctrl+h", "overlay help"),
	),
	KeysHelp: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle key help"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "execute"),
	),
	Esc: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "dismiss"),
	),
	Complete: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "cycle mode"),
	),
	FocusResults: key.NewBinding(
		key.WithKeys("ctrl+j"),
		key.WithHelp("ctrl+j", "focus results"),
	),
	FocusDetails: key.NewBinding(
		key.WithKeys("ctrl+l"),
		key.WithHelp("ctrl+l", "focus details"),
	),
	FocusInput: key.NewBinding(
		key.WithKeys("ctrl+k"),
		key.WithHelp("ctrl+k", "focus command"),
	),
	FocusNext: key.NewBinding(
		key.WithKeys("f6"),
		key.WithHelp("f6", "next pane"),
	),
	PgUp: key.NewBinding(
		key.WithKeys("pgup"),
		key.WithHelp("pgup", "scroll up"),
	),
	PgDn: key.NewBinding(
		key.WithKeys("pgdn"),
		key.WithHelp("pgdn", "scroll down"),
	),
	Up: key.NewBinding(
		key.WithKeys("up"),
		key.WithHelp("up", "prev"),
	),
	Down: key.NewBinding(
		key.WithKeys("down"),
		key.WithHelp("down", "next"),
	),
	CursorUp: key.NewBinding(
		key.WithKeys("k"),
		key.WithHelp("k", "prev"),
	),
	CursorDn: key.NewBinding(
		key.WithKeys("j"),
		key.WithHelp("j", "next"),
	),
}

type MainModel struct {
	input        *InputModel
	search       *SearchModel
	app          *app.Application
	help         help.Model
	width        int
	height       int
	status       string
	showHelp     bool
	prevShowHelp bool
	helpExpanded bool
	quitting        bool
	executing       bool
	focus           focusMode
	selectedCommand string
}

type layoutSpec struct {
	contentWidth  int
	contentHeight int
	inputWidth    int
	resultsWidth  int
	resultsHeight int
	showHeader    bool
	showHelpLine  bool
	showSuggest   bool
	gapLines      int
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
	input := NewInputModel()
	input.SetPlaceholder(placeholderForCommand("search"))
	return &MainModel{
		input:           input,
		search:          NewSearchModel(),
		app:             application,
		help:            help.New(),
		width:           80,
		height:          24,
		status:          "Ready",
		showHelp:        false,
		prevShowHelp:    false,
		helpExpanded:    false,
		quitting:        false,
		executing:       false,
		focus:           focusInput,
		selectedCommand: "search",
	}
}

func (m *MainModel) Init() tea.Cmd {
	return tea.Batch(
		tea.WindowSize(),
		m.input.Init(),
		m.input.Focus(),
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

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if m.focus == focusInput {
			if keyMsg.String() == "tab" {
				switch m.selectedCommand {
				case "search":
					m.selectedCommand = "ask"
				case "ask":
					m.selectedCommand = "help"
				case "help":
					m.selectedCommand = "index"
				case "index":
					m.selectedCommand = "search"
				default:
					m.selectedCommand = "search"
				}
				m.input.SetPlaceholder(placeholderForCommand(m.selectedCommand))
				return m, nil
			}
			if !m.executing {
				var cmd tea.Cmd
				m.input, cmd = m.input.Update(msg)
				if cmd != nil {
					cmds = append(cmds, cmd)
				}
			}
			return m, tea.Batch(cmds...)
		}

		if m.focus == focusResults || m.focus == focusDetails {
			var cmd tea.Cmd
			m.search, cmd = m.search.Update(msg)
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
			return m, tea.Batch(cmds...)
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
	keys := defaultKeyMap

	switch {
	case key.Matches(msg, keys.Quit):
		m.quitting = true
		return true, m, tea.Sequence(
			tea.Printf("Thanks for using Centipede!"),
			tea.Quit,
		)
	case key.Matches(msg, keys.Reindex):
		if !m.executing {
			model, cmd := m.executeAsyncCommand("Re-indexing...", func() tea.Msg {
				err := m.app.IndexService().IndexDirectory(".")
				return indexResultMsg{message: "Re-indexing completed successfully", err: err}
			})
			return true, model, cmd
		}
	case key.Matches(msg, keys.Help):
		m.showHelp = !m.showHelp
		return true, m, nil
	case key.Matches(msg, keys.KeysHelp):
		m.helpExpanded = !m.helpExpanded
		return true, m, nil
	case key.Matches(msg, keys.Enter):
		if m.focus != focusInput {
			return false, m, nil
		}
		if !m.executing {
			model, cmd := m.executeCommand()
			return true, model, cmd
		}
		return true, m, nil
	case key.Matches(msg, keys.Esc):
		if m.showHelp {
			m.showHelp = false
			return true, m, nil
		}
		if m.helpExpanded {
			m.helpExpanded = false
			return true, m, nil
		}
	case key.Matches(msg, keys.FocusResults):
		return true, m, m.setFocus(focusResults)
	case key.Matches(msg, keys.FocusDetails):
		return true, m, m.setFocus(focusDetails)
	case key.Matches(msg, keys.FocusInput):
		return true, m, m.setFocus(focusInput)
	case key.Matches(msg, keys.FocusNext):
		var next focusMode
		switch m.focus {
		case focusInput:
			next = focusResults
		case focusResults:
			next = focusDetails
		default:
			next = focusInput
		}
		return true, m, m.setFocus(next)
	case key.Matches(msg, keys.PgUp), key.Matches(msg, keys.PgDn):
		if !m.executing && m.focus != focusInput {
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

	spec := m.computeLayoutSpec()
	m.applyLayout(spec)

	header := m.renderHeader(spec)
	inputSection := m.renderInputSection(spec)
	results := m.renderResults(spec)
	statusBar := m.renderStatusBar(spec)

	if m.showHelp != m.prevShowHelp {
		if m.showHelp {
			m.search.SetHelp(m.getHelpText())
		} else {
			m.search.RestoreFromHelp()
		}
		m.prevShowHelp = m.showHelp
		results = m.renderResults(spec)
	}
	m.help.ShowAll = m.helpExpanded

	sections := make([]string, 0, 4)
	if spec.showHeader {
		sections = append(sections, header)
	}
	sections = append(sections, inputSection, results, statusBar)
	content := joinSections(sections, spec.gapLines)

	return lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).Render(content)
}

func joinSections(parts []string, gap int) string {
	if len(parts) == 0 {
		return ""
	}
	withGaps := make([]string, 0, len(parts)*2)
	for i, p := range parts {
		if i > 0 && gap > 0 {
			for j := 0; j < gap; j++ {
				withGaps = append(withGaps, "")
			}
		}
		withGaps = append(withGaps, p)
	}
	return lipgloss.JoinVertical(lipgloss.Left, withGaps...)
}

func (m *MainModel) renderHeader(spec layoutSpec) string {
	mode := "input"
	if m.focus == focusResults {
		mode = "results"
	} else if m.focus == focusDetails {
		mode = "details"
	}
	header := fmt.Sprintf("Centipede | %s", mode)
	return styles.HeaderStyle(spec.contentWidth).
		Inline(true).
		MaxHeight(1).
		MaxWidth(spec.contentWidth).
		Render(header)
}

func (m *MainModel) contentSize() (int, int) {
	contentWidth := m.width
	contentHeight := m.height
	if contentWidth < 1 {
		contentWidth = 1
	}
	if contentHeight < 1 {
		contentHeight = 1
	}
	return contentWidth, contentHeight
}

func (m *MainModel) computeLayoutSpec() layoutSpec {
	contentWidth, contentHeight := m.contentSize()
	if contentWidth < 1 {
		contentWidth = 1
	}
	if contentHeight < 1 {
		contentHeight = 1
	}

	spec := layoutSpec{
		contentWidth:  contentWidth,
		contentHeight: contentHeight,
		showHeader:    contentHeight >= 8,
		showHelpLine:  contentHeight >= 10,
		showSuggest:   contentHeight >= 12,
		gapLines:      1,
	}
	if contentHeight < 18 {
		spec.gapLines = 0
	}

	inputFrameWidth, _ := styles.InputStyleFocused.GetFrameSize()
	promptWidth := lipgloss.Width(styles.PromptStyle.Render(promptForCommand(m.selectedCommand)))
	availableInputSpace := contentWidth - inputFrameWidth
	if availableInputSpace < 1 {
		availableInputSpace = 1
	}
	spec.inputWidth = availableInputSpace - promptWidth
	if spec.inputWidth < 1 {
		spec.inputWidth = 1
	}
	spec.resultsWidth = contentWidth

	for {
		headerLines := 0
		if spec.showHeader {
			headerLines = 1
		}
		statusLines := 1
		inputLines := 2
		if spec.showSuggest {
			inputLines = 3
		}
		numSections := 3 + headerLines
		gapTotal := spec.gapLines * (numSections - 1)
		usedHeight := headerLines + inputLines + statusLines + gapTotal
		spec.resultsHeight = contentHeight - usedHeight
		if spec.resultsHeight >= 1 {
			break
		}
		switch {
		case spec.showSuggest:
			spec.showSuggest = false
		case spec.showHelpLine:
			spec.showHelpLine = false
		case spec.showHeader:
			spec.showHeader = false
		case spec.gapLines > 0:
			spec.gapLines = 0
		default:
			spec.resultsHeight = 1
			return spec
		}
	}
	if spec.resultsHeight < 1 {
		spec.resultsHeight = 1
	}
	return spec
}

func placeholderForCommand(cmd string) string {
	switch cmd {
	case "ask":
		return "question..."
	case "help":
		return "press Enter for help"
	case "index":
		return "press Enter to re-index"
	default:
		return "query..."
	}
}

func (m *MainModel) applyLayout(spec layoutSpec) {
	m.help.Width = spec.contentWidth
	m.help.ShowAll = m.helpExpanded
	m.input.SetWidth(spec.inputWidth)
	m.input.SetPlaceholder(placeholderForCommand(m.selectedCommand))
	frameW, frameH := styles.ResultsContainerStyle(1, 1).GetFrameSize()
	innerW := spec.resultsWidth - frameW
	innerH := spec.resultsHeight - frameH
	if innerW < 1 {
		innerW = 1
	}
	if innerH < 1 {
		innerH = 1
	}
	m.search.SetSize(innerW, innerH)
	m.search.SetPaneFocus(m.focus)
}

func (m *MainModel) renderInputSection(spec layoutSpec) string {
	promptText := promptForCommand(m.selectedCommand)
	prompt := styles.PromptStyle.Render(promptText)
	input := m.input.View()

	inputStyle := styles.InputStyleForCommand(m.selectedCommand, m.focus == focusInput)
	inputLine := lipgloss.JoinHorizontal(lipgloss.Left, prompt, input)
	inputFrameWidth, _ := inputStyle.GetFrameSize()
	maxInnerWidth := spec.contentWidth - inputFrameWidth
	if maxInnerWidth < 1 {
		maxInnerWidth = 1
	}
	if lipgloss.Width(inputLine) > maxInnerWidth {
		inputLine = lipgloss.NewStyle().MaxWidth(maxInnerWidth).Render(inputLine)
	}
	inputLine = inputStyle.MaxWidth(spec.contentWidth).Render(inputLine)

	var out string
	if spec.showSuggest {
		suggestions := styles.HelpStyle.Render("Tab: cycle mode (search | ask | help | index)")
		out = lipgloss.JoinVertical(lipgloss.Left, inputLine, suggestions)
	} else {
		out = inputLine
	}
	return lipgloss.NewStyle().MaxWidth(spec.contentWidth).Render(out)
}

func promptForCommand(cmd string) string {
	switch cmd {
	case "ask":
		return "Ask: "
	case "help":
		return "Help: "
	case "index":
		return "Index: "
	default:
		return "Search: "
	}
}

func (m *MainModel) renderResults(spec layoutSpec) string {
	inner := m.search.View()
	return styles.ResultsContainerStyle(spec.resultsWidth, spec.resultsHeight).Render(inner)
}

func (m *MainModel) getHelpText() string {
	return `CENTIPEDE TUI HELP

Command Bar (Tab to cycle):
  Search  - Type query, Enter to search indexed code
  Ask     - Type question, Enter to ask AI about the codebase
  Help    - Press Enter to open this help overlay
  Index   - Press Enter to index/re-index the project

Focus and Navigation:
  F6                - Next pane (command -> results -> details)
  Ctrl+J            - Focus results list
  Ctrl+L            - Focus details viewport
  Ctrl+K            - Focus command input
  Up/Down, j/k      - Navigate result list (when results focused)
  Page Up/Down      - Scroll details/help viewport (when details focused)

General:
  Enter             - Execute command (only when command input is focused)
  Tab               - Cycle mode (search | ask | help | index)
  ?                 - Toggle full key help
  Esc               - Clear input or close help
  Ctrl+C            - Quit
  Ctrl+R            - Re-index project immediately
  Ctrl+H            - Toggle help overlay`
}

func (m *MainModel) renderStatusBar(spec layoutSpec) string {
	statusParts := []string{"Status: " + m.status}
	if m.executing {
		statusParts = append(statusParts, "Executing...")
	}
	statusStr := styles.HelpStyle.Render(strings.Join(statusParts, " | "))
	if !spec.showHelpLine {
		return lipgloss.NewStyle().Inline(true).MaxHeight(1).MaxWidth(spec.contentWidth).Render(statusStr)
	}
	helpView := m.help.ShortHelpView(defaultKeyMap.ShortHelp())
	line := strings.TrimSpace(statusStr + " | " + helpView)
	return lipgloss.NewStyle().Inline(true).MaxHeight(1).MaxWidth(spec.contentWidth).Render(line)
}

func (m *MainModel) updateSizes() {
	m.applyLayout(m.computeLayoutSpec())
}

func (m *MainModel) executeCommand() (tea.Model, tea.Cmd) {
	value := strings.TrimSpace(m.input.Value())
	if m.selectedCommand == "search" || m.selectedCommand == "ask" {
		if value == "" {
			if m.selectedCommand == "search" {
				m.search.SetError("Search requires a query. Example: type a term and press Enter.")
			} else {
				m.search.SetError("Ask requires a question. Example: type a question and press Enter.")
			}
			return m, nil
		}
	}
	cmdText := m.selectedCommand
	if value != "" {
		cmdText = m.selectedCommand + " " + value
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
	if cmd.Type == commands.CmdHelp {
		m.showHelp = true
		m.search.SetHelp(m.getHelpText())
		return m, nil
	}
	return m.handleCommand(cmd)
}

func (m *MainModel) handleCommand(cmd *commands.Command) (tea.Model, tea.Cmd) {
	switch cmd.Type {
	case commands.CmdSearch:
		return m.handleSearchCommand(cmd.Args)
	case commands.CmdAsk:
		return m.handleAskCommand(cmd.Args)
	case commands.CmdIndex:
		return m.handleIndexCommand()
	}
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
		empty, err := m.app.IndexService().IsIndexEmpty()
		if err == nil && empty {
			m.search.SetError("No results found. The index appears empty. Run 'index' to index your project first.")
		} else {
			m.search.SetError("No results found for query: '" + query + "'")
		}
		return m, nil
	}

	m.search.SetResults(results)
	_ = m.setFocus(focusResults)
	return m, nil
}

func (m *MainModel) setFocus(next focusMode) tea.Cmd {
	m.focus = next
	if next == focusInput {
		return m.input.Focus()
	}
	m.input.Blur()
	return nil
}
