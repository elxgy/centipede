package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "centipede",
	Short: "Centipede is an intelligent code indexing and search tool.",
	Long: `Centipede crawls your codebase, indexes it, and uses an AI to answer questions
about your code, helping you understand it better.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version",
	RunE: func(cmd *cobra.Command, args []string) error {
		v := version
		if v == "" {
			v = "dev"
		}
		fmt.Println(v)
		return nil
	},
}
