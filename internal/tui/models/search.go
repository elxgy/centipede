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

type ContentType int

const (
	ContentEmpty ContentType = iota
	ContentSearch
	ContentAI
	ContentError
	ContentSuccess
	ContentStatus
	ContentLoading
	ContentHelp
)

type SearchModel struct {
	results         []*search.SearchResult
	viewport        viewport.Model
	loading         bool
	error           string
	aiResponse      string
	successMessage  string
	statusMessage   string
	currentContent  ContentType
	previousContent ContentType
	isShowingHelp   bool
}

func NewSearchModel() *SearchModel {
	vp := viewport.New(80, 20)
	vp.Style = styles.ResultsPanelStyle

	return &SearchModel{
		results:         make([]*search.SearchResult, 0),
		viewport:        vp,
		currentContent:  ContentEmpty,
		previousContent: ContentEmpty,
		isShowingHelp:   false,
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
	if m.isShowingHelp {
		return m.viewport.View()
	}

	m.updateViewportContent()
	return m.viewport.View()
}

func (m *SearchModel) updateViewportContent() {
	switch {
	case m.loading:
		m.viewport.SetContent(styles.RenderLoadingWithSpinner("Loading..."))
	case m.error != "":
		m.viewport.SetContent(styles.ErrorStyle.Render("Error: " + m.error))
	case m.successMessage != "":
		m.viewport.SetContent(styles.SuccessStyle.Render(m.successMessage))
	case m.statusMessage != "":
		m.viewport.SetContent(styles.HelpStyle.Render(m.statusMessage))
	case m.aiResponse != "":
		return
	case m.currentContent == ContentSearch && len(m.results) > 0:
		return
	default:
		m.viewport.SetContent(styles.HelpStyle.Render("No results to display. Try searching for something!"))
	}
}

func (m *SearchModel) clearState() {
	m.loading = false
	m.error = ""
	m.aiResponse = ""
	m.successMessage = ""
	m.statusMessage = ""
	m.results = nil
}

func (m *SearchModel) transitionContent(newContent ContentType) {
	if !m.isShowingHelp {
		m.previousContent = m.currentContent
	}
	m.currentContent = newContent
	m.isShowingHelp = false
	m.clearState()
}

func (m *SearchModel) SetResults(results []*search.SearchResult) {
	m.transitionContent(ContentSearch)
	m.results = results

	content := m.formatResults(results)
	m.viewport.SetContent(content)
}

func (m *SearchModel) SetAIResponse(response string) {
	m.transitionContent(ContentAI)
	m.aiResponse = response

	wrappedResponse := styles.WrapText(response, m.viewport.Width-4)
	m.viewport.SetContent(wrappedResponse)
}

func (m *SearchModel) SetSuccess(message string) {
	m.transitionContent(ContentSuccess)
	m.successMessage = message
}

func (m *SearchModel) SetStatus(message string) {
	m.transitionContent(ContentStatus)
	m.statusMessage = message
}

func (m *SearchModel) SetLoading(loading bool) {
	m.transitionContent(ContentLoading)
	m.loading = loading
}

func (m *SearchModel) SetError(err string) {
	m.transitionContent(ContentError)
	m.error = err
}

func (m *SearchModel) SetHelp(helpText string) {
	m.previousContent = m.currentContent
	m.isShowingHelp = true
	helpMsg := styles.HelpStyle.Render(helpText)
	m.viewport.SetContent(helpMsg)
}

func (m *SearchModel) RestoreFromHelp() {
	if !m.isShowingHelp {
		return
	}

	m.isShowingHelp = false
	m.currentContent = m.previousContent

	switch m.previousContent {
	case ContentSearch:
		if len(m.results) > 0 {
			content := m.formatResults(m.results)
			m.viewport.SetContent(content)
		}
	case ContentAI:
		if m.aiResponse != "" {
			wrappedResponse := styles.WrapText(m.aiResponse, m.viewport.Width-4)
			m.viewport.SetContent(wrappedResponse)
		}
	case ContentError, ContentSuccess, ContentStatus, ContentLoading:
		return
	}
}

func (m *SearchModel) SetSize(width, height int) {
	m.viewport.Width = width
	m.viewport.Height = height

	if m.isShowingHelp {
		return
	}

	switch m.currentContent {
	case ContentAI:
		if m.aiResponse != "" {
			wrappedResponse := styles.WrapText(m.aiResponse, width-4)
			m.viewport.SetContent(wrappedResponse)
		}
	case ContentSearch:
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
