package search

import (
	"sort"
	"strings"

	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
)

func enrichResults(results map[string]*SearchResult, store storage.Storage) error {
	filePaths := make(map[string]bool)
	for _, res := range results {
		if res.Chunk.GetType() == "function" {
			filePaths[res.Chunk.GetFilePath()] = true
		}
	}

	if len(filePaths) == 0 {
		return nil
	}

	paths := make([]string, 0, len(filePaths))
	for path := range filePaths {
		paths = append(paths, path)
	}

	contextMap, err := store.GetContextChunksForFilePaths(paths)
	if err != nil {
		return err
	}

	for _, res := range results {
		if res.Chunk.GetType() == "function" {
			if ctxChunk, ok := contextMap[res.Chunk.GetFilePath()]; ok {
				res.AttachedContext = ctxChunk
			}
		}
	}

	return nil
}

func PerformIntelligentSearch(idx indexer.Indexer, store storage.Storage, query string, searchCfg config.SearchConfig, scoringCfg config.ScoringConfig) ([]*SearchResult, error) {
	queryLower := strings.ToLower(query)
	queryTerms := strings.Fields(queryLower)
	allResults := make(map[string]*SearchResult)
	cfg := SearchScoringConfig{Search: searchCfg, Scoring: scoringCfg}

	results1, err := PerformPhraseSearch(idx, store, query, queryLower, queryTerms, cfg, searchCfg.MaxResults)
	if err != nil {
		return nil, err
	}
	MergeResults(allResults, results1)

	results2, err := PerformTermSearch(idx, store, queryLower, queryTerms, cfg, searchCfg.MaxResults, searchCfg.TermMinLength)
	if err != nil {
		return nil, err
	}
	MergeResults(allResults, results2)

	if len(allResults) < searchCfg.MinResultsForFuzzy {
		results3, err := PerformFuzzySearch(idx, store, query, queryLower, queryTerms, cfg, searchCfg.MaxResults, searchCfg.TermMinLength)
		if err == nil {
			MergeResults(allResults, results3)
		}
	}

	if err := enrichResults(allResults, store); err != nil {
		return nil, err
	}

	var results []*SearchResult
	for _, result := range allResults {
		if result.Score >= searchCfg.MinScoreThreshold {
			results = append(results, result)
		}
	}

	NormalizeScores(results)
	SortByScore(results)

	if len(results) > searchCfg.MaxFinalResults {
		results = results[:searchCfg.MaxFinalResults]
	}

	return results, nil
}

func PerformAskSearch(idx indexer.Indexer, store storage.Storage, query string, askCfg config.AskConfig, scoringCfg config.ScoringConfig) ([]*SearchResult, error) {
	queryLower := strings.ToLower(query)
	queryTerms := strings.Fields(queryLower)
	allResults := make(map[string]*SearchResult)
	cfg := AskScoringConfig{Ask: askCfg, Scoring: scoringCfg}

	results1, err := PerformPhraseSearch(idx, store, query, queryLower, queryTerms, cfg, askCfg.MaxResults)
	if err != nil {
		return nil, err
	}
	MergeResults(allResults, results1)

	results2, err := PerformTermSearch(idx, store, queryLower, queryTerms, cfg, askCfg.MaxResults, askCfg.TermMinLength)
	if err != nil {
		return nil, err
	}
	MergeResults(allResults, results2)

	if len(allResults) < askCfg.MinResultsForFuzzy {
		results3, err := PerformFuzzySearch(idx, store, query, queryLower, queryTerms, cfg, askCfg.MaxResults, askCfg.TermMinLength)
		if err == nil {
			MergeResults(allResults, results3)
		}
	}

	if err := enrichResults(allResults, store); err != nil {
		return nil, err
	}

	var results []*SearchResult
	for _, result := range allResults {
		if result.Score >= askCfg.MinScoreThreshold {
			results = append(results, result)
		}
	}

	NormalizeScores(results)
	SortByScore(results)

	if len(results) > askCfg.MaxFinalResults {
		results = results[:askCfg.MaxFinalResults]
	}

	return results, nil
}

func MergeResults(target map[string]*SearchResult, source map[string]*SearchResult) {
	for id, result := range source {
		if existing, exists := target[id]; exists {
			if result.Score > existing.Score {
				existing.Score = result.Score
				existing.Reason = result.Reason
			} else {
				if !strings.Contains(existing.Reason, result.Reason) {
					existing.Reason += " + " + result.Reason
				}
			}
		} else {
			target[id] = result
		}
	}
}

func NormalizeScores(results []*SearchResult) {
	if len(results) == 0 {
		return
	}

	maxScore := 0.0
	for _, result := range results {
		if result.Score > maxScore {
			maxScore = result.Score
		}
	}

	const normalizationThreshold = 0.95
	if maxScore >= normalizationThreshold {
		return
	}

	if maxScore > 0 {
		normalizationFactor := 1.0 / maxScore
		for _, result := range results {
			normalizedScore := result.Score * normalizationFactor
			if normalizedScore > 1.0 {
				normalizedScore = 1.0
			}
			result.Score = normalizedScore
		}
	}
}

func SortByScore(results []*SearchResult) {
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
}
