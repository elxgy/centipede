package search

import (
	"fmt"

	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/internal/indexer"
	"github.com/elxgy/centipede/internal/storage"
	"github.com/sirupsen/logrus"
)

func PerformSearch(idx indexer.Indexer, store storage.Storage, query string, searchCfg config.SearchConfig, scoringCfg config.ScoringConfig) ([]*SearchResult, error) {
	logrus.Infof("Searching for: '%s'", query)
	
	results, err := PerformIntelligentSearch(idx, store, query, searchCfg, scoringCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to perform search: %w", err)
	}

	if len(results) == 0 {
		logrus.Info("No results found.")
		return results, nil
	}

	logrus.Infof("Found %d matching results.", len(results))
	return results, nil
}

// StringSet represents a set of strings using map[string]bool pattern
type StringSet map[string]bool

func NewStringSet() StringSet {
	return make(map[string]bool)
}

func (s StringSet) Add(str string) {
	s[str] = true
}

func (s StringSet) Contains(str string) bool {
	return s[str]
}

// DeduplicateStrings removes duplicate strings from a slice while preserving order
func DeduplicateStrings(slice []string) []string {
	seen := NewStringSet()
	var result []string

	for _, item := range slice {
		if !seen.Contains(item) {
			seen.Add(item)
			result = append(result, item)
		}
	}

	return result
}

func (s StringSet) ToSlice() []string {
	result := make([]string, 0, len(s))
	for str := range s {
		result = append(result, str)
	}
	return result
}

func EnrichSearchResults(results []*SearchResult, store storage.Storage) error {
	filePaths := NewStringSet()
	for _, res := range results {
		if res.Chunk.GetType() == "function" {
			filePaths.Add(res.Chunk.GetFilePath())
		}
	}

	if len(filePaths) == 0 {
		return nil
	}

	contextMap, err := store.GetContextChunksForFilePaths(filePaths.ToSlice())
	if err != nil {
		return err
	}

	for _, res := range results {
		if res.Chunk.GetType() == "function" {
			filePath := res.Chunk.GetFilePath()
			if contextChunk, exists := contextMap[filePath]; exists {
				res.AttachedContext = contextChunk
			}
		}
	}

	return nil
}