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
	Long:  `Uses the indexed codebase as context to answer a question via an AI model.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		question := args[0]

		services, err := InitializeServices()
		if err != nil {
			return err
		}
		defer services.Close()

		logrus.Info("Searching for relevant context...")
		contextChunks, err := findRelevantContext(services.Indexer, services.Store, question, services.Config.Search)
		if err != nil {
			return fmt.Errorf("failed to find relevant context: %w", err)
		}

		if services.Config.Search.IncludeCalledFunctions {
			var err error
			contextChunks, err = enhanceContextWithCalledFunctions(services.Store, contextChunks, services.Config.Search)
			if err != nil {
				logrus.Warnf("Failed to enhance context with called functions: %v", err)
			}
		}

		if len(contextChunks) > 0 {
			logrus.Infof("Found %d relevant code chunks.", len(contextChunks))
		}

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
	if len(chunks) == 0 {
		return question
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Question: %s\n\n", question))
	sb.WriteString("I have found relevant code snippets from the codebase. Please use these to answer the question.\n\n")

	var primaryChunks []*types.CodeChunk
	var calledChunks []*types.CodeChunk

	primaryChunks = chunks
	calledChunks = []*types.CodeChunk{}

	if len(primaryChunks) > 0 {
		sb.WriteString("## Primary Context (Most Relevant)\n")
		sb.WriteString("---\n")
		for _, chunk := range primaryChunks {
			sb.WriteString(fmt.Sprintf("**File:** %s (Lines: %d-%d)\n", chunk.FilePath, chunk.StartLine, chunk.EndLine))
			sb.WriteString(fmt.Sprintf("**Function:** %s\n", chunk.FuncName))

			if len(chunk.FunctionsCalled) > 0 {
				sb.WriteString(fmt.Sprintf("**Calls:** %s\n", strings.Join(chunk.FunctionsCalled, ", ")))
			}

			language := chunk.Language
			if language == "" {
				language = "go"
			}

			sb.WriteString(fmt.Sprintf("```%s\n", language))
			sb.WriteString(chunk.Content)
			sb.WriteString("\n```\n\n")
		}
	}

	if len(calledChunks) > 0 {
		sb.WriteString("## Supporting Context (Called Functions)\n")
		sb.WriteString("---\n")
		for _, chunk := range calledChunks {
			sb.WriteString(fmt.Sprintf("**File:** %s (Lines: %d-%d)\n", chunk.FilePath, chunk.StartLine, chunk.EndLine))
			sb.WriteString(fmt.Sprintf("**Function:** %s\n", chunk.FuncName))

			language := chunk.Language
			if language == "" {
				language = "go"
			}

			sb.WriteString(fmt.Sprintf("```%s\n", language))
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

func findRelevantContext(idx indexer.Indexer, store storage.Storage, question string, searchCfg config.SearchConfig) ([]*types.CodeChunk, error) {
	var allIds []string
	seenIds := make(map[string]bool)

	ids, err := idx.SearchWithLimit(question, searchCfg.FullQueryLimit, searchCfg.FullQueryThreshold)
	if err != nil {
		return nil, fmt.Errorf("failed to perform full question search: %w", err)
	}
	for _, id := range ids {
		if !seenIds[id] {
			allIds = append(allIds, id)
			seenIds[id] = true
		}
	}

	maxFromKeywords := searchCfg.KeywordLimit
	if len(allIds) >= 4 {
		maxFromKeywords = 1
	}

	words := extractKeywords(question, searchCfg.KeywordMinLength, searchCfg.MaxKeywords)
	keywordResults := 0
	for _, word := range words {
		if keywordResults >= maxFromKeywords {
			continue
		}
		ids, err := idx.SearchWithLimit(word, searchCfg.KeywordLimit, searchCfg.KeywordThreshold)
		if err != nil {
			logrus.Debugf("Search failed for keyword '%s': %v", word, err)
			continue
		}
		addedFromThisWord := 0
		for _, id := range ids {
			if !seenIds[id] && addedFromThisWord < 1 {
				allIds = append(allIds, id)
				seenIds[id] = true
				keywordResults++
				addedFromThisWord++
			}
		}
	}

	if len(allIds) < 2 {
		commonPatterns := []string{"main", "init", "new", "create", "start", "run", "execute", "setup", "begin"}
		broadQuestionPatterns := detectBroadQuestionPatterns(question)
		fallbackPatterns := append(commonPatterns, broadQuestionPatterns...)

		for _, pattern := range fallbackPatterns {
			ids, err := idx.SearchWithLimit(pattern, searchCfg.FallbackLimit, searchCfg.FallbackThreshold)
			if err != nil {
				continue
			}
			addedFromPattern := 0
			for _, id := range ids {
				if !seenIds[id] && addedFromPattern < 2 {
					allIds = append(allIds, id)
					seenIds[id] = true
					addedFromPattern++
				}
			}
			if len(allIds) >= 6 {
				break
			}
		}
	}

	maxResults := searchCfg.MaxContextChunks
	if len(allIds) > maxResults {
		allIds = allIds[:maxResults]
	}

	var contextChunks []*types.CodeChunk
	if len(allIds) > 0 {
		contextChunks, err = store.GetChunksByIDs(allIds)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve chunks from storage: %w", err)
		}

		if searchCfg.IncludeCalledFunctions {
			contextChunks, err = enhanceContextWithCalledFunctions(store, contextChunks, searchCfg)
			if err != nil {
				logrus.Debugf("Failed to enhance context with called functions: %v", err)
			}
		}
	} else {
		logrus.Info("No specific code context found. Asking AI directly.")
	}

	return contextChunks, nil
}

func extractKeywords(question string, minLength int, maxKeywords int) []string {
	words := strings.FieldsFunc(strings.ToLower(question), func(c rune) bool {
		return !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9'))
	})

	var keywords []string
	for _, word := range words {
		if len(word) >= minLength && !isCommonEnglishWord(word) {
			keywords = append(keywords, word)
		}
	}
	if maxKeywords > 0 && len(keywords) > maxKeywords {
		keywords = keywords[:maxKeywords]
	}

	return keywords
}

func enhanceContextWithCalledFunctions(store storage.Storage, primaryChunks []*types.CodeChunk, searchCfg config.SearchConfig) ([]*types.CodeChunk, error) {
	if len(primaryChunks) == 0 {
		return primaryChunks, nil
	}

	var allCalledFunctions []string
	seenFunctions := make(map[string]bool)

	for _, chunk := range primaryChunks {
		logrus.Debugf("Processing chunk %s with %d function calls: %v", chunk.FuncName, len(chunk.FunctionsCalled), chunk.FunctionsCalled)
		for _, funcName := range chunk.FunctionsCalled {
			if !seenFunctions[funcName] && funcName != "" {
				allCalledFunctions = append(allCalledFunctions, funcName)
				seenFunctions[funcName] = true
			}
		}
	}

	if len(allCalledFunctions) == 0 {
		logrus.Debug("No called functions found to enhance context")
		return primaryChunks, nil
	}

	if len(allCalledFunctions) > searchCfg.MaxCalledFunctions {
		allCalledFunctions = allCalledFunctions[:searchCfg.MaxCalledFunctions]
	}

	logrus.Debugf("Searching for %d called functions: %v", len(allCalledFunctions), allCalledFunctions)

	calledChunks, err := store.GetChunksByFunctionNames(allCalledFunctions)
	if err != nil {
		logrus.Warnf("Failed to retrieve called function chunks: %v", err)
		return primaryChunks, fmt.Errorf("failed to retrieve called function chunks: %w", err)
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

	enhancedChunks := make([]*types.CodeChunk, 0, len(primaryChunks)+len(filteredCalledChunks))
	seenChunkIds := make(map[string]bool)

	for _, chunk := range primaryChunks {
		if !seenChunkIds[chunk.ID] {
			enhancedChunks = append(enhancedChunks, chunk)
			seenChunkIds[chunk.ID] = true
		}
	}

	for _, chunk := range filteredCalledChunks {
		if !seenChunkIds[chunk.ID] {
			enhancedChunks = append(enhancedChunks, chunk)
			seenChunkIds[chunk.ID] = true
		}
	}

	if len(enhancedChunks) > searchCfg.MaxTotalContextChunks {
		enhancedChunks = enhancedChunks[:searchCfg.MaxTotalContextChunks]
	}

	return enhancedChunks, nil
}

func detectBroadQuestionPatterns(question string) []string {
	questionLower := strings.ToLower(question)

	intent := analyzeQuestionIntent(questionLower)

	return generateSemanticSearchTerms(intent, questionLower)
}

type QuestionIntent struct {
	Type       string   
	Focus      []string 
	Scope      string  
	Confidence float64 
}

func analyzeQuestionIntent(question string) QuestionIntent {
	intent := QuestionIntent{
		Focus: extractDomainTerms(question),
		Scope: determineScopeLevel(question),
	}

	intentPatterns := map[string][]string{
		"overview":      {"what", "does", "do", "purpose", "about", "overview", "summary"},
		"functionality": {"how", "work", "function", "operate", "behave", "perform"},
		"architecture":  {"structure", "design", "architecture", "organization", "layout"},
		"entry_point":   {"start", "begin", "entry", "main", "initial", "first"},
		"components":    {"part", "component", "module", "piece", "element", "section"},
		"workflow":      {"process", "flow", "step", "sequence", "procedure", "method"},
	}

	bestMatch := ""
	maxScore := 0.0

	for intentType, markers := range intentPatterns {
		score := calculateIntentScore(question, markers)
		if score > maxScore {
			maxScore = score
			bestMatch = intentType
		}
	}

	intent.Type = bestMatch
	intent.Confidence = maxScore

	return intent
}

func calculateIntentScore(question string, markers []string) float64 {
	words := strings.Fields(question)
	if len(words) == 0 {
		return 0.0
	}

	matchCount := 0
	for _, word := range words {
		for _, marker := range markers {
			if strings.Contains(word, marker) || strings.Contains(marker, word) {
				matchCount++
				break
			}
		}
	}

	return float64(matchCount) / float64(len(words))
}

func extractDomainTerms(question string) []string {
	words := strings.FieldsFunc(question, func(c rune) bool {
		return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'))
	})

	var domainTerms []string

	technicalIndicators := []string{
		"function", "method", "class", "struct", "interface", "api", "service",
		"handler", "controller", "manager", "processor", "worker", "client",
		"server", "database", "config", "setting", "parameter", "variable",
		"algorithm", "logic", "data", "model", "view", "component", "module",
	}

	for _, word := range words {
		wordLower := strings.ToLower(word)
	
		if len(wordLower) > 3 && !isCommonEnglishWord(wordLower) {
			domainTerms = append(domainTerms, wordLower)
		}

		for _, tech := range technicalIndicators {
			if strings.Contains(wordLower, tech) || strings.Contains(tech, wordLower) {
				if !contains(domainTerms, wordLower) {
					domainTerms = append(domainTerms, wordLower)
				}
				break
			}
		}
	}

	return domainTerms
}

func determineScopeLevel(question string) string {
	broadIndicators := []string{"what", "overview", "general", "main", "primary", "core", "basic"}
	specificIndicators := []string{"how", "when", "where", "which", "specific", "particular"}
	detailedIndicators := []string{"detail", "explain", "describe", "analyze", "implementation"}

	broadScore := calculateIntentScore(question, broadIndicators)
	specificScore := calculateIntentScore(question, specificIndicators)
	detailedScore := calculateIntentScore(question, detailedIndicators)

	if broadScore > specificScore && broadScore > detailedScore {
		return "broad"
	} else if detailedScore > specificScore {
		return "detailed"
	}
	return "specific"
}

func generateSemanticSearchTerms(intent QuestionIntent, question string) []string {
	var searchTerms []string

	searchTerms = append(searchTerms, intent.Focus...)
	intentTerms := map[string][]string{
		"overview":      {"main", "primary", "core", "entry", "start", "init"},
		"functionality": {"handle", "process", "manage", "execute", "perform", "run"},
		"architecture":  {"struct", "type", "interface", "model", "design", "pattern"},
		"entry_point":   {"main", "start", "init", "begin", "entry", "launch"},
		"components":    {"handler", "manager", "service", "controller", "processor"},
		"workflow":      {"process", "flow", "step", "method", "procedure", "algorithm"},
	}

	if terms, exists := intentTerms[intent.Type]; exists {
		searchTerms = append(searchTerms, terms...)
	}

	if intent.Scope == "broad" {
		searchTerms = append(searchTerms, "function", "method", "type", "struct", "interface")
	}

	// Remove duplicates
	return removeDuplicates(searchTerms)
}

func isCommonEnglishWord(word string) bool {
	commonWords := []string{
		"the", "and", "for", "are", "but", "not", "you", "all", "can", "had",
		"her", "was", "one", "our", "out", "day", "get", "has", "him", "his",
		"may", "new", "now", "old", "see", "two", "who", "boy", "did", "she",
		"use", "way", "many", "then", "them", "these", "would", "there", "their",
		"been", "said", "each", "which", "make", "like", "into", "time", "very",
		"when", "come", "here", "just", "know", "take", "than", "only", "think",
		"also", "back", "after", "first", "well", "year", "such", "good", "much",
		"before", "must", "through", "where", "being", "every", "those", "most", "still",
	}

	for _, common := range commonWords {
		if word == common {
			return true
		}
	}
	return false
}

func removeDuplicates(slice []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, item := range slice {
		if !seen[item] && item != "" {
			seen[item] = true
			result = append(result, item)
		}
	}

	return result
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func init() {
	rootCmd.AddCommand(askCmd)
}
