package output

import (
	"fmt"
	"strings"

	"github.com/elxgy/centipede/internal/search"
	"github.com/elxgy/centipede/pkg/types"
)

type Format int

const (
	FormatConsole Format = iota
	FormatMarkdown
)

type ResultFormatter struct {
	format      Format
	withContext bool
}

func NewResultFormatter(format Format, withContext bool) *ResultFormatter {
	return &ResultFormatter{
		format:      format,
		withContext: withContext,
	}
}

func (f *ResultFormatter) FormatSearchResults(results []*search.SearchResult) string {
	if len(results) == 0 {
		return ""
	}

	capacity := len(results) * 300
	var output strings.Builder
	output.Grow(capacity)

	for i, result := range results {
		if f.format == FormatMarkdown {
			output.WriteString(fmt.Sprintf("### Result %d (Score: %.2f):\n", i+1, result.Score))

			if result.AttachedContext != nil {
				if ctxChunk, ok := result.AttachedContext.(*types.ContextChunk); ok {
					output.WriteString("**File Context:** ")
					output.WriteString(ctxChunk.FilePath)
					output.WriteString("\n")

					if len(ctxChunk.Imports) > 0 {
						output.WriteString("**Imports:** `[")
						output.WriteString(strings.Join(ctxChunk.Imports, ", "))
						output.WriteString("]`\n")
					}
					output.WriteString("\n")
				}
			}
		}

		f.formatSingleResult(&output, result)

		if f.format == FormatMarkdown && len(result.CalledChunks) > 0 {
			output.WriteString("\n**Called functions:**\n\n")
			for _, called := range result.CalledChunks {
				if cc, ok := called.(*types.CodeChunk); ok {
					output.WriteString("**")
					output.WriteString(cc.FuncName)
					output.WriteString("** in ")
					output.WriteString(cc.FilePath)
					output.WriteString(":\n```")
					output.WriteString(cc.Language)
					output.WriteString("\n")
					output.WriteString(cc.Content)
					output.WriteString("\n```\n\n")
				}
			}
		}
		output.WriteString("\n")
	}

	return output.String()
}

func (f *ResultFormatter) formatSingleResult(output *strings.Builder, result *search.SearchResult) {
	switch f.format {
	case FormatConsole:
		f.formatConsoleResult(output, result)
	case FormatMarkdown:
		f.formatMarkdownResult(output, result)
	}
}

func (f *ResultFormatter) formatConsoleResult(output *strings.Builder, result *search.SearchResult) {
	output.WriteString("--------------------------------------------------\n")
	output.WriteString(fmt.Sprintf("Relevance: %.2f\n", result.Score))

	switch chunk := result.Chunk.(type) {
	case *types.CodeChunk:
		output.WriteString(fmt.Sprintf("File: %s\n", chunk.FilePath))
		output.WriteString(fmt.Sprintf("Function: %s\n", chunk.FuncName))
		output.WriteString(fmt.Sprintf("Lines: %d-%d\n", chunk.StartLine, chunk.EndLine))

		if f.withContext && result.AttachedContext != nil {
			if ctx, ok := result.AttachedContext.(*types.ContextChunk); ok {
				output.WriteString(fmt.Sprintf("Context Imports: %s\n", ctx.Imports))
			}
		}

		output.WriteString("--------------------------------------------------\n")
		output.WriteString(chunk.Content)

	case *types.ContextChunk:
		output.WriteString(fmt.Sprintf("File: %s\n", chunk.FilePath))
		output.WriteString("Type: File Context\n")
		output.WriteString("--------------------------------------------------\n")
		output.WriteString(chunk.Content)
	}
}

func (f *ResultFormatter) formatMarkdownResult(output *strings.Builder, result *search.SearchResult) {
	switch chunk := result.Chunk.(type) {
	case *types.CodeChunk:
		output.WriteString(fmt.Sprintf("**File:** %s\n", chunk.FilePath))
		output.WriteString(fmt.Sprintf("**Function:** %s\n", chunk.FuncName))
		output.WriteString(fmt.Sprintf("**Lines:** %d-%d\n\n", chunk.StartLine, chunk.EndLine))
		output.WriteString("```" + chunk.Language + "\n")
		output.WriteString(chunk.Content)
		output.WriteString("\n```\n\n")

	case *types.ContextChunk:
		output.WriteString(fmt.Sprintf("**File:** %s\n\n", chunk.FilePath))
		output.WriteString("```" + chunk.Language + "\n")
		output.WriteString(chunk.Content)
		output.WriteString("\n```\n\n")
	}
}
