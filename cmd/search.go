package main

import (
	"fmt"

	"github.com/elxgy/centipede/pkg/types"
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

		app, err := InitializeApplication()
		if err != nil {
			return err
		}
		defer app.Close()

		results, err := app.SearchService().Search(query)
		if err != nil {
			return err
		}

		if len(results) == 0 {
			return nil
		}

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
