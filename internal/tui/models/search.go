package models

import (
	"fmt"
	"strconv"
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
		results:        make([]*search.SearchResult, 0),
		viewport:       vp,
		loading:        false,
		error:          "",
		aiResponse:     "",
		successMessage: "",
		statusMessage:  "",
		contentType:    "empty",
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
		loadingMsg := styles.RenderLoadingWithSpinner("Loading...")
		m.viewport.SetContent(loadingMsg)
		return m.viewport.View()
	}

	if m.error != "" {
		errorMsg := styles.ErrorStyle.Render("Error: " + m.error)
		m.viewport.SetContent(errorMsg)
		return m.viewport.View()
	}

	if m.successMessage != "" {
		successMsg := styles.SuccessStyle.Render(m.successMessage)
		m.viewport.SetContent(successMsg)
		return m.viewport.View()
	}

	if m.statusMessage != "" {
		statusMsg := styles.HelpStyle.Render(m.statusMessage)
		m.viewport.SetContent(statusMsg)
		return m.viewport.View()
	}

	if m.aiResponse != "" {
		return m.viewport.View()
	}

	if m.contentType == "search" && len(m.results) > 0 {
		return m.viewport.View()
	}

	defaultMsg := styles.HelpStyle.Render("No results to display. Try searching for something!")
	m.viewport.SetContent(defaultMsg)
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
	
	wrappedResponse := styles.WrapText(response, m.viewport.Width-4)
	m.viewport.SetContent(wrappedResponse)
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
		m.contentType = "loading"
	}
}

func (m *SearchModel) SetError(err string) {
	m.error = err
	m.loading = false
	m.aiResponse = ""
	m.successMessage = ""
	m.statusMessage = ""
	m.contentType = "error"
}

func (m *SearchModel) SetSize(width, height int) {
	m.viewport.Width = width
	m.viewport.Height = height
	
	switch m.contentType {
	case "ai":
		if m.aiResponse != "" {
			wrappedResponse := styles.WrapText(m.aiResponse, width-4)
			m.viewport.SetContent(wrappedResponse)
		}
	case "search":
		if len(m.results) > 0 {
			content := m.formatResults(m.results)
			m.viewport.SetContent(content)
		}
	}
}

func (m *SearchModel) formatResults(results []*search.SearchResult) string {
	if len(results) == 0 {
		return ""
	}

	var content strings.Builder
	content.Grow(len(results) * 512)
	
	codeWidth := m.viewport.Width - 4
	if codeWidth < 40 {
		codeWidth = 40
	}
	
	for i, result := range results {
		if i > 0 {
			content.WriteString("\n\n")
		}
		
		content.WriteString("--------------------------------------------------\n")
		content.WriteString("Relevance: ")
		relevanceStr := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", result.Score), "0"), ".")
		content.WriteString(relevanceStr)
		content.WriteString("\n")

		switch chunk := result.Chunk.(type) {
		case *types.CodeChunk:
			content.WriteString("File: ")
			content.WriteString(chunk.FilePath)
			content.WriteString("\nFunction: ")
			content.WriteString(chunk.FuncName)
			content.WriteString("\nLines: ")
			content.WriteString(strconv.Itoa(chunk.StartLine))
			content.WriteString("-")
			content.WriteString(strconv.Itoa(chunk.EndLine))
			content.WriteString("\n--------------------------------------------------\n")
			styledCode := styles.FormatCodeWithLineNumbersAndWidth(chunk.Content, styles.GetLanguageFromPath(chunk.FilePath), codeWidth)
			content.WriteString(styledCode)
		case *types.ContextChunk:
			content.WriteString("File: ")
			content.WriteString(chunk.FilePath)
			content.WriteString("\nType: File Context\n--------------------------------------------------\n")
			styledCode := styles.FormatCodeWithLineNumbersAndWidth(chunk.Content, styles.GetLanguageFromPath(chunk.FilePath), codeWidth)
			content.WriteString(styledCode)
		}
	}

	return content.String()
}


