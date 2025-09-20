package main

import (
	"fmt"

	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
	"github.com/sirupsen/logrus"
)

// AppServices holds the common services used by all commands
type AppServices struct {
	Config  *config.Config
	Store   storage.Storage
	Indexer indexer.Indexer
}

// Close properly closes all services
func (a *AppServices) Close() {
	if a.Store != nil {
		a.Store.Close()
	}
	if a.Indexer != nil {
		a.Indexer.Close()
	}
}

func InitializeServices() (*AppServices, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	if level, err := logrus.ParseLevel(cfg.Logging.Level); err == nil {
		logrus.SetLevel(level)
	}

	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})

	store, err := storage.CreateSQLiteStore(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	idx, err := indexer.CreateBleveIndexer(cfg)
	if err != nil {
		store.Close()
		return nil, fmt.Errorf("failed to initialize search indexer: %w", err)
	}

	return &AppServices{
		Config:  cfg,
		Store:   store,
		Indexer: idx,
	}, nil
}
