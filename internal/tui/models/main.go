package models

import (
	"context"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/elxgy/centipede/internal/ai"
	"github.com/elxgy/centipede/internal/engine"
	"github.com/elxgy/centipede/internal/search"
	"github.com/elxgy/centipede/internal/tui/commands"
	"github.com/elxgy/centipede/internal/tui/styles"
)

type MainModel struct {
	input      *InputModel
	search     *SearchModel
	services   interface{}
	width      int
	height     int
	status     string
	showHelp   bool
	quitting   bool
	executing  bool
}

func NewMainModel(services interface{}) *MainModel {
	return &MainModel{
		input:     NewInputModel(),
		search:    NewSearchModel(),
		services:  services,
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

type tickMsg time.Time

func (m *MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tickMsg:
		if m.executing {
			return m, m.tick()
		}
		return m, nil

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

	case executeResultMsg:
		m.executing = false
		m.status = "Ready"
		if msg.err != nil {
			m.search.SetError(msg.err.Error())
		} else if msg.results != nil {
			m.search.SetResults(msg.results)
		} else {
			m.search.SetError("No results received")
		}
		return m, nil

	case aiResultMsg:
		m.executing = false
		m.status = "Ready"
		if msg.err != nil {
			m.search.SetError(msg.err.Error())
		} else {
			m.search.SetAIResponse(msg.response)
		}
		return m, nil

	case indexResultMsg:
		m.executing = false
		m.status = "Ready"
		if msg.err != nil {
			m.search.SetError(msg.err.Error())
		} else {
			m.search.SetSuccess(msg.message)
		}
		return m, nil

	case statusResultMsg:
		m.executing = false
		m.status = "Ready"
		if msg.err != nil {
			m.search.SetError(msg.err.Error())
		} else {
			m.search.SetStatus(msg.message)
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
	title := styles.HeaderStyle.Render(styles.GetCentipedeTitle())
	return title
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
	helpText := `
CENTIPEDE TUI HELP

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
  index
`
	
	return styles.HelpStyle.Render(helpText)
}

func (m *MainModel) renderStatusBar() string {
	status := fmt.Sprintf("Status: %s", m.status)
	if m.executing {
		status += " | Executing..."
	}
	status += " | Press Ctrl+C to quit"
	
	return styles.HelpStyle.Render(status)
}

func (m *MainModel) updateSizes() {
	inputWidth := m.width - 12
	m.input.SetWidth(inputWidth)
	
	resultsWidth := m.width - 8
	resultsHeight := m.height - 18
	m.search.SetSize(resultsWidth, resultsHeight)
}

func (m *MainModel) executeCommand() (tea.Model, tea.Cmd) {
	cmdText := m.input.Value()
	if cmdText == "" {
		return m, nil
	}

	// Clear the input after getting the command
	m.input.Clear()

	cmd := commands.Parse(cmdText)
	if cmd == nil {
		m.search.SetError("Invalid command")
		return m, nil
	}

	if !commands.IsValid(cmd.Type) {
		m.search.SetError("Unknown command: " + cmd.Type)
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
			m.search.SetError("Search command requires a query")
			return m, nil
		}
		query := strings.Join(cmd.Args, " ")
		
		// Perform search synchronously for now to test functionality
		indexer := m.getServiceField("Indexer")
		store := m.getServiceField("Store")
		config := m.getServiceField("Config")
		
		if indexer == nil || store == nil || config == nil {
			m.search.SetError(fmt.Sprintf("Services not initialized: indexer=%v, store=%v, config=%v", 
				indexer != nil, store != nil, config != nil))
			return m, nil
		}
		
		// Try to call search using reflection
		configValue := reflect.ValueOf(config)
		if configValue.Kind() == reflect.Ptr {
			configValue = configValue.Elem()
		}
		
		searchConfigField := configValue.FieldByName("Search")
		scoringConfigField := configValue.FieldByName("Scoring")
		
		if !searchConfigField.IsValid() || !scoringConfigField.IsValid() {
			m.search.SetError("Config fields not found")
			return m, nil
		}

		searchConfig := searchConfigField.Interface()
		scoringConfig := scoringConfigField.Interface()

		// Call search function
		searchFunc := reflect.ValueOf(search.PerformIntelligentSearch)
		args := []reflect.Value{
			reflect.ValueOf(indexer),
			reflect.ValueOf(store),
			reflect.ValueOf(query),
			reflect.ValueOf(searchConfig),
			reflect.ValueOf(scoringConfig),
		}

		results := searchFunc.Call(args)
		if len(results) != 2 {
			m.search.SetError("Unexpected search function return")
			return m, nil
		}

		var err error
		if !results[1].IsNil() {
			err = results[1].Interface().(error)
		}

		if err != nil {
			m.search.SetError("Search error: " + err.Error())
			return m, nil
		}

		var searchResults []*search.SearchResult
		if !results[0].IsNil() {
			searchResults = results[0].Interface().([]*search.SearchResult)
		}

		if searchResults == nil || len(searchResults) == 0 {
			m.search.SetError("No results found for query: " + query)
			return m, nil
		}

		m.search.SetResults(searchResults)
		return m, nil
	case commands.CmdAsk:
		if len(cmd.Args) == 0 {
			m.search.SetError("Ask command requires a question")
			return m, nil
		}
		question := strings.Join(cmd.Args, " ")
		m.executing = true
		m.status = "Asking AI..."
		m.search.SetLoading(true)
		return m, m.performAsk(question)
		return m, nil
	case commands.CmdIndex:
		m.executing = true
		m.status = "Indexing..."
		m.search.SetLoading(true)
		return m, m.performIndex()
	case commands.CmdStatus:
		m.search.SetStatus("CENTIPEDE STATUS\n\nServices initialized: " + fmt.Sprintf("%v", m.services != nil) + "\nLogging disabled for TUI mode\nTUI functioning properly")
		return m, nil
	}

	return m, nil
}

type executeResultMsg struct {
	results []*search.SearchResult
	err     error
}

type aiResultMsg struct {
	response string
	err      error
}

type indexResultMsg struct {
	message string
	err     error
}

type statusResultMsg struct {
	message string
	err     error
}

func (m *MainModel) getServiceField(fieldName string) interface{} {
	if m.services == nil {
		return nil
	}
	
	servicesValue := reflect.ValueOf(m.services)
	if servicesValue.Kind() == reflect.Ptr {
		servicesValue = servicesValue.Elem()
	}
	
	field := servicesValue.FieldByName(fieldName)
	if !field.IsValid() || field.IsNil() {
		return nil
	}
	
	return field.Interface()
}

func (m *MainModel) performSearch(query string) tea.Cmd {
	return func() tea.Msg {
		indexer := m.getServiceField("Indexer")
		store := m.getServiceField("Store")
		config := m.getServiceField("Config")
		
		if indexer == nil || store == nil || config == nil {
			return executeResultMsg{
				results: nil,
				err:     fmt.Errorf("services not properly initialized: indexer=%v, store=%v, config=%v", 
					indexer != nil, store != nil, config != nil),
			}
		}
		
		// Get the Search and Scoring configs from the Config
		configValue := reflect.ValueOf(config)
		if configValue.Kind() == reflect.Ptr {
			configValue = configValue.Elem()
		}
		
		searchConfigField := configValue.FieldByName("Search")
		scoringConfigField := configValue.FieldByName("Scoring")
		
		if !searchConfigField.IsValid() || !scoringConfigField.IsValid() {
			return executeResultMsg{
				results: nil,
				err:     fmt.Errorf("config fields not found"),
			}
		}

		searchConfig := searchConfigField.Interface()
		scoringConfig := scoringConfigField.Interface()

		// Call the search function using reflection
		searchFunc := reflect.ValueOf(search.PerformIntelligentSearch)
		args := []reflect.Value{
			reflect.ValueOf(indexer),
			reflect.ValueOf(store),
			reflect.ValueOf(query),
			reflect.ValueOf(searchConfig),
			reflect.ValueOf(scoringConfig),
		}

		results := searchFunc.Call(args)
		if len(results) != 2 {
			return executeResultMsg{
				results: nil,
				err:     fmt.Errorf("unexpected search function return"),
			}
		}

		var err error
		if !results[1].IsNil() {
			err = results[1].Interface().(error)
		}

		var searchResults []*search.SearchResult
		if !results[0].IsNil() {
			searchResults = results[0].Interface().([]*search.SearchResult)
		}

		return executeResultMsg{
			results: searchResults,
			err:     err,
		}
	}
}


func (m *MainModel) performAsk(question string) tea.Cmd {
	return func() tea.Msg {
		indexer := m.getServiceField("Indexer")
		store := m.getServiceField("Store")
		config := m.getServiceField("Config")
		
		if indexer == nil || store == nil || config == nil {
			return aiResultMsg{
				response: "",
				err:      fmt.Errorf("services not properly initialized"),
			}
		}

		// Get the Ask and Scoring configs
		configValue := reflect.ValueOf(config)
		if configValue.Kind() == reflect.Ptr {
			configValue = configValue.Elem()
		}
		
		askConfigField := configValue.FieldByName("Ask")
		scoringConfigField := configValue.FieldByName("Scoring")
		aiConfigField := configValue.FieldByName("AI")
		
		if !askConfigField.IsValid() || !scoringConfigField.IsValid() || !aiConfigField.IsValid() {
			return aiResultMsg{
				response: "",
				err:      fmt.Errorf("config fields not found"),
			}
		}

		askConfig := askConfigField.Interface()
		scoringConfig := scoringConfigField.Interface()
		aiConfig := aiConfigField.Interface()

		// Call the ask search function
		askSearchFunc := reflect.ValueOf(search.PerformAskSearch)
		searchArgs := []reflect.Value{
			reflect.ValueOf(indexer),
			reflect.ValueOf(store),
			reflect.ValueOf(question),
			reflect.ValueOf(askConfig),
			reflect.ValueOf(scoringConfig),
		}

		searchResults := askSearchFunc.Call(searchArgs)
		if len(searchResults) != 2 || !searchResults[1].IsNil() {
			var err error
			if len(searchResults) > 1 && !searchResults[1].IsNil() {
				err = searchResults[1].Interface().(error)
			}
			return aiResultMsg{
				response: "",
				err:      fmt.Errorf("failed to find relevant context: %w", err),
			}
		}

		results := searchResults[0].Interface().([]*search.SearchResult)
		prompt := m.buildPrompt(question, results)
		
		ctx := context.Background()
		geminiFunc := reflect.ValueOf(ai.CreateGeminiClient)
		geminiArgs := []reflect.Value{
			reflect.ValueOf(ctx),
			reflect.ValueOf(aiConfig),
		}
		
		geminiResults := geminiFunc.Call(geminiArgs)
		if len(geminiResults) != 2 || !geminiResults[1].IsNil() {
			var err error
			if len(geminiResults) > 1 && !geminiResults[1].IsNil() {
				err = geminiResults[1].Interface().(error)
			}
			return aiResultMsg{
				response: "",
				err:      fmt.Errorf("failed to create AI client: %w", err),
			}
		}

		gemini := geminiResults[0].Interface()
		
		// Call GenerateContent method on the gemini client
		geminiValue := reflect.ValueOf(gemini)
		generateMethod := geminiValue.MethodByName("GenerateContent")
		
		contentArgs := []reflect.Value{
			reflect.ValueOf(ctx),
			reflect.ValueOf(prompt),
		}
		
		contentResults := generateMethod.Call(contentArgs)
		if len(contentResults) != 2 || !contentResults[1].IsNil() {
			var err error
			if len(contentResults) > 1 && !contentResults[1].IsNil() {
				err = contentResults[1].Interface().(error)
			}
			return aiResultMsg{
				response: "",
				err:      fmt.Errorf("failed to get AI response: %w", err),
			}
		}

		answer := contentResults[0].Interface().(string)

		return aiResultMsg{
			response: answer,
			err:      nil,
		}
	}
}

func (m *MainModel) performIndex() tea.Cmd {
	return func() tea.Msg {
		config := m.getServiceField("Config")
		store := m.getServiceField("Store") 
		indexer := m.getServiceField("Indexer")
		
		if config == nil || store == nil || indexer == nil {
			return indexResultMsg{
				message: "",
				err:     fmt.Errorf("services not properly initialized"),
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

		// Call engine.CreateIndexerEngine using reflection
		engineFunc := reflect.ValueOf(engine.CreateIndexerEngine)
		engineArgs := []reflect.Value{
			reflect.ValueOf(config),
			reflect.ValueOf(store),
			reflect.ValueOf(indexer),
		}
		
		engineResults := engineFunc.Call(engineArgs)
		if len(engineResults) != 1 {
			return indexResultMsg{
				message: "",
				err:     fmt.Errorf("failed to create indexer engine"),
			}
		}

		indexerEngine := engineResults[0].Interface()
		
		// Call Run method on the engine
		engineValue := reflect.ValueOf(indexerEngine)
		runMethod := engineValue.MethodByName("Run")
		
		runArgs := []reflect.Value{reflect.ValueOf(absPath)}
		runResults := runMethod.Call(runArgs)
		
		if len(runResults) != 1 || !runResults[0].IsNil() {
			var err error
			if len(runResults) > 0 && !runResults[0].IsNil() {
				err = runResults[0].Interface().(error)
			}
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

func (m *MainModel) performStatus() tea.Cmd {
	return func() tea.Msg {
		return statusResultMsg{
			message: "CENTIPEDE STATUS\n\nTest status - services available: " + fmt.Sprintf("%v", m.services != nil),
			err:     nil,
		}
	}
}

func (m *MainModel) buildPrompt(question string, results []*search.SearchResult) string {
	if len(results) == 0 {
		return fmt.Sprintf("Question: %s\n\nNo relevant code found in the codebase.", question)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Question: %s\n\n", question))
	sb.WriteString("I have found relevant code snippets from the codebase. Please use these to answer the question.\n\n")

	for i, result := range results {
		sb.WriteString(fmt.Sprintf("### Result %d (Score: %.2f):\n", i+1, result.Score))
		sb.WriteString(fmt.Sprintf("**File:** %s\n", result.Chunk.GetFilePath()))
		sb.WriteString(fmt.Sprintf("**Content:**\n```\n%s\n```\n\n", result.Chunk.GetContent()))
	}

	sb.WriteString("Based on the above code snippets, please provide a comprehensive answer to the question.")
	return sb.String()
}