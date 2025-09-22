package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/Cabritto-Corps/centipede/internal/ai"
	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
	"github.com/Cabritto-Corps/centipede/pkg/types"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var askCmd = &cobra.Command{
	Use:   "ask [question]",
	Short: "Ask a question about your codebase",
	Long: `Uses the indexed codebase as context to a	return enhancedChunks, nil
}

func removeDuplicateStrings(slice []string) []string {stion via an AI model.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		question := args[0]

		services, err := InitializeServices()
		if err != nil {
			return err
		}
		defer services.Close()

		logrus.Info("Searching for relevant context...")
		contextChunks, err := findRelevantContext(services.Indexer, services.Store, question, services.Config.Ask)
		if err != nil {
			return fmt.Errorf("failed to find relevant context: %w", err)
		}

		if services.Config.Ask.IncludeCalledFunctions {
			var err error
			var calledChunks []*types.CodeChunk
			contextChunks, calledChunks, err = enhanceContextWithCalledFunctions(services.Store, contextChunks, services.Config.Ask)
			if err != nil {
				logrus.Warnf("Failed to enhance context with called functions: %v", err)
			} else {
				totalChunks := len(contextChunks) + len(calledChunks)
				logrus.Infof("Passing %d code chunks to AI for analysis (%d primary + %d called functions).", totalChunks, len(contextChunks), len(calledChunks))

				prompt := buildPromptWithCalledFunctions(question, contextChunks, calledChunks)
				ctx := context.Background()
				gemini, err := ai.CreateGeminiClient(ctx, services.Config.AI)
				if err != nil {
					return fmt.Errorf("failed to create Gemini client: %w", err)
				}

				fmt.Println("\nAsking AI...")

				answer, err := gemini.GenerateContent(ctx, prompt)
				if err != nil {
					return fmt.Errorf("failed to get answer from AI: %w", err)
				}

				fmt.Println("\nAnswer:")
				fmt.Println(answer)
				return nil
			}
		}

		logrus.Infof("Passing %d code chunks to AI for analysis.", len(contextChunks))

		prompt := buildPrompt(question, contextChunks)
		ctx := context.Background()
		gemini, err := ai.CreateGeminiClient(ctx, services.Config.AI)
		if err != nil {
			return fmt.Errorf("failed to create Gemini client: %w", err)
		}

		fmt.Println("\nAsking AI...")

		answer, err := gemini.GenerateContent(ctx, prompt)
		if err != nil {
			return fmt.Errorf("failed to get answer from AI: %w", err)
		}

		fmt.Println("\nAnswer:")
		fmt.Println(answer)

		return nil
	},
}

func buildPrompt(question string, chunks []*types.CodeChunk) string {
	return buildPromptWithCalledFunctions(question, chunks, []*types.CodeChunk{})
}

func buildPromptWithCalledFunctions(question string, primaryChunks []*types.CodeChunk, calledChunks []*types.CodeChunk) string {
	if len(primaryChunks) == 0 && len(calledChunks) == 0 {
		return question
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Question: %s\n\n", question))
	sb.WriteString("I have found relevant code snippets from the codebase. Please use these to answer the question.\n\n")

	if len(primaryChunks) > 0 {
		sb.WriteString("## Primary Context (Most Relevant)\n")
		sb.WriteString("---\n")
		for _, chunk := range primaryChunks {
			sb.WriteString(fmt.Sprintf("**File**: %s\n", chunk.FilePath))
			sb.WriteString(fmt.Sprintf("**Function**: %s\n", chunk.FuncName))
			sb.WriteString(fmt.Sprintf("**Lines**: %d-%d\n", chunk.StartLine, chunk.EndLine))
			if chunk.Language != "" {
				sb.WriteString(fmt.Sprintf("**Language**: %s\n", chunk.Language))
			}
			if chunk.DocString != "" {
				sb.WriteString(fmt.Sprintf("**Documentation**: %s\n", chunk.DocString))
			}
			sb.WriteString("```\n")
			sb.WriteString(chunk.Content)
			sb.WriteString("\n```\n\n")
		}
	}

	if len(calledChunks) > 0 {
		sb.WriteString("## Supporting Context (Called Functions)\n")
		sb.WriteString("---\n")
		for _, chunk := range calledChunks {
			sb.WriteString(fmt.Sprintf("**File**: %s\n", chunk.FilePath))
			sb.WriteString(fmt.Sprintf("**Function**: %s\n", chunk.FuncName))
			sb.WriteString(fmt.Sprintf("**Lines**: %d-%d\n", chunk.StartLine, chunk.EndLine))
			if chunk.Language != "" {
				sb.WriteString(fmt.Sprintf("**Language**: %s\n", chunk.Language))
			}
			if chunk.DocString != "" {
				sb.WriteString(fmt.Sprintf("**Documentation**: %s\n", chunk.DocString))
			}
			sb.WriteString("```\n")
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

func findRelevantContext(idx indexer.Indexer, store storage.Storage, question string, askCfg config.AskConfig) ([]*types.CodeChunk, error) {
	searchResults, err := performAskSearch(idx, store, question, askCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to perform ask search: %w", err)
	}

	if len(searchResults) < 3 && askCfg.EnableSemanticExpansion {
		expandedResults, err := performExpandedSemanticSearch(idx, store, question, askCfg)
		if err == nil {
			searchResults = mergeSearchResults(searchResults, expandedResults)
		}
	}

	if askCfg.EnableArchitecturalSearch && isArchitecturalQuestion(question) && len(searchResults) < 5 {
		overviewResults, err := performArchitecturalSearch(idx, store, askCfg)
		if err == nil {
			searchResults = mergeSearchResults(searchResults, overviewResults)
		}
	}

	var contextChunks []*types.CodeChunk
	for _, result := range searchResults {
		contextChunks = append(contextChunks, result.Chunk)
	}

	return contextChunks, nil
}

func performAskSearch(idx indexer.Indexer, store storage.Storage, query string, askCfg config.AskConfig) ([]*SearchResult, error) {
	queryLower := strings.ToLower(query)
	queryTerms := strings.Fields(queryLower)
	allResults := make(map[string]*SearchResult)

	results1, err := performAskPhraseSearch(idx, store, query, queryLower, queryTerms, askCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to perform phrase search: %w", err)
	}
	mergeResults(allResults, results1)

	results2, err := performAskTermSearch(idx, store, queryLower, queryTerms, askCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to perform term search: %w", err)
	}
	mergeResults(allResults, results2)

	if len(allResults) < askCfg.MinResultsForFuzzy {
		results3, err := performAskFuzzySearch(idx, store, query, queryLower, queryTerms, askCfg)
		if err == nil {
			mergeResults(allResults, results3)
		}
	}

	var results []*SearchResult
	for _, result := range allResults {
		if result.Score >= askCfg.MinScoreThreshold {
			results = append(results, result)
		}
	}

	normalizeScores(results)

	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[i].Score < results[j].Score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	if len(results) > askCfg.MaxFinalResults {
		results = results[:askCfg.MaxFinalResults]
	}

	return results, nil
}

func performAskPhraseSearch(idx indexer.Indexer, store storage.Storage, query, queryLower string, queryTerms []string, askCfg config.AskConfig) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	ids, err := idx.SearchWithLimit(query, askCfg.MaxResults, askCfg.PhraseSearchThreshold)
	if err != nil {
		return results, err
	}

	chunks, err := store.GetChunksByIDs(ids)
	if err != nil {
		return results, err
	}

	for _, chunk := range chunks {
		score := calculateAskScore(chunk, query, queryLower, queryTerms, askCfg, true)
		reason := buildAskReasonString(chunk, queryLower, queryTerms, true)

		results[chunk.ID] = &SearchResult{
			Chunk:  chunk,
			Score:  score,
			Reason: reason,
		}
	}

	return results, nil
}

func performAskTermSearch(idx indexer.Indexer, store storage.Storage, queryLower string, queryTerms []string, askCfg config.AskConfig) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	for _, term := range queryTerms {
		if len(term) < 3 {
			continue
		}

		ids, err := idx.SearchWithLimit(term, askCfg.MaxResults/2, askCfg.TermSearchThreshold)
		if err != nil {
			logrus.Debugf("Search failed for term '%s': %v", term, err)
			continue
		}

		chunks, err := store.GetChunksByIDs(ids)
		if err != nil {
			continue
		}

		for _, chunk := range chunks {
			if _, exists := results[chunk.ID]; !exists {
				score := calculateAskScore(chunk, "", queryLower, queryTerms, askCfg, false)
				reason := buildAskReasonString(chunk, queryLower, queryTerms, false)

				results[chunk.ID] = &SearchResult{
					Chunk:  chunk,
					Score:  score,
					Reason: reason,
				}
			}
		}
	}

	return results, nil
}

