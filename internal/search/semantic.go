package search

import (
	"strings"

	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
	"github.com/Cabritto-Corps/centipede/pkg/types"
)

func PerformSemanticSearch(idx indexer.Indexer, store storage.Storage, question string, cfg ScoringConfig, maxResults int, semanticExpansionLimit int, termMinLength int) ([]*SearchResult, error) {
	allResults := make(map[string]*SearchResult)

	semanticQueries := generateSemanticQueries(question)

	const semanticSearchDivisor = 6
	searchResultsPerQuery := maxResults / semanticSearchDivisor
	if searchResultsPerQuery < 1 {
		searchResultsPerQuery = 1
	}

	const thresholdMultiplier = 0.5
	adjustedThreshold := cfg.GetMinScoreThreshold() * thresholdMultiplier

	for _, semanticQuery := range semanticQueries {
		if len(semanticQuery) >= termMinLength {
			ids, err := idx.SearchWithLimit(semanticQuery, searchResultsPerQuery, adjustedThreshold)
			if err == nil {
				chunks, err := store.GetChunksByIDs(ids)
				if err == nil {
					for _, chunk := range chunks {
						codeChunk, ok := chunk.(*types.CodeChunk)
						if !ok {
							continue
						}
						if existing, exists := allResults[codeChunk.ID]; !exists || existing.Score < cfg.GetMinScoreThreshold() {
							scoreResult := CalculateScore(codeChunk, semanticQuery, strings.ToLower(semanticQuery), strings.Fields(strings.ToLower(semanticQuery)), cfg, false, termMinLength)
							finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "semantic", "function", cfg)

							allResults[codeChunk.ID] = &SearchResult{
								Chunk:  codeChunk,
								Score:  finalScore,
								Reason: "semantic expansion",
							}
						}
					}
				}
			}
		}
	}

	var results []*SearchResult
	for _, result := range allResults {
		results = append(results, result)
	}

	if len(results) > 0 {
		NormalizeScores(results)
		SortByScore(results)
	}

	if len(results) > semanticExpansionLimit {
		results = results[:semanticExpansionLimit]
	}

	return results, nil
}

func PerformArchitecturalSearch(idx indexer.Indexer, store storage.Storage, cfg ScoringConfig, maxResults int, architecturalSearchLimit int, termMinLength int) ([]*SearchResult, error) {
	keyTerms := []string{
		"main", "init", "cmd", "root", "start", "begin", "launch",
		"command", "cobra", "cli", "application", "program",
	}

	allResults := make(map[string]*SearchResult)

	const architecturalSearchDivisor = 10
	searchResultsPerTerm := maxResults / architecturalSearchDivisor
	if searchResultsPerTerm < 1 {
		searchResultsPerTerm = 1
	}

	const architecturalThreshold = 0.1

	for _, term := range keyTerms {
		ids, err := idx.SearchWithLimit(term, searchResultsPerTerm, architecturalThreshold)
		if err == nil {
			chunks, err := store.GetChunksByIDs(ids)
			if err == nil {
				for _, chunk := range chunks {
					codeChunk, ok := chunk.(*types.CodeChunk)
					if !ok {
						continue
					}
					scoreResult := CalculateScore(codeChunk, term, term, []string{term}, cfg, false, termMinLength)
					finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "architectural", "function", cfg)

					if existing, exists := allResults[codeChunk.ID]; !exists || finalScore > existing.Score {
						allResults[codeChunk.ID] = &SearchResult{
							Chunk:  codeChunk,
							Score:  finalScore,
							Reason: "architectural pattern",
						}
					}
				}
			}
		}
	}

	var results []*SearchResult
	for _, result := range allResults {
		results = append(results, result)
	}

	if len(results) > 0 {
		NormalizeScores(results)
		SortByScore(results)
	}

	if len(results) > architecturalSearchLimit {
		results = results[:architecturalSearchLimit]
	}

	return results, nil
}

