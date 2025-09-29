package main

import (
	"fmt"
	"path/filepath"

	"github.com/elxgy/centipede/internal/errors"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var indexCmd = &cobra.Command{
	Use:   "index [path]",
	Short: "Indexes a directory incrementally",
	Long: `Crawls, parses, and indexes a directory, skipping files that have not changed
since the last run. If no path is provided, the current directory is used.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		rootPath := "."
		if len(args) > 0 {
			rootPath = args[0]
		}

		absPath, err := filepath.Abs(rootPath)
		if err != nil {
			return errors.NewWithMessage(errors.ErrorFileAccess, 
				fmt.Sprintf("could not determine absolute path for: %s", rootPath), err)
		}

		app, err := InitializeApplication()
		if err != nil {
			return errors.WrapApplicationError(err)
		}
		defer app.Close()

		logrus.Infof("Starting incremental indexing for directory: %s", absPath)

		if err := app.IndexService().IndexDirectory(absPath); err != nil {
			return errors.New(errors.ErrorIndexingFailed, err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(indexCmd)
}