func performAskFuzzySearch(idx indexer.Indexer, store storage.Storage, query, queryLower string, queryTerms []string, askCfg config.AskConfig) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	ids, err := idx.SearchWithLimit(query, askCfg.MaxResults, askCfg.FuzzySearchThreshold)
	if err != nil {
		return results, err
	}

	chunks, err := store.GetChunksByIDs(ids)
	if err != nil {
		return results, err
	}

	for _, chunk := range chunks {
		chunkText := strings.ToLower(chunk.Content + " " + chunk.FuncName)
		hasMatch := false
		for _, term := range queryTerms {
			if len(term) >= 3 && strings.Contains(chunkText, term) {
				hasMatch = true
				break
			}
		}

		if hasMatch {
			score := calculateAskScore(chunk, query, queryLower, queryTerms, askCfg, false)
			score *= 0.7
			reason := "fuzzy match"

			results[chunk.ID] = &SearchResult{
				Chunk:  chunk,
				Score:  score,
				Reason: reason,
			}
		}
	}

	return results, nil
}

func calculateAskScore(chunk *types.CodeChunk, originalQuery, queryLower string, queryTerms []string, askCfg config.AskConfig, isPhraseMatch bool) float64 {
	chunkContent := strings.ToLower(chunk.Content)
	chunkFuncName := strings.ToLower(chunk.FuncName)
	chunkFullText := chunkContent + " " + chunkFuncName

	score := 0.0

	if strings.Contains(chunkFuncName, queryLower) || containsAnyTerm(chunkFuncName, queryTerms) {
		score += askCfg.FunctionNameBoost
	}

	if isPhraseMatch && originalQuery != "" && strings.Contains(chunkFullText, queryLower) {
		score += 0.4
	}

	validTerms := 0
	foundTerms := 0
	for _, term := range queryTerms {
		if len(term) >= 3 {
			validTerms++
			if strings.Contains(chunkFullText, term) {
				foundTerms++
			}
		}
	}

	if validTerms > 0 {
		queryCoverage := float64(foundTerms) / float64(validTerms)
		score += queryCoverage * 0.3
	}

	exactMatches := 0
	for _, term := range queryTerms {
		if len(term) >= 3 && isExactWordMatch(chunkFullText, term) {
			exactMatches++
		}
	}

	if len(queryTerms) > 0 {
		exactScore := float64(exactMatches) / float64(len(queryTerms))
		score += exactScore * 0.2
	}

	termFreq := 0
	for _, term := range queryTerms {
		if len(term) >= 3 {
			termFreq += strings.Count(chunkFullText, term)
		}
	}

	if termFreq > 0 {
		freqScore := float64(termFreq) / 10.0
		if freqScore > 1.0 {
			freqScore = 1.0
		}
		score += freqScore * 0.1
	}

	if score > 1.0 {
		score = 1.0
	}

	return score
}

func buildAskReasonString(chunk *types.CodeChunk, queryLower string, queryTerms []string, isPhraseMatch bool) string {
	var reasons []string

	chunkFuncName := strings.ToLower(chunk.FuncName)
	chunkFullText := strings.ToLower(chunk.Content + " " + chunkFuncName)

	if strings.Contains(chunkFuncName, queryLower) || containsAnyTerm(chunkFuncName, queryTerms) {
		reasons = append(reasons, "function name match")
	}

	if isPhraseMatch && strings.Contains(chunkFullText, queryLower) {
		reasons = append(reasons, "exact phrase")
	}

	exactMatches := 0
	for _, term := range queryTerms {
		if len(term) >= 3 && isExactWordMatch(chunkFullText, term) {
			exactMatches++
		}
	}

	if exactMatches > 0 {
		if exactMatches == 1 {
			reasons = append(reasons, "exact word match")
		} else {
			reasons = append(reasons, fmt.Sprintf("%d exact words", exactMatches))
		}
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "partial match")
	}

	return strings.Join(reasons, " + ")
}

func isArchitecturalQuestion(question string) bool {
	questionLower := strings.ToLower(question)

	architecturalPatterns := []string{
		"what does", "what is", "how does", "overview", "purpose", "architecture",
		"structure", "entry point", "main function", "application", "program",
		"workflow", "components", "design", "organization",
	}

	for _, pattern := range architecturalPatterns {
		if strings.Contains(questionLower, pattern) {
			return true
		}
	}

	return false
}

