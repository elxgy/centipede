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

type SearchService interface {
	Search(query string) ([]*search.SearchResult, error)
	Ask(question string) (string, error)
}

type IndexService interface {
	IndexDirectory(path string) error
	GetStatus() (string, error)
}

type Application struct {
	config        *config.Config
	store         storage.Storage
	indexer       indexer.Indexer
	searchService SearchService
	indexService  IndexService
}

func NewApplication(cfg *config.Config, store storage.Storage, idx indexer.Indexer) *Application {
	app := &Application{
		config:  cfg,
		store:   store,
		indexer: idx,
	}
	
	app.searchService = &searchServiceImpl{app: app}
	app.indexService = &indexServiceImpl{app: app}
	
	return app
}

func (a *Application) SearchService() SearchService {
	return a.searchService
}

func (a *Application) IndexService() IndexService {
	return a.indexService
}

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

type searchServiceImpl struct {
	app *Application
}

func (s *searchServiceImpl) Search(query string) ([]*search.SearchResult, error) {
	return search.PerformSearch(s.app.indexer, s.app.store, query, s.app.config.Search, s.app.config.Scoring)
}

func (s *searchServiceImpl) Ask(question string) (string, error) {
	results, err := ask.FindRelevantContext(s.app.indexer, s.app.store, question, s.app.config.Ask, s.app.config.Scoring)
	if err != nil {
		return "", err
	}

	prompt := ask.BuildPrompt(question, results)

	ctx := context.Background()
	gemini, err := ai.CreateGeminiClient(ctx, s.app.config.AI)
	if err != nil {
		return "", err
	}

	return gemini.GenerateContent(ctx, prompt)
}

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

