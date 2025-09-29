package app

import (
	"fmt"
	"io"

	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/internal/indexer"
	"github.com/elxgy/centipede/internal/storage"
	"github.com/sirupsen/logrus"
)

// Factory creates and configures application instances
type Factory struct{}

// NewFactory creates a new application factory
func NewFactory() *Factory {
	return &Factory{}
}

// CreateApplication creates a fully configured application instance
func (f *Factory) CreateApplication() (*Application, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	// Configure logging
	if level, err := logrus.ParseLevel(cfg.Logging.Level); err == nil {
		logrus.SetLevel(level)
	}
	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})

	// Create storage
	store, err := storage.CreateSQLiteStore(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	// Create indexer
	idx, err := indexer.CreateBleveIndexer(cfg)
	if err != nil {
		store.Close()
		return nil, fmt.Errorf("failed to initialize indexer: %w", err)
	}

	return NewApplication(cfg, store, idx), nil
}

// CreateApplicationForTUI creates an application instance optimized for TUI usage
func (f *Factory) CreateApplicationForTUI() (*Application, error) {
	// Disable logging output for TUI mode to prevent UI interference
	logrus.SetOutput(io.Discard)
	logrus.SetLevel(logrus.PanicLevel)
	
	return f.CreateApplication()
}