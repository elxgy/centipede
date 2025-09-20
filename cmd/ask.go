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

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load configuration: %w", err)
		}

		if level, err := logrus.ParseLevel(cfg.Logging.Level); err == nil {
			logrus.SetLevel(level)
		}

		logrus.Info("Searching for relevant context...")
		store, err := storage.CreateSQLiteStore(cfg)
		if err != nil {
			return fmt.Errorf("failed to initialize storage: %w", err)
		}
		defer store.Close()

		idx, err := indexer.CreateBleveIndexer(cfg)
		if err != nil {
			return fmt.Errorf("failed to initialize search indexer: %w", err)
		}
		defer idx.Close()

		contextChunks, err := findRelevantContext(idx, store, question, cfg.Search)
		if err != nil {
			return fmt.Errorf("failed to find relevant context: %w", err)
		}

		prompt := buildPrompt(question, contextChunks)
		ctx := context.Background()
		gemini, err := ai.CreateGeminiClient(ctx, cfg.AI)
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

	// Separate primary context from called functions for better organization
	var primaryChunks []*types.CodeChunk
	var calledChunks []*types.CodeChunk

	// For now, treat all chunks as primary since we don't have a way to distinguish
	// In the future, this could be enhanced to track which chunks are primary vs called
	primaryChunks = chunks
	calledChunks = []*types.CodeChunk{} // Initialize empty slice

	// Primary context (most relevant)
	if len(primaryChunks) > 0 {
		sb.WriteString("## Primary Context (Most Relevant)\n")
		sb.WriteString("---\n")
		for _, chunk := range primaryChunks {
			sb.WriteString(fmt.Sprintf("**File:** %s (Lines: %d-%d)\n", chunk.FilePath, chunk.StartLine, chunk.EndLine))
			sb.WriteString(fmt.Sprintf("**Function:** %s\n", chunk.FuncName))

			// Show called functions if available
			if len(chunk.FunctionsCalled) > 0 {
				sb.WriteString(fmt.Sprintf("**Calls:** %s\n", strings.Join(chunk.FunctionsCalled, ", ")))
			}

			// Determine language for syntax highlighting
			language := chunk.Language
			if language == "" {
				language = "go" // default fallback
			}

			sb.WriteString(fmt.Sprintf("```%s\n", language))
			sb.WriteString(chunk.Content)
			sb.WriteString("\n```\n\n")
		}
	}

	// Called functions context (supporting information)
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
		commonPatterns := []string{"main", "init", "new", "create", "start", "run"}
		for _, pattern := range commonPatterns {
			ids, err := idx.SearchWithLimit(pattern, searchCfg.FallbackLimit, searchCfg.FallbackThreshold)
			if err != nil {
				continue
			}
			addedFromPattern := 0
			for _, id := range ids {
				if !seenIds[id] && addedFromPattern < 1 {
					seenIds[id] = true
					addedFromPattern++
				}
			}
			if len(allIds) >= 3 {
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
		logrus.Infof("Found %d relevant code chunks.", len(allIds))
		contextChunks, err = store.GetChunksByIDs(allIds)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve chunks from storage: %w", err)
		}

		// If enabled, find and include called functions for richer context
		if searchCfg.IncludeCalledFunctions {
			contextChunks, err = enhanceContextWithCalledFunctions(store, contextChunks, searchCfg)
			if err != nil {
				logrus.Debugf("Failed to enhance context with called functions: %v", err)
				// Continue with original context if enhancement fails
			}
		}
	} else {
		logrus.Info("No specific code context found. Asking AI directly.")
	}

	return contextChunks, nil
}

func extractKeywords(question string, minLength int, maxKeywords int) []string {

	question = strings.ToLower(question)

	stopWords := map[string]bool{
		"what": true, "is": true, "the": true, "of": true, "how": true, "does": true,
		"do": true, "can": true, "will": true, "where": true, "when": true, "why": true,
		"who": true, "which": true, "this": true, "that": true, "these": true, "those": true,
		"a": true, "an": true, "and": true, "or": true, "but": true, "in": true, "on": true,
		"at": true, "to": true, "for": true, "with": true, "by": true, "from": true,
		"up": true, "about": true, "into": true, "through": true, "during": true,
		"before": true, "after": true, "above": true, "below": true, "between": true,
		"work": true, "works": true, "code": true, "function": true, "method": true,
	}

	words := strings.FieldsFunc(question, func(c rune) bool {
		return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'))
	})

	var keywords []string
	for _, word := range words {
		word = strings.TrimSpace(word)
		if len(word) > minLength && !stopWords[word] {
			keywords = append(keywords, word)
		}
	}

	if len(keywords) > maxKeywords {
		keywords = keywords[:maxKeywords]
	}

	return keywords
}

// enhanceContextWithCalledFunctions adds the functions called by the primary context chunks
func enhanceContextWithCalledFunctions(store storage.Storage, primaryChunks []*types.CodeChunk, searchCfg config.SearchConfig) ([]*types.CodeChunk, error) {
	if len(primaryChunks) == 0 {
		return primaryChunks, nil
	}

	// Collect all function names called by the primary chunks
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

	// Limit the number of called functions to search for
	if len(allCalledFunctions) > searchCfg.MaxCalledFunctions {
		allCalledFunctions = allCalledFunctions[:searchCfg.MaxCalledFunctions]
	}

	logrus.Debugf("Searching for %d called functions: %v", len(allCalledFunctions), allCalledFunctions)

	// Find chunks for the called functions
	calledChunks, err := store.GetChunksByFunctionNames(allCalledFunctions)
	if err != nil {
		logrus.Warnf("Failed to retrieve called function chunks: %v", err)
		return primaryChunks, fmt.Errorf("failed to retrieve called function chunks: %w", err)
	}

	logrus.Debugf("Retrieved %d chunks for called functions", len(calledChunks))

	// Filter out any chunks that are the same as primary chunks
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

	// Combine primary chunks with called function chunks
	enhancedChunks := make([]*types.CodeChunk, 0, len(primaryChunks)+len(filteredCalledChunks))
	seenChunkIds := make(map[string]bool)

	// Add primary chunks first (higher priority)
	for _, chunk := range primaryChunks {
		if !seenChunkIds[chunk.ID] {
			enhancedChunks = append(enhancedChunks, chunk)
			seenChunkIds[chunk.ID] = true
		}
	}

	// Add called function chunks (lower priority)
	for _, chunk := range filteredCalledChunks {
		if !seenChunkIds[chunk.ID] {
			enhancedChunks = append(enhancedChunks, chunk)
			seenChunkIds[chunk.ID] = true
		}
	}

	// Limit total context chunks
	if len(enhancedChunks) > searchCfg.MaxTotalContextChunks {
		enhancedChunks = enhancedChunks[:searchCfg.MaxTotalContextChunks]
	}

	logrus.Infof("Enhanced context: %d primary + %d called functions = %d total chunks",
		len(primaryChunks), len(filteredCalledChunks), len(enhancedChunks))

	return enhancedChunks, nil
}

func init() {
	rootCmd.AddCommand(askCmd)
}
