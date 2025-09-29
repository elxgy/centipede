package ask

import (
	"fmt"
	"strings"

	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/internal/indexer"
	"github.com/elxgy/centipede/internal/search"
	"github.com/elxgy/centipede/internal/storage"
	"github.com/elxgy/centipede/pkg/types"
)

func FindRelevantContext(idx indexer.Indexer, store storage.Storage, question string, askCfg config.AskConfig, scoringCfg config.ScoringConfig) ([]*search.SearchResult, error) {
	searchResults, err := search.PerformAskSearch(idx, store, question, askCfg, scoringCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to perform ask search: %w", err)
	}

	if len(searchResults) < 3 && askCfg.EnableSemanticExpansion {
		askScoringCfg := search.AskScoringConfig{Ask: askCfg, Scoring: scoringCfg}
		expandedResults, err := search.PerformSemanticSearch(idx, store, question, askScoringCfg, askCfg.MaxResults, askCfg.SemanticExpansionLimit, askCfg.TermMinLength)
		if err == nil {
			searchResults = append(searchResults, expandedResults...)
		}
	}

	if askCfg.EnableArchitecturalSearch && isArchitecturalQuestion(question) && len(searchResults) < 5 {
		askScoringCfg := search.AskScoringConfig{Ask: askCfg, Scoring: scoringCfg}
		overviewResults, err := search.PerformArchitecturalSearch(idx, store, askScoringCfg, askCfg.MaxResults, askCfg.ArchitecturalSearchLimit, askCfg.TermMinLength)
		if err == nil {
			searchResults = append(searchResults, overviewResults...)
		}
	}

	return enrichResults(searchResults, store)
}

func BuildPrompt(question string, results []*search.SearchResult) string {
	if len(results) == 0 {
		return fmt.Sprintf("Question: %s\n\nNo relevant code found in the codebase.", question)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Question: %s\n\n", question))
	sb.WriteString("I have found relevant code snippets from the codebase. Please use these to answer the question.\n\n")

	for i, result := range results {
		sb.WriteString(fmt.Sprintf("### Result %d (Score: %.2f):\n", i+1, result.Score))

		if result.AttachedContext != nil {
			ctxChunk, ok := result.AttachedContext.(*types.ContextChunk)
			if ok {
				sb.WriteString(fmt.Sprintf("**File Context:** %s\n", ctxChunk.FilePath))
				if len(ctxChunk.Imports) > 0 {
					sb.WriteString(fmt.Sprintf("**Imports:** `[%s]`\n", strings.Join(ctxChunk.Imports, ", ")))
				}
				sb.WriteString("\n")
			}
		}

		switch chunk := result.Chunk.(type) {
		case *types.CodeChunk:
			sb.WriteString(fmt.Sprintf("**File:** %s\n", chunk.FilePath))
			sb.WriteString(fmt.Sprintf("**Function:** %s\n", chunk.FuncName))
			sb.WriteString(fmt.Sprintf("**Lines:** %d-%d\n\n", chunk.StartLine, chunk.EndLine))
			sb.WriteString("```" + chunk.Language + "\n")
			sb.WriteString(chunk.Content)
			sb.WriteString("\n```\n\n")
		case *types.ContextChunk:
			sb.WriteString(fmt.Sprintf("**File:** %s\n\n", chunk.FilePath))
			sb.WriteString("```" + chunk.Language + "\n")
			sb.WriteString(chunk.Content)
			sb.WriteString("\n```\n\n")
		}
	}

	sb.WriteString("---\n\n")
	sb.WriteString("Please provide a comprehensive answer to the original question based on the provided context. ")
	sb.WriteString("Consider the relationships between functions and how they work together. ")
	sb.WriteString(fmt.Sprintf("Question: %s", question))

	return sb.String()
}

func isArchitecturalQuestion(question string) bool {
	architecturalKeywords := []string{
		"architecture", "structure", "design", "overview", "how does it work",
		"components", "modules", "organization", "system", "flow", "process",
		"interact", "relationship", "pattern", "approach", "implementation",
	}

	questionLower := strings.ToLower(question)
	for _, keyword := range architecturalKeywords {
		if strings.Contains(questionLower, keyword) {
			return true
		}
	}
	return false
}

func enrichResults(results []*search.SearchResult, store storage.Storage) ([]*search.SearchResult, error) {
	err := search.EnrichSearchResults(results, store)
	return results, err
}