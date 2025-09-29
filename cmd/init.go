package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/elxgy/centipede/internal/app"
	"github.com/elxgy/centipede/internal/tui"
	"github.com/spf13/cobra"
)

func InitializeServicesForTUI() (*app.Application, error) {
	return InitializeApplicationForTUI()
}

func cleanTerminal() {
	// Clear screen and reset cursor
	fmt.Print("\033[2J\033[H")
	// Reset all terminal attributes
	fmt.Print("\033[0m")
	// Clear scrollback buffer (if supported)
	fmt.Print("\033[3J")
}

func setupSignalHandler() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		cleanTerminal()
		os.Exit(0)
	}()
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Start the interactive TUI interface",
	Long:  "Launch Centipede's Terminal User Interface for interactive code search and exploration.",
	RunE: func(cmd *cobra.Command, args []string) error {
		services, err := InitializeServicesForTUI()
		if err != nil {
			return fmt.Errorf("failed to initialize services: %w", err)
		}
		defer services.Close()

		// Set up signal handler for clean exit
		setupSignalHandler()

		app := tui.NewApp(services)
		program := tea.NewProgram(app, tea.WithAltScreen())

		_, err = program.Run()
		
		// Always clean terminal on exit, regardless of error
		cleanTerminal()
		
		if err != nil {
			return fmt.Errorf("failed to run TUI: %w", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}