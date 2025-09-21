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
	questionLower := strings.ToLower(question)

	// For broad questions, use more inclusive keyword extraction
	isBroadQuestion := isBroadOverviewQuestion(questionLower)

	// Adjust stop words based on question type
	stopWords := map[string]bool{
		"what": true, "is": true, "the": true, "of": true, "how": true, "does": true,
		"do": true, "can": true, "will": true, "where": true, "when": true, "why": true,
		"who": true, "which": true, "this": true, "that": true, "these": true, "those": true,
		"a": true, "an": true, "and": true, "or": true, "but": true, "in": true, "on": true,
		"at": true, "to": true, "for": true, "with": true, "by": true, "from": true,
		"up": true, "about": true, "into": true, "through": true, "during": true,
		"before": true, "after": true, "above": true, "below": true, "between": true,
	}

	// For broad questions, don't filter out these potentially useful words
	if !isBroadQuestion {
		stopWords["work"] = true
		stopWords["works"] = true
		stopWords["code"] = true
		stopWords["function"] = true
		stopWords["method"] = true
	}

	words := strings.FieldsFunc(questionLower, func(c rune) bool {
		return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'))
	})

	var keywords []string

	// For broad questions, use shorter minimum length and include important terms
	effectiveMinLength := minLength
	if isBroadQuestion {
		effectiveMinLength = 3 // Allow shorter keywords for broad questions
	}

	for _, word := range words {
		word = strings.TrimSpace(word)
		if len(word) >= effectiveMinLength && !stopWords[word] {
			keywords = append(keywords, word)
		}
	}

	// For broad questions, add semantic keywords
	if isBroadQuestion {
		semanticKeywords := []string{"main", "primary", "core", "key", "start", "begin", "entry", "handler", "manager", "process"}
		for _, semantic := range semanticKeywords {
			if !contains(keywords, semantic) {
				keywords = append(keywords, semantic)
			}
		}
	}

	if len(keywords) > maxKeywords {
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
	var patterns []string

	if strings.Contains(questionLower, "what") && (strings.Contains(questionLower, "application") || strings.Contains(questionLower, "app") || strings.Contains(questionLower, "program")) {
		patterns = append(patterns, "main", "setup", "initialize", "run", "start", "launch", "entry")
	}

	if strings.Contains(questionLower, "main") && (strings.Contains(questionLower, "function") || strings.Contains(questionLower, "idea") || strings.Contains(questionLower, "purpose")) {
		patterns = append(patterns, "main", "primary", "core", "key", "important", "essential")
	}

	if strings.Contains(questionLower, "structure") || strings.Contains(questionLower, "architecture") || strings.Contains(questionLower, "design") {
		patterns = append(patterns, "struct", "type", "interface", "model", "config", "setup")
	}

	if strings.Contains(questionLower, "how") && (strings.Contains(questionLower, "work") || strings.Contains(questionLower, "function")) {
		patterns = append(patterns, "process", "handle", "manage", "execute", "perform", "operation")
	}

	if strings.Contains(questionLower, "what") && (strings.Contains(questionLower, "do") || strings.Contains(questionLower, "does")) {
		patterns = append(patterns, "handler", "processor", "manager", "controller", "service", "worker")
	}

	seen := make(map[string]bool)
	uniquePatterns := []string{}
	for _, pattern := range patterns {
		if !seen[pattern] {
			uniquePatterns = append(uniquePatterns, pattern)
			seen[pattern] = true
		}
	}

	return uniquePatterns
}

func isBroadOverviewQuestion(questionLower string) bool {
	broadIndicators := []string{
		"what does the application do",
		"what the application does",
		"what does this do",
		"what this does",
		"main idea",
		"main purpose",
		"main functions",
		"main features",
		"overview",
		"purpose of",
		"what is this",
		"how does this work",
		"what are the main",
	}

	for _, indicator := range broadIndicators {
		if strings.Contains(questionLower, indicator) {
			return true
		}
	}

	return false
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
