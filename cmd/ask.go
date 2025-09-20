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

		ids, err := idx.Search(question)
		if err != nil {
			return fmt.Errorf("failed to perform search: %w", err)
		}

		var contextChunks []*types.CodeChunk
		if len(ids) > 0 {
			logrus.Infof("Found %d relevant code chunks.", len(ids))
			contextChunks, err = store.GetChunksByIDs(ids)
			if err != nil {
				return fmt.Errorf("failed to retrieve chunks from storage: %w", err)
			}
		} else {
			logrus.Info("No specific code context found. Asking AI directly.")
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

func init() {
	rootCmd.AddCommand(askCmd)
}
