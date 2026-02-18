package main

import (
	"fmt"

	"github.com/elxgy/centipede/internal/errors"
	"github.com/elxgy/centipede/internal/output"
	"github.com/spf13/cobra"
)

var withContext bool

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Searches the codebase for a given query",
	Long:  `Performs a full-text search over the indexed codebase and returns the most relevant code chunks.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		app, err := InitializeApplication()
		if err != nil {
			return errors.WrapApplicationError(err)
		}
		defer app.Close()

		results, err := app.SearchService().Search(args[0])
		if err != nil {
			return errors.New(errors.ErrorSearchFailed, err)
		}

		if len(results) == 0 {
			empty, err := app.IndexService().IsIndexEmpty()
			if err == nil && empty {
				fmt.Println("No results found. The index appears empty. Run 'centipede index .' to index your project first.")
			} else {
				fmt.Println("No results found.")
			}
			return nil
		}

		formatter := output.NewResultFormatter(output.FormatConsole, withContext)
		fmt.Print(formatter.FormatSearchResults(results))

		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().BoolVar(&withContext, "with-context", false, "Show file-level context for each result")
}
