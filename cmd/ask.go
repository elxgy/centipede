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

		contextChunks, err := findRelevantContext(idx, store, question)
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
	sb.WriteString("I have found some relevant code snippets from the codebase. Please use these to answer the question.\n\n")
	sb.WriteString("---\n")

	for _, chunk := range chunks {
		sb.WriteString(fmt.Sprintf("File: %s (Lines: %d-%d)\n", chunk.FilePath, chunk.StartLine, chunk.EndLine))
		sb.WriteString(fmt.Sprintf("Function: %s\n", chunk.FuncName))
		sb.WriteString("```go\n")
		sb.WriteString(chunk.Content)
		sb.WriteString("\n```\n\n")
	}

	sb.WriteString("---\n\n")
	sb.WriteString(fmt.Sprintf("Please answer the original question based on the provided context: %s", question))

	return sb.String()
}

// findRelevantContext uses multiple search strategies to find relevant code chunks
func findRelevantContext(idx indexer.Indexer, store storage.Storage, question string) ([]*types.CodeChunk, error) {
	var allIds []string
	seenIds := make(map[string]bool)

	// Strategy 1: Search the full question
	ids, err := idx.Search(question)
	if err != nil {
		return nil, fmt.Errorf("failed to perform full question search: %w", err)
	}
	for _, id := range ids {
		if !seenIds[id] {
			allIds = append(allIds, id)
			seenIds[id] = true
		}
	}

	// Strategy 2: Extract and search individual meaningful words (nouns, verbs, technical terms)
	words := extractKeywords(question)
	for _, word := range words {
		if len(word) < 3 { // Skip very short words
			continue
		}
		ids, err := idx.Search(word)
		if err != nil {
			logrus.Debugf("Search failed for keyword '%s': %v", word, err)
			continue
		}
		for _, id := range ids {
			if !seenIds[id] {
				allIds = append(allIds, id)
				seenIds[id] = true
			}
		}
	}

	// Strategy 3: Search common programming patterns if no results found
	if len(allIds) == 0 {
		commonPatterns := []string{"main", "init", "new", "create", "start", "run", "execute", "begin"}
		for _, pattern := range commonPatterns {
			ids, err := idx.Search(pattern)
			if err != nil {
				continue
			}
			for _, id := range ids {
				if !seenIds[id] {
					allIds = append(allIds, id)
					seenIds[id] = true
				}
			}
			if len(allIds) > 0 {
				break // Stop after first pattern that yields results
			}
		}
	}

	// Limit results to avoid overwhelming the AI
	maxResults := 10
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
	} else {
		logrus.Info("No specific code context found. Asking AI directly.")
	}

	return contextChunks, nil
}

// extractKeywords extracts meaningful words from the question
func extractKeywords(question string) []string {
	// Convert to lowercase and split by common delimiters
	question = strings.ToLower(question)

	// Remove common question words and stop words
	stopWords := map[string]bool{
		"what": true, "is": true, "the": true, "of": true, "how": true, "does": true,
		"do": true, "can": true, "will": true, "where": true, "when": true, "why": true,
		"who": true, "which": true, "this": true, "that": true, "these": true, "those": true,
		"a": true, "an": true, "and": true, "or": true, "but": true, "in": true, "on": true,
		"at": true, "to": true, "for": true, "with": true, "by": true, "from": true,
		"up": true, "about": true, "into": true, "through": true, "during": true,
		"before": true, "after": true, "above": true, "below": true, "between": true,
	}

	// Split by whitespace and punctuation
	words := strings.FieldsFunc(question, func(c rune) bool {
		return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'))
	})

	var keywords []string
	for _, word := range words {
		word = strings.TrimSpace(word)
		if len(word) > 2 && !stopWords[word] {
			keywords = append(keywords, word)
		}
	}

	return keywords
}

func init() {
	rootCmd.AddCommand(askCmd)
}
