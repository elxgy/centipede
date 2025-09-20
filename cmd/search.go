package main

import (
	"fmt"

	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Searches the codebase for a given query",
	Long:  `Performs a full-text search over the indexed codebase and returns the most relevant code chunks.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		logrus.Infof("Searching for: '%s'", query)

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load configuration: %w", err)
		}

		if level, err := logrus.ParseLevel(cfg.Logging.Level); err == nil {
			logrus.SetLevel(level)
		}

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

		ids, err := idx.Search(query)
		if err != nil {
			return fmt.Errorf("failed to perform search: %w", err)
		}

		if len(ids) == 0 {
			logrus.Info("No results found.")
			return nil
		}

		logrus.Infof("Found %d matching results. Fetching details...", len(ids))

		chunks, err := store.GetChunksByIDs(ids)
		if err != nil {
			return fmt.Errorf("failed to retrieve chunks from storage: %w", err)
		}

		for _, chunk := range chunks {
			fmt.Printf("--------------------------------------------------\n")
			fmt.Printf("File: %s\n", chunk.FilePath)
			fmt.Printf("Function: %s\n", chunk.FuncName)
			fmt.Printf("Lines: %d-%d\n", chunk.StartLine, chunk.EndLine)
			fmt.Printf("--------------------------------------------------\n")
			fmt.Println(chunk.Content)
			fmt.Println()
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
