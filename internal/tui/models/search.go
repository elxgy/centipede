package models

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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

type resultListItem struct {
	title  string
	desc   string
	result *search.SearchResult
}

func (i resultListItem) Title() string       { return i.title }
func (i resultListItem) Description() string { return i.desc }
func (i resultListItem) FilterValue() string { return i.title + " " + i.desc }

type SearchModel struct {
	results         []*search.SearchResult
	list            list.Model
	detail          viewport.Model
	loading         bool
	error           string
	aiResponse      string
	successMessage  string
	statusMessage   string
	currentContent  ContentType
	previousContent ContentType
	isShowingHelp   bool
	paneFocus       focusMode
	splitHorizontal bool
	width           int
	height          int
}

func clampMin(v, min int) int {
	if v < min {
		return min
	}
	return v
}

func NewSearchModel() *SearchModel {
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	l.SetShowTitle(false)
	l.SetShowFilter(false)
	l.SetFilteringEnabled(false)
	l.SetShowStatusBar(false)
	l.SetShowPagination(false)
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()

	detail := viewport.New(80, 20)

	return &SearchModel{
		results:         make([]*search.SearchResult, 0),
		list:            l,
		detail:          detail,
		currentContent:  ContentEmpty,
		previousContent: ContentEmpty,
		isShowingHelp:   false,
		paneFocus:       focusInput,
		splitHorizontal: true,
		width:           80,
		height:          20,
	}
}

func (m *SearchModel) Init() tea.Cmd {
	return nil
}

func (m *SearchModel) Update(msg tea.Msg) (*SearchModel, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" && m.currentContent == ContentError {
		m.error = ""
		m.currentContent = ContentEmpty
		m.detail.SetContent(styles.HelpStyle.Render("No results to display. Try searching for something!"))
		return m, nil
	}

	if m.isShowingHelp {
		var cmd tea.Cmd
		m.detail, cmd = m.detail.Update(msg)
		return m, cmd
	}

	if m.currentContent != ContentSearch || len(m.results) == 0 {
		var cmd tea.Cmd
		m.detail, cmd = m.detail.Update(msg)
		return m, cmd
	}

	switch m.paneFocus {
	case focusResults:
		prev := m.list.Index()
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		if m.list.Index() != prev {
			m.updateDetailFromSelected()
		}
		return m, cmd
	case focusDetails:
		var cmd tea.Cmd
		m.detail, cmd = m.detail.Update(msg)
		return m, cmd
	default:
		if _, ok := msg.(tea.MouseMsg); ok {
			var cmd tea.Cmd
			m.detail, cmd = m.detail.Update(msg)
			return m, cmd
		}
	}

	return m, nil
}

func (m *SearchModel) View() string {
	m.updateViewportContent()

	if m.currentContent != ContentSearch || len(m.results) == 0 || m.isShowingHelp {
		return m.singlePanelView()
	}

	listFocused := m.paneFocus == focusResults
	detailFocused := m.paneFocus == focusDetails
	listPane := styles.SearchListPanelStyle(listFocused).Render(m.list.View())
	detailPane := styles.SearchDetailPanelStyle(detailFocused).Render(m.detail.View())

	if m.splitHorizontal {
		return lipgloss.JoinHorizontal(lipgloss.Top, listPane, " ", detailPane)
	}
	return lipgloss.JoinVertical(lipgloss.Left, listPane, detailPane)
}

func (m *SearchModel) singlePanelView() string {
	focused := m.paneFocus != focusInput
	return styles.SearchDetailPanelStyle(focused).Render(m.detail.View())
}

func (m *SearchModel) updateViewportContent() {
	if m.isShowingHelp {
		return
	}
	switch {
	case m.loading:
		m.detail.SetContent(styles.RenderLoadingWithSpinner("Loading..."))
	case m.error != "":
		m.detail.SetContent(styles.ErrorStyle.Render("Error: " + m.error))
	case m.successMessage != "":
		m.detail.SetContent(styles.SuccessStyle.Render(m.successMessage))
	case m.statusMessage != "":
		m.detail.SetContent(styles.HelpStyle.Render(m.statusMessage))
	case m.aiResponse != "":
		return
	case m.currentContent == ContentSearch && len(m.results) > 0:
		return
	default:
		m.detail.SetContent(styles.HelpStyle.Render("No results to display. Try searching for something!"))
	}
}

func (m *SearchModel) clearState() {
	m.loading = false
	m.error = ""
	m.aiResponse = ""
	m.successMessage = ""
	m.statusMessage = ""
	m.results = nil
	_ = m.list.SetItems([]list.Item{})
	m.list.Select(0)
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

	items := make([]list.Item, 0, len(results))
	for _, r := range results {
		items = append(items, newResultListItem(r))
	}
	_ = m.list.SetItems(items)
	m.list.Select(0)
	m.setSplitSizes()
	m.updateDetailFromSelected()
}

