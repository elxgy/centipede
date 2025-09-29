package main

import (
	"fmt"
	"path/filepath"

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

		app, err := InitializeApplication()
		if err != nil {
			return err
		}
		defer app.Close()

		logrus.Infof("Starting incremental indexing for directory: %s", absPath)

		return app.IndexService().IndexDirectory(absPath)
	},
}

func init() {
	rootCmd.AddCommand(indexCmd)
}
