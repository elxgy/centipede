package search

import (
	"fmt"
	"sort"
	"strings"

	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/internal/indexer"
	"github.com/elxgy/centipede/internal/storage"
	"github.com/elxgy/centipede/pkg/types"
)

func enrichResults(results map[string]*SearchResult, store storage.Storage, opts EnrichmentOptions) error {
	var resultSlice []*SearchResult
	for _, result := range results {
		resultSlice = append(resultSlice, result)
	}
	return EnrichSearchResults(resultSlice, store, opts)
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

	opts := EnrichmentOptions{
		IncludeCalledFunctions: searchCfg.IncludeCalledFunctions,
		MaxCalledFunctions:     searchCfg.MaxCalledFunctions,
		MaxTotalContextChunks:  searchCfg.MaxTotalContextChunks,
	}
	if err := enrichResults(allResults, store, opts); err != nil {
		return nil, err
	}

	results := mapToSortedSlice(allResults, searchCfg.MinScoreThreshold)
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

	opts := EnrichmentOptions{
		IncludeCalledFunctions: askCfg.IncludeCalledFunctions,
		MaxCalledFunctions:     askCfg.MaxCalledFunctions,
		MaxTotalContextChunks:  askCfg.MaxTotalContextChunks,
	}
	if err := enrichResults(allResults, store, opts); err != nil {
		return nil, err
	}

	results := mapToSortedSlice(allResults, askCfg.MinScoreThreshold)
	NormalizeScores(results)
	SortByScore(results)

	if len(results) > askCfg.MaxFinalResults {
		results = results[:askCfg.MaxFinalResults]
	}

	return results, nil
}

func mapToSortedSlice(allResults map[string]*SearchResult, threshold float64) []*SearchResult {
	var ids []string
	for id := range allResults {
		if allResults[id].Score >= threshold {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	results := make([]*SearchResult, 0, len(ids))
	for _, id := range ids {
		results = append(results, allResults[id])
	}
	return results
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
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return getChunkSortKey(results[i]) < getChunkSortKey(results[j])
	})
}

func getChunkSortKey(r *SearchResult) string {
	path := r.Chunk.GetFilePath()
	switch c := r.Chunk.(type) {
	case *types.CodeChunk:
		return fmt.Sprintf("%s:%s:%d", path, c.FuncName, c.StartLine)
	case *types.ContextChunk:
		return fmt.Sprintf("%s:ctx:%s", path, c.ID)
	}
	return path
}