func (m *SearchModel) SetAIResponse(response string) {
	m.transitionContent(ContentAI)
	m.aiResponse = response
	m.detail.SetContent(styles.RenderMarkdown(response, clampMin(m.detail.Width-2, 1)))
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
	frameWidth, frameHeight := styles.SearchDetailPanelStyle(true).GetFrameSize()
	contentWidth := clampMin(m.width-frameWidth, 1)
	contentHeight := clampMin(m.height-frameHeight, 1)
	m.detail.Width = contentWidth
	m.detail.Height = contentHeight
	styled := styles.HelpStyle.Render(helpText)
	wrapped := lipgloss.NewStyle().Width(contentWidth).MaxWidth(contentWidth).Render(styled)
	m.detail.SetContent(wrapped)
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
			m.setSplitSizes()
			m.updateDetailFromSelected()
		}
	case ContentAI:
		if m.aiResponse != "" {
			m.detail.SetContent(styles.RenderMarkdown(m.aiResponse, clampMin(m.detail.Width-2, 1)))
		}
	case ContentError, ContentSuccess, ContentStatus, ContentLoading:
		return
	}
}

func (m *SearchModel) HasSearchResults() bool {
	return m.currentContent == ContentSearch && len(m.results) > 0
}

func (m *SearchModel) SetPaneFocus(mode focusMode) {
	m.paneFocus = mode
}

func (m *SearchModel) SetSize(width, height int) {
	m.width = clampMin(width, 1)
	m.height = clampMin(height, 1)
	m.splitHorizontal = m.width >= 96

	if m.isShowingHelp {
		return
	}
	if m.currentContent == ContentSearch && len(m.results) > 0 {
		m.setSplitSizes()
		m.updateDetailFromSelected()
		return
	}

	frameWidth, frameHeight := styles.SearchDetailPanelStyle(true).GetFrameSize()
	m.detail.Width = clampMin(m.width-frameWidth, 1)
	m.detail.Height = clampMin(m.height-frameHeight, 1)
}

func (m *SearchModel) setSplitSizes() {
	const sep = 1
	if m.splitHorizontal {
		total := clampMin(m.width, 1)
		listW := total / 3
		if listW < 24 {
			listW = 24
		}
		if listW > total-20-sep {
			listW = clampMin(total-20-sep, 1)
		}
		detailW := clampMin(total-listW-sep, 1)
		if listW+detailW+sep > total {
			detailW = clampMin(total-listW-sep, 1)
		}
		m.applyListArea(listW, m.height)
		m.applyDetailArea(detailW, m.height)
		return
	}

	total := clampMin(m.height, 1)
	listH := total / 3
	if listH < 5 {
		listH = 5
	}
	if listH > total-6-sep {
		listH = clampMin(total-6-sep, 1)
	}
	detailH := clampMin(total-listH-sep, 1)
	if listH+detailH+sep > total {
		detailH = clampMin(total-listH-sep, 1)
	}
	m.applyListArea(m.width, listH)
	m.applyDetailArea(m.width, detailH)
}

func (m *SearchModel) applyListArea(width, height int) {
	frameWidth, frameHeight := styles.SearchListPanelStyle(true).GetFrameSize()
	innerW := clampMin(width-frameWidth, 1)
	innerH := clampMin(height-frameHeight, 1)
	m.list.SetSize(innerW, innerH)
}

func (m *SearchModel) applyDetailArea(width, height int) {
	frameWidth, frameHeight := styles.SearchDetailPanelStyle(true).GetFrameSize()
	m.detail.Width = clampMin(width-frameWidth, 1)
	m.detail.Height = clampMin(height-frameHeight, 1)
}

func (m *SearchModel) updateDetailFromSelected() {
	if len(m.results) == 0 {
		m.detail.SetContent(styles.HelpStyle.Render("No results to display. Try searching for something!"))
		return
	}

	selected, ok := m.list.SelectedItem().(resultListItem)
	if !ok || selected.result == nil {
		m.detail.SetContent(styles.HelpStyle.Render("No result selected."))
		return
	}

	content := m.formatSingleResult(selected.result)
	nav := styles.HelpStyle.Render(fmt.Sprintf("[%d/%d] Ctrl+J list | Ctrl+L details | Ctrl+K command", m.list.Index()+1, len(m.results)))
	m.detail.SetContent(nav + "\n\n" + content)
}

func newResultListItem(r *search.SearchResult) resultListItem {
	title := "Context"
	desc := fmt.Sprintf("Score %.2f", r.Score)
	switch chunk := r.Chunk.(type) {
	case *types.CodeChunk:
		if chunk.FuncName != "" {
			title = chunk.FuncName
		} else {
			title = "Code"
		}
		desc = fmt.Sprintf("%s:%d-%d (%.2f)", chunk.FilePath, chunk.StartLine, chunk.EndLine, r.Score)
	case *types.ContextChunk:
		title = "File Context"
		desc = fmt.Sprintf("%s (%.2f)", chunk.FilePath, r.Score)
	}
	return resultListItem{
		title:  title,
		desc:   desc,
		result: r,
	}
}

func (m *SearchModel) formatSingleResult(result *search.SearchResult) string {
	codeWidth := clampMin(m.detail.Width-2, 1)

	var content strings.Builder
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

	return content.String()
}
