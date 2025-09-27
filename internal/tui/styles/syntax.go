package styles

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	chromastyles "github.com/alecthomas/chroma/v2/styles"
)

var syntaxStyle = chromastyles.Get("monokai")

func HighlightCode(code, language string) string {
	if code == "" {
		return ""
	}

	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Analyse(code)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	
	lexer = chroma.Coalesce(lexer)

	formatter := formatters.Get("terminal16m")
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

	return buf.String()
}

func GetLanguageFromPath(filePath string) string {
	ext := ""
	if dotIndex := strings.LastIndex(filePath, "."); dotIndex != -1 {
		ext = filePath[dotIndex:]
	}

	switch ext {
	case ".go":
		return "go"
	case ".py":
		return "python"
	case ".js":
		return "javascript"
	case ".ts":
		return "typescript"
	case ".java":
		return "java"
	case ".c":
		return "c"
	case ".cpp", ".cc", ".cxx":
		return "cpp"
	case ".rs":
		return "rust"
	case ".rb":
		return "ruby"
	case ".php":
		return "php"
	case ".html":
		return "html"
	case ".css":
		return "css"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".xml":
		return "xml"
	case ".sh":
		return "bash"
	case ".sql":
		return "sql"
	case ".md":
		return "markdown"
	default:
		return ""
	}
}

func FormatCodeWithLineNumbers(code, language string) string {
	highlighted := HighlightCode(code, language)
	lines := strings.Split(highlighted, "\n")
	
	var formatted strings.Builder
	for i, line := range lines {
		if i == len(lines)-1 && line == "" {
			break
		}
		lineNumStr := strconv.Itoa(i + 1)
		lineNum := HelpStyle.Render(strings.Repeat(" ", 4-len(lineNumStr)) + lineNumStr + " │ ")
		formatted.WriteString(lineNum + line + "\n")
	}
	
	return CodeStyle.Render(formatted.String())
}