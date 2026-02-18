package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/elxgy/centipede/internal/tui"
	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:     "tui",
	Aliases: []string{"init"},
	Short:   "Start the interactive TUI interface",
	Long:    "Launch Centipede's Terminal User Interface for interactive code search and exploration.",
	RunE: func(cmd *cobra.Command, args []string) error {
		services, err := InitializeApplicationForTUI()
		if err != nil {
			return fmt.Errorf("failed to initialize services: %w", err)
		}
		defer services.Close()

		app := tui.NewApp(services)
		program := tea.NewProgram(app, tea.WithAltScreen(), tea.WithMouseCellMotion())

		_, err = program.Run()

		if err != nil {
			return fmt.Errorf("failed to run TUI: %w", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
