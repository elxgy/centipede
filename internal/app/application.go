// Package app provides the application service layer following clean architecture principles.
// This layer orchestrates the business logic and acts as a bridge between the presentation layer
// (CLI/TUI) and the infrastructure layers (storage, indexing, etc.).
package app

import (
	"context"

	"github.com/elxgy/centipede/internal/ai"
	"github.com/elxgy/centipede/internal/ask"
	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/internal/engine"
	"github.com/elxgy/centipede/internal/indexer"
	"github.com/elxgy/centipede/internal/search"
	"github.com/elxgy/centipede/internal/storage"
)

// SearchService defines the search operations interface
type SearchService interface {
	Search(query string) ([]*search.SearchResult, error)
	Ask(question string) (string, error)
}

// IndexService defines the indexing operations interface  
type IndexService interface {
	IndexDirectory(path string) error
	GetStatus() (string, error)
}

// Application represents the main application service
type Application struct {
	config  *config.Config
	store   storage.Storage
	indexer indexer.Indexer
	
	// Service instances
	searchService SearchService
	indexService  IndexService
}

// NewApplication creates a new application instance
func NewApplication(cfg *config.Config, store storage.Storage, idx indexer.Indexer) *Application {
	app := &Application{
		config:  cfg,
		store:   store,
		indexer: idx,
	}
	
	// Initialize services
	app.searchService = &searchServiceImpl{app: app}
	app.indexService = &indexServiceImpl{app: app}
	
	return app
}

// SearchService returns the search service
func (a *Application) SearchService() SearchService {
	return a.searchService
}

// IndexService returns the index service
func (a *Application) IndexService() IndexService {
	return a.indexService
}

// Close releases all resources
func (a *Application) Close() error {
	if a.store != nil {
		if err := a.store.Close(); err != nil {
			return err
		}
	}
	if a.indexer != nil {
		if err := a.indexer.Close(); err != nil {
			return err
		}
	}
	return nil
}

// searchServiceImpl implements SearchService
type searchServiceImpl struct {
	app *Application
}

func (s *searchServiceImpl) Search(query string) ([]*search.SearchResult, error) {
	return search.PerformSearch(s.app.indexer, s.app.store, query, s.app.config.Search, s.app.config.Scoring)
}

func (s *searchServiceImpl) Ask(question string) (string, error) {
	// Find relevant context
	results, err := ask.FindRelevantContext(s.app.indexer, s.app.store, question, s.app.config.Ask, s.app.config.Scoring)
	if err != nil {
		return "", err
	}

	// Build prompt
	prompt := ask.BuildPrompt(question, results)

	// Get AI response
	ctx := context.Background()
	gemini, err := ai.CreateGeminiClient(ctx, s.app.config.AI)
	if err != nil {
		return "", err
	}

	return gemini.GenerateContent(ctx, prompt)
}

// indexServiceImpl implements IndexService
type indexServiceImpl struct {
	app *Application
}

func (i *indexServiceImpl) IndexDirectory(path string) error {
	indexerEngine := engine.CreateIndexerEngine(i.app.config, i.app.store, i.app.indexer)
	return indexerEngine.Run(path)
}

func (i *indexServiceImpl) GetStatus() (string, error) {
	return "Services initialized and ready", nil
}

