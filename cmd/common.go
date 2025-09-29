package main

import (
	"github.com/elxgy/centipede/internal/app"
)

// InitializeApplication creates a configured application instance for CLI usage
func InitializeApplication() (*app.Application, error) {
	factory := app.NewFactory()
	return factory.CreateApplication()
}

// InitializeApplicationForTUI creates a configured application instance for TUI usage
func InitializeApplicationForTUI() (*app.Application, error) {
	factory := app.NewFactory()
	return factory.CreateApplicationForTUI()
}