func performExpandedSemanticSearch(idx indexer.Indexer, store storage.Storage, question string, askCfg config.AskConfig) ([]*SearchResult, error) {
	allResults := make(map[string]*SearchResult)

	semanticQueries := generateSemanticQueries(question)

	for _, semanticQuery := range semanticQueries {
		if len(semanticQuery) >= 3 {
			ids, err := idx.SearchWithLimit(semanticQuery, askCfg.MaxResults/6, askCfg.MinScoreThreshold*0.5)
			if err == nil {
				chunks, err := store.GetChunksByIDs(ids)
				if err == nil {
					for _, chunk := range chunks {
						if existing, exists := allResults[chunk.ID]; !exists || existing.Score < askCfg.MinScoreThreshold {
							score := calculateAskScore(chunk, semanticQuery, strings.ToLower(semanticQuery), strings.Fields(strings.ToLower(semanticQuery)), askCfg, false)
							score *= askCfg.SemanticScorePenalty

							allResults[chunk.ID] = &SearchResult{
								Chunk:  chunk,
								Score:  score,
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
		normalizeScores(results)
		for i := 0; i < len(results)-1; i++ {
			for j := i + 1; j < len(results); j++ {
				if results[i].Score < results[j].Score {
					results[i], results[j] = results[j], results[i]
				}
			}
		}
	}

	if len(results) > askCfg.SemanticExpansionLimit {
		results = results[:askCfg.SemanticExpansionLimit]
	}

	return results, nil
}

func performArchitecturalSearch(idx indexer.Indexer, store storage.Storage, askCfg config.AskConfig) ([]*SearchResult, error) {
	keyTerms := []string{
		"main", "init", "cmd", "root", "start", "begin", "launch",
		"command", "cobra", "cli", "application", "program",
	}

	allResults := make(map[string]*SearchResult)

	for _, term := range keyTerms {
		ids, err := idx.SearchWithLimit(term, askCfg.MaxResults/10, 0.1)
		if err == nil {
			chunks, err := store.GetChunksByIDs(ids)
			if err == nil {
				for _, chunk := range chunks {
					score := calculateAskScore(chunk, term, term, []string{term}, askCfg, false)

					if strings.Contains(chunk.FilePath, "/cmd/") ||
						strings.Contains(chunk.FilePath, "main.go") ||
						strings.Contains(chunk.FuncName, "main") {
						score *= askCfg.ArchitecturalScoreBoost
					}

					if existing, exists := allResults[chunk.ID]; !exists || score > existing.Score {
						allResults[chunk.ID] = &SearchResult{
							Chunk:  chunk,
							Score:  score,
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
		normalizeScores(results)
		for i := 0; i < len(results)-1; i++ {
			for j := i + 1; j < len(results); j++ {
				if results[i].Score < results[j].Score {
					results[i], results[j] = results[j], results[i]
				}
			}
		}
	}

	if len(results) > askCfg.ArchitecturalSearchLimit {
		results = results[:askCfg.ArchitecturalSearchLimit]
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
		if len(word) > 4 {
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

func mergeSearchResults(primary, secondary []*SearchResult) []*SearchResult {
	seen := make(map[string]bool)
	var merged []*SearchResult

	for _, result := range primary {
		if !seen[result.Chunk.ID] {
			merged = append(merged, result)
			seen[result.Chunk.ID] = true
		}
	}

	for _, result := range secondary {
		if !seen[result.Chunk.ID] {
			merged = append(merged, result)
			seen[result.Chunk.ID] = true
		}
	}

	return merged
}

func enhanceContextWithCalledFunctions(store storage.Storage, primaryChunks []*types.CodeChunk, askCfg config.AskConfig) ([]*types.CodeChunk, []*types.CodeChunk, error) {
	if len(primaryChunks) == 0 {
		return primaryChunks, []*types.CodeChunk{}, nil
	}

	var allCalledFunctions []string
	seenFunctions := make(map[string]bool)

	for _, chunk := range primaryChunks {
		for _, calledFunc := range chunk.FunctionsCalled {
			if !seenFunctions[calledFunc] && len(calledFunc) > 2 {
				allCalledFunctions = append(allCalledFunctions, calledFunc)
				seenFunctions[calledFunc] = true
			}
		}
	}

	if len(allCalledFunctions) == 0 {
		logrus.Debug("No called functions found in primary chunks")
		return primaryChunks, []*types.CodeChunk{}, nil
	}

	if len(allCalledFunctions) > askCfg.MaxCalledFunctions {
		allCalledFunctions = allCalledFunctions[:askCfg.MaxCalledFunctions]
	}

	logrus.Debugf("Searching for %d called functions: %v", len(allCalledFunctions), allCalledFunctions)

	calledChunks, err := store.GetChunksByFunctionNames(allCalledFunctions)
	if err != nil {
		return primaryChunks, []*types.CodeChunk{}, fmt.Errorf("failed to get chunks for called functions: %w", err)
	}

	logrus.Debugf("Retrieved %d chunks for called functions", len(calledChunks))

	var filteredCalledChunks []*types.CodeChunk
	primaryChunkIds := make(map[string]bool)
	for _, chunk := range primaryChunks {
		primaryChunkIds[chunk.ID] = true
	}

	for _, chunk := range calledChunks {
		if !primaryChunkIds[chunk.ID] {
			filteredCalledChunks = append(filteredCalledChunks, chunk)
		}
	}

	maxCalledChunks := askCfg.MaxTotalContextChunks - len(primaryChunks)
	if maxCalledChunks > 0 && len(filteredCalledChunks) > maxCalledChunks {
		filteredCalledChunks = filteredCalledChunks[:maxCalledChunks]
	}

	return primaryChunks, filteredCalledChunks, nil
}

func removeDuplicateStrings(slice []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, item := range slice {
		if len(item) >= 3 && !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}

	return result
}

func init() {
	rootCmd.AddCommand(askCmd)
}
