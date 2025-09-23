package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/Cabritto-Corps/centipede/internal/ai"
	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/search"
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
			return fmt.Errorf("failed to initialize services: %w", err)
		}
		defer services.Close()

		logrus.Info("Searching for relevant context...")
		contextChunks, err := findRelevantContext(services.Indexer, services.Store, question, services.Config.Ask)
		if err != nil {
			return fmt.Errorf("failed to find relevant context: %w", err)
		}

		if services.Config.Ask.IncludeCalledFunctions {
			enhancedChunks, calledFunctionChunks, err := enhanceContextWithCalledFunctions(services.Store, contextChunks, services.Config.Ask)
			if err != nil {
				logrus.Debugf("Failed to enhance context with called functions: %v", err)
			} else {
				logrus.Infof("Enhanced context from %d to %d chunks (%d primary, %d called functions)",
					len(contextChunks), len(enhancedChunks), len(contextChunks), len(calledFunctionChunks))
				contextChunks = enhancedChunks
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
		return fmt.Sprintf("Question: %s\n\nNo relevant code found in the codebase.", question)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Question: %s\n\n", question))
	sb.WriteString("I have found relevant code snippets from the codebase. Please use these to answer the question.\n\n")

	if len(primaryChunks) > 0 {
		sb.WriteString("## Primary Code Context:\n\n")
		for i, chunk := range primaryChunks {
			sb.WriteString(fmt.Sprintf("### Code Snippet %d:\n", i+1))
			sb.WriteString(fmt.Sprintf("**File:** %s\n", chunk.FilePath))
			sb.WriteString(fmt.Sprintf("**Function:** %s\n", chunk.FuncName))
			sb.WriteString(fmt.Sprintf("**Lines:** %d-%d\n\n", chunk.StartLine, chunk.EndLine))
			sb.WriteString("```" + chunk.Language + "\n")
			sb.WriteString(chunk.Content)
			sb.WriteString("\n```\n\n")
		}
	}

	if len(calledChunks) > 0 {
		sb.WriteString("## Related Called Functions:\n\n")
		for i, chunk := range calledChunks {
			sb.WriteString(fmt.Sprintf("### Related Function %d:\n", i+1))
			sb.WriteString(fmt.Sprintf("**File:** %s\n", chunk.FilePath))
			sb.WriteString(fmt.Sprintf("**Function:** %s\n", chunk.FuncName))
			sb.WriteString(fmt.Sprintf("**Lines:** %d-%d\n\n", chunk.StartLine, chunk.EndLine))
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

func findRelevantContext(idx indexer.Indexer, store storage.Storage, question string, askCfg config.AskConfig) ([]*types.CodeChunk, error) {
	searchResults, err := search.PerformAskSearch(idx, store, question, askCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to perform ask search: %w", err)
	}

	if len(searchResults) < 3 && askCfg.EnableSemanticExpansion {
		askScoringCfg := search.AskScoringConfig{AskConfig: askCfg}
		expandedResults, err := search.PerformSemanticSearch(idx, store, question, askScoringCfg, askCfg.MaxResults, askCfg.SemanticExpansionLimit, askCfg.TermMinLength)
		if err == nil {
			searchResults = append(searchResults, expandedResults...)
		}
	}

	if askCfg.EnableArchitecturalSearch && isArchitecturalQuestion(question) && len(searchResults) < 5 {
		askScoringCfg := search.AskScoringConfig{AskConfig: askCfg}
		overviewResults, err := search.PerformArchitecturalSearch(idx, store, askScoringCfg, askCfg.MaxResults, askCfg.ArchitecturalSearchLimit, askCfg.TermMinLength)
		if err == nil {
			searchResults = append(searchResults, overviewResults...)
		}
	}

	var contextChunks []*types.CodeChunk
	for _, result := range searchResults {
		contextChunks = append(contextChunks, result.Chunk)
	}

	return contextChunks, nil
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

func enhanceContextWithCalledFunctions(store storage.Storage, primaryChunks []*types.CodeChunk, askCfg config.AskConfig) ([]*types.CodeChunk, []*types.CodeChunk, error) {
	if len(primaryChunks) == 0 {
		return primaryChunks, []*types.CodeChunk{}, nil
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
		return primaryChunks, []*types.CodeChunk{}, nil
	}

	if len(allCalledFunctions) > askCfg.MaxCalledFunctions {
		allCalledFunctions = allCalledFunctions[:askCfg.MaxCalledFunctions]
	}

	logrus.Debugf("Searching for %d called functions: %v", len(allCalledFunctions), allCalledFunctions)

	calledChunks, err := store.GetChunksByFunctionNames(allCalledFunctions)
	if err != nil {
		logrus.Warnf("Failed to retrieve called function chunks: %v", err)
		return primaryChunks, []*types.CodeChunk{}, fmt.Errorf("failed to retrieve called function chunks: %w", err)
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

	enhancedChunks := append(primaryChunks, filteredCalledChunks...)

	if len(enhancedChunks) > askCfg.MaxTotalContextChunks {
		enhancedChunks = enhancedChunks[:askCfg.MaxTotalContextChunks]
		if len(filteredCalledChunks) > 0 {
			maxCalledToInclude := askCfg.MaxTotalContextChunks - len(primaryChunks)
			if maxCalledToInclude > 0 && maxCalledToInclude < len(filteredCalledChunks) {
				filteredCalledChunks = filteredCalledChunks[:maxCalledToInclude]
			}
		}
	}

	return enhancedChunks, filteredCalledChunks, nil
}

func init() {
	rootCmd.AddCommand(askCmd)
}
