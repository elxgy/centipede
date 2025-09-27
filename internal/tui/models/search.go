package models

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/elxgy/centipede/internal/search"
	"github.com/elxgy/centipede/internal/tui/styles"
	"github.com/elxgy/centipede/pkg/types"
)

type SearchModel struct {
	results []*search.SearchResult
	viewport viewport.Model
	loading bool
	error string
	aiResponse string
	successMessage string
	statusMessage string
	contentType string
}

func NewSearchModel() *SearchModel {
	vp := viewport.New(80, 20)
	vp.Style = styles.ResultsPanelStyle

	return &SearchModel{
		results: []*search.SearchResult{},
		viewport: vp,
		loading: false,
		error: "",
		aiResponse: "",
		successMessage: "",
		statusMessage: "",
		contentType: "empty",
	}
}

func (m *SearchModel) Init() tea.Cmd {
	return nil
}

func (m *SearchModel) Update(msg tea.Msg) (*SearchModel, tea.Cmd) {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m *SearchModel) View() string {
	if m.loading {
		return styles.RenderLoadingWithSpinner("Loading...")
	}

	if m.error != "" {
		return styles.ErrorStyle.Render("Error: " + m.error)
	}

	if m.successMessage != "" {
		return styles.SuccessStyle.Render(m.successMessage)
	}

	if m.statusMessage != "" {
		return styles.HelpStyle.Render(m.statusMessage)
	}

	if m.aiResponse != "" {
		return m.viewport.View()
	}

	if len(m.results) == 0 {
		return styles.HelpStyle.Render("No results to display. Try searching for something!")
	}

	return m.viewport.View()
}

func (m *SearchModel) SetResults(results []*search.SearchResult) {
	m.results = results
	m.loading = false
	m.error = ""
	m.aiResponse = ""
	m.successMessage = ""
	m.statusMessage = ""
	m.contentType = "search"
	
	content := m.formatResults(results)
	m.viewport.SetContent(content)
}

func (m *SearchModel) SetAIResponse(response string) {
	m.aiResponse = response
	m.loading = false
	m.error = ""
	m.results = nil
	m.successMessage = ""
	m.statusMessage = ""
	m.contentType = "ai"
	
	m.viewport.SetContent(response)
}

func (m *SearchModel) SetSuccess(message string) {
	m.successMessage = message
	m.loading = false
	m.error = ""
	m.results = nil
	m.aiResponse = ""
	m.statusMessage = ""
	m.contentType = "success"
}

func (m *SearchModel) SetStatus(message string) {
	m.statusMessage = message
	m.loading = false
	m.error = ""
	m.results = nil
	m.aiResponse = ""
	m.successMessage = ""
	m.contentType = "status"
}

func (m *SearchModel) SetLoading(loading bool) {
	m.loading = loading
	if loading {
		m.error = ""
		m.aiResponse = ""
		m.successMessage = ""
		m.statusMessage = ""
	}
}

func (m *SearchModel) SetError(err string) {
	m.error = err
	m.loading = false
	m.aiResponse = ""
	m.successMessage = ""
	m.statusMessage = ""
}

func (m *SearchModel) SetSize(width, height int) {
	m.viewport.Width = width
	m.viewport.Height = height
}

func (m *SearchModel) formatResults(results []*search.SearchResult) string {
	if len(results) == 0 {
		return ""
	}

	var content strings.Builder
	
	for i, result := range results {
		if i > 0 {
			content.WriteString("\n" + strings.Repeat("─", 80) + "\n\n")
		}

		relevanceBar := m.formatRelevanceBar(result.Score)
		content.WriteString(fmt.Sprintf("Relevance: %.2f %s\n", result.Score, relevanceBar))

		switch chunk := result.Chunk.(type) {
		case *types.CodeChunk:
			content.WriteString(fmt.Sprintf("File: %s\n", chunk.FilePath))
			content.WriteString(fmt.Sprintf("Function: %s\n", chunk.FuncName))
			content.WriteString(fmt.Sprintf("Lines: %d-%d\n", chunk.StartLine, chunk.EndLine))
			content.WriteString("\n")
			content.WriteString(m.formatCode(chunk.Content, chunk.FilePath))
		case *types.ContextChunk:
			content.WriteString(fmt.Sprintf("File: %s\n", chunk.FilePath))
			content.WriteString("Type: File Context\n")
			content.WriteString("\n")
			content.WriteString(m.formatCode(chunk.Content, chunk.FilePath))
		}
		content.WriteString("\n")
	}

	return content.String()
}

func (m *SearchModel) formatRelevanceBar(score float64) string {
	width := 20
	filled := int(score * float64(width))
	if filled > width {
		filled = width
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return styles.PromptStyle.Render("[" + bar + "]")
}

func (m *SearchModel) formatCode(code string, filePath string) string {
	language := styles.GetLanguageFromPath(filePath)
	return styles.FormatCodeWithLineNumbers(code, language)
}