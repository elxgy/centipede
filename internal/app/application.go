package app

import (
	"context"
	"fmt"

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
	IsIndexEmpty() (bool, error)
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

	if len(results) == 0 {
		return "No relevant code found in the codebase for your question.\n\n" +
			"Suggestions:\n" +
			"  - Run `centipede index .` to index your project (if not done yet)\n" +
			"  - Try rephrasing your question with different keywords\n" +
			"  - Use `centipede search <query>` to see what code is indexed", nil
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
	stats, err := i.app.store.GetIndexingStats()
	if err != nil {
		return "", err
	}
	totalChunks := stats.CodeChunkCount + stats.ContextChunkCount
	return fmt.Sprintf("Indexed files: %d | Code chunks: %d | Context chunks: %d | Total: %d",
		stats.FileCount, stats.CodeChunkCount, stats.ContextChunkCount, totalChunks), nil
}

func (i *indexServiceImpl) IsIndexEmpty() (bool, error) {
	stats, err := i.app.store.GetIndexingStats()
	if err != nil {
		return true, err
	}
	return stats.CodeChunkCount == 0 && stats.ContextChunkCount == 0, nil
}
