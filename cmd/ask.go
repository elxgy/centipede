package main

import (
	"fmt"

	"github.com/elxgy/centipede/internal/errors"
	"github.com/spf13/cobra"
)

var askCmd = &cobra.Command{
	Use:   "ask [question]",
	Short: "Ask a question about your codebase",
	Long:  `Uses the indexed codebase as context to answer a question via an AI model.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		app, err := InitializeApplication()
		if err != nil {
			return errors.WrapApplicationError(err)
		}
		defer app.Close()

		fmt.Println("\nAsking AI...")

		answer, err := app.SearchService().Ask(args[0])
		if err != nil {
			return errors.New(errors.ErrorAskFailed, err)
		}

		fmt.Println("\nAnswer:")
		fmt.Println(answer)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(askCmd)
}
