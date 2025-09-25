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
		searchResults, err := findRelevantContext(services.Indexer, services.Store, question, services.Config.Ask, services.Config.Scoring)
		if err != nil {
			return fmt.Errorf("failed to find relevant context: %w", err)
		}

		logrus.Infof("Passing %d search results to AI for analysis.", len(searchResults))

		prompt := buildPrompt(question, searchResults)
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

func buildPrompt(question string, results []*search.SearchResult) string {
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
			// This case is for when the context chunk itself is a primary result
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

func findRelevantContext(idx indexer.Indexer, store storage.Storage, question string, askCfg config.AskConfig, scoringCfg config.ScoringConfig) ([]*search.SearchResult, error) {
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

	return searchResults, nil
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

func init() {
	rootCmd.AddCommand(askCmd)
}
