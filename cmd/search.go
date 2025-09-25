package main

import (
	"fmt"

	"github.com/Cabritto-Corps/centipede/internal/search"
	"github.com/Cabritto-Corps/centipede/pkg/types"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var withContext bool

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Searches the codebase for a given query",
	Long:  `Performs a full-text search over the indexed codebase and returns the most relevant code chunks.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		logrus.Infof("Searching for: '%s'", query)

		services, err := InitializeServices()
		if err != nil {
			return err
		}
		defer services.Close()

		results, err := search.PerformIntelligentSearch(services.Indexer, services.Store, query, services.Config.Search, services.Config.Scoring)
		if err != nil {
			return fmt.Errorf("failed to perform search: %w", err)
		}

		if len(results) == 0 {
			logrus.Info("No results found.")
			return nil
		}

		logrus.Infof("Found %d matching results. Fetching details...", len(results))

		for _, result := range results {
			fmt.Printf("--------------------------------------------------\n")
			fmt.Printf("Relevance: %.2f\n", result.Score)

			switch chunk := result.Chunk.(type) {
			case *types.CodeChunk:
				fmt.Printf("File: %s\n", chunk.FilePath)
				fmt.Printf("Function: %s\n", chunk.FuncName)
				fmt.Printf("Lines: %d-%d\n", chunk.StartLine, chunk.EndLine)
				if withContext && result.AttachedContext != nil {
					if ctx, ok := result.AttachedContext.(*types.ContextChunk); ok {
						fmt.Printf("Context Imports: %s\n", ctx.Imports)
					}
				}
				fmt.Printf("--------------------------------------------------\n")
				fmt.Println(chunk.Content)
			case *types.ContextChunk:
				fmt.Printf("File: %s\n", chunk.FilePath)
				fmt.Printf("Type: File Context\n")
				fmt.Printf("--------------------------------------------------\n")
				fmt.Println(chunk.Content)
			}
			fmt.Println()
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().BoolVar(&withContext, "with-context", false, "Show file-level context for each result")
}
