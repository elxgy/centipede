package styles

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	chromastyles "github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/elxgy/centipede/internal/crawler"
	"github.com/mattn/go-runewidth"
)

var syntaxStyle = chromastyles.Get("doom-one")

func truncateLine(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return s
	}
	if runewidth.StringWidth(s) <= maxWidth {
		return s
	}
	return runewidth.Truncate(s, maxWidth, "")
}

func HighlightCodeWithWidth(code, language string, width int) string {
	if code == "" {
		return ""
	}

	lines := strings.Split(code, "\n")
	for i, line := range lines {
		lines[i] = truncateLine(line, width)
	}
	code = strings.Join(lines, "\n")

	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Analyse(code)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}

	lexer = chroma.Coalesce(lexer)

	formatter := formatters.Get("terminal256")
	if formatter == nil {
		return code
	}

	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		return code
	}

	var buf bytes.Buffer
	err = formatter.Format(&buf, syntaxStyle, iterator)
	if err != nil {
		return code
	}

	highlighted := buf.String()
	lines = strings.Split(highlighted, "\n")
	var result strings.Builder

	for i, line := range lines {
		if i == len(lines)-1 && line == "" {
			break
		}
		if strings.TrimSpace(line) == "" {
			line = " "
		}
		styledLine := lipgloss.NewStyle().
			Background(DarkGrey).
			Foreground(LightGrey).
			Width(width).
			Render(line)
		result.WriteString(styledLine)
		if i < len(lines)-1 {
			result.WriteString("\n")
		}
	}

	return result.String()
}

func GetLanguageFromPath(filePath string) string {
	ext := ""
	if dotIndex := strings.LastIndex(filePath, "."); dotIndex != -1 {
		ext = filePath[dotIndex:]
	}

	lang, ok := crawler.GetLanguageFromExtension(ext)
	if !ok {
		return ""
	}
	return lang
}

func FormatCodeWithLineNumbersAndWidth(code, language string, width int) string {
	highlighted := HighlightCodeWithWidth(code, language, width-10)
	lines := strings.Split(highlighted, "\n")

	var formatted strings.Builder
	for i, line := range lines {
		if i == len(lines)-1 && line == "" {
			break
		}
		lineNumStr := strconv.Itoa(i + 1)
		lineNum := HelpStyle.Render(strings.Repeat(" ", 4-len(lineNumStr)) + lineNumStr + " │ ")

		if strings.TrimSpace(line) == "" {
			line = lipgloss.NewStyle().
				Background(DarkGrey).
				Foreground(LightGrey).
				Width(width - 10).
				Render(" ")
		}

		formatted.WriteString(lineNum + line + "\n")
	}

	return CodeStyle.Width(width).Render(formatted.String())
}

func WrapText(text string, width int) string {
	if width <= 0 {
		return text
	}

	lines := strings.Split(text, "\n")
	var wrappedLines []string

	for _, line := range lines {
		if len(line) <= width {
			wrappedLines = append(wrappedLines, line)
			continue
		}

		words := strings.Fields(line)
		if len(words) == 0 {
			wrappedLines = append(wrappedLines, line)
			continue
		}

		var currentLine strings.Builder
		for _, word := range words {
			if currentLine.Len() > 0 && currentLine.Len()+1+len(word) > width {
				wrappedLines = append(wrappedLines, currentLine.String())
				currentLine.Reset()
			}

			if currentLine.Len() > 0 {
				currentLine.WriteString(" ")
			}
			currentLine.WriteString(word)
		}

		if currentLine.Len() > 0 {
			wrappedLines = append(wrappedLines, currentLine.String())
		}
	}

	return strings.Join(wrappedLines, "\n")
}
