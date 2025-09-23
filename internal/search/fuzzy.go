package search

import (
	"strings"

	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
)

func PerformFuzzySearch(idx indexer.Indexer, store storage.Storage, query, queryLower string, queryTerms []string, cfg ScoringConfig, maxResults int, termMinLength int) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	ids, err := idx.SearchWithLimit(query, maxResults, cfg.GetFuzzySearchThreshold())
	if err != nil {
		return results, err
	}

	chunks, err := store.GetChunksByIDs(ids)
	if err != nil {
		return results, err
	}

	for _, chunk := range chunks {
		chunkText := strings.ToLower(chunk.Content + " " + chunk.FuncName)
		hasMatch := false
		for _, term := range queryTerms {
			if len(term) >= termMinLength && strings.Contains(chunkText, term) {
				hasMatch = true
				break
			}
		}

		if hasMatch {
			scoreResult := CalculateScore(chunk, query, queryLower, queryTerms, cfg, false, termMinLength)
			finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "fuzzy", cfg)
			reason := "fuzzy match"

			results[chunk.ID] = &SearchResult{
				Chunk:  chunk,
				Score:  finalScore,
				Reason: reason,
			}
		}
	}

	return results, nil
}