func generateSemanticQueries(question string) []string {
	var semanticQueries []string
	questionLower := strings.ToLower(question)

	domainMappings := map[string][]string{
		"authentication": {"login", "auth", "user", "session", "token", "credential"},
		"authorization":  {"permission", "access", "role", "privilege", "auth"},
		"database":       {"db", "data", "store", "persist", "sql", "query"},
		"configuration":  {"config", "setting", "option", "parameter", "env", "setup"},
		"error":          {"err", "exception", "failure", "problem", "issue", "bug"},
		"testing":        {"test", "spec", "verify", "check", "validate", "assert"},
		"http":           {"web", "server", "client", "request", "response", "api"},
		"endpoint":       {"route", "handler", "controller", "service", "api"},
		"search":         {"find", "query", "index", "lookup", "seek", "discover"},
		"indexing":       {"index", "build", "create", "parse", "catalog", "organize"},
		"logging":        {"log", "debug", "trace", "monitor", "record"},
		"startup":        {"init", "main", "start", "boot", "launch", "begin"},
		"process":        {"handle", "execute", "run", "perform", "manage"},
		"entry":          {"main", "start", "init", "begin", "launch", "boot", "entry"},
		"point":          {"main", "start", "init", "entry", "begin"},
		"application":    {"app", "program", "tool", "service", "system", "cmd"},
		"program":        {"application", "app", "tool", "service", "main", "cmd"},
		"tool":           {"application", "app", "program", "utility", "cmd"},
		"does":           {"function", "purpose", "work", "operate", "do"},
		"purpose":        {"function", "goal", "objective", "use", "does"},
		"overview":       {"summary", "description", "about", "what", "purpose"},
		"architecture":   {"structure", "design", "organization", "layout", "pattern"},
		"structure":      {"architecture", "organization", "design", "layout"},
		"workflow":       {"flow", "process", "steps", "procedure", "sequence"},
		"components":     {"parts", "modules", "pieces", "elements", "sections"},
	}

	broadQuestionPatterns := map[string][]string{
		"entry point":   {"main", "init", "start", "begin", "launch", "entry", "boot"},
		"main function": {"main", "entry", "start", "init", "begin", "launch"},
		"application":   {"main", "cmd", "root", "app", "program", "tool", "service"},
		"what does":     {"main", "purpose", "function", "overview", "description", "cmd"},
		"how does":      {"main", "function", "process", "work", "operate", "flow"},
		"overview":      {"main", "cmd", "root", "description", "purpose", "about"},
		"architecture":  {"main", "cmd", "structure", "design", "organization", "pattern"},
		"structure":     {"main", "cmd", "organization", "architecture", "layout", "design"},
		"workflow":      {"main", "cmd", "process", "flow", "steps", "sequence"},
		"components":    {"main", "cmd", "parts", "modules", "structure", "pieces"},
	}

	for pattern, expansions := range broadQuestionPatterns {
		if strings.Contains(questionLower, pattern) {
			semanticQueries = append(semanticQueries, expansions...)
		}
	}

	words := strings.Fields(questionLower)
	for _, word := range words {
		for concept, alternatives := range domainMappings {
			if strings.Contains(word, concept) || concept == word {
				for _, alt := range alternatives {
					if alt != word {
						semanticQueries = append(semanticQueries, alt)
					}
				}
			}
			for _, alt := range alternatives {
				if strings.Contains(word, alt) || alt == word {
					semanticQueries = append(semanticQueries, concept)
					break
				}
			}
		}
	}

	for _, word := range words {
		const minWordLengthForVariations = 4
		if len(word) > minWordLengthForVariations {
			variations := []string{
				word + "er", word + "ing", word + "ed",
				"get" + word, "set" + word, "create" + word,
				word + "handler", word + "service", word + "manager",
			}
			semanticQueries = append(semanticQueries, variations...)
		}
	}

	return removeDuplicateStrings(semanticQueries)
}

func removeDuplicateStrings(slice []string) []string {
	seen := make(map[string]bool)
	var result []string

	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}

	return result
}
