package main

import (
	"fmt"
	"path/filepath"

	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/internal/engine"
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var indexPath string

var indexCmd = &cobra.Command{
	Use:   "index [path]",
	Short: "Indexes a directory incrementally",
	Long: `Crawls, parses, and indexes a directory, skipping files that have not changed
since the last run. If no path is provided, the current directory is used.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var rootPath string
		if len(args) > 0 {
			rootPath = args[0]
		} else {
			rootPath = "."
		}

		absPath, err := filepath.Abs(rootPath)
		if err != nil {
			return fmt.Errorf("could not determine absolute path for: %s", rootPath)
		}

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

		indexerEngine := engine.CreateIndexerEngine(cfg, store, idx)

		logrus.Infof("Starting incremental indexing for directory: %s", absPath)

		return indexerEngine.Run(absPath)
	},
}

func init() {
	rootCmd.AddCommand(indexCmd)
}
