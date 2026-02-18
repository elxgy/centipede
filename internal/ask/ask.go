package ask

import (
	"fmt"
	"strings"

	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/internal/indexer"
	"github.com/elxgy/centipede/internal/output"
	"github.com/elxgy/centipede/internal/search"
	"github.com/elxgy/centipede/internal/storage"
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

	return enrichResults(searchResults, store, askCfg)
}

func BuildPrompt(question string, results []*search.SearchResult) string {
	if len(results) == 0 {
		return "Question: " + question + "\n\nNo relevant code found in the codebase."
	}

	// Pre-calculate capacity for better performance
	capacity := 500 + len(question) + len(results)*200
	var sb strings.Builder
	sb.Grow(capacity)

	sb.WriteString("You are a code analysis assistant helping developers understand their codebase.\n\n")

	if isArchitecturalQuestion(question) {
		sb.WriteString("The following question appears to be about code architecture or system design. ")
		sb.WriteString("Focus on high-level patterns, component interactions, and overall structure.\n\n")
	}

	sb.WriteString("Code Context:\n")

	formatter := output.NewResultFormatter(output.FormatMarkdown, true)
	sb.WriteString(formatter.FormatSearchResults(results))

	sb.WriteString("---\n\nPlease provide a comprehensive answer based on the provided context. ")
	sb.WriteString("Consider the relationships between functions and how they work together. ")
	sb.WriteString("Question: ")
	sb.WriteString(question)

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

func enrichResults(results []*search.SearchResult, store storage.Storage, askCfg config.AskConfig) ([]*search.SearchResult, error) {
	opts := search.EnrichmentOptions{
		IncludeCalledFunctions: askCfg.IncludeCalledFunctions,
		MaxCalledFunctions:     askCfg.MaxCalledFunctions,
		MaxTotalContextChunks:  askCfg.MaxTotalContextChunks,
	}
	err := search.EnrichSearchResults(results, store, opts)
	return results, err
}
