package search

import (
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
)

func PerformPhraseSearch(idx indexer.Indexer, store storage.Storage, query, queryLower string, queryTerms []string, cfg ScoringConfig, maxResults int) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	ids, err := idx.SearchWithLimit(query, maxResults, cfg.GetPhraseSearchThreshold())
	if err != nil {
		return results, err
	}

	chunks, err := store.GetChunksByIDs(ids)
	if err != nil {
		return results, err
	}

	for _, chunk := range chunks {
		const defaultTermMinLength = 3
		scoreResult := CalculateScore(chunk, query, queryLower, queryTerms, cfg, true, defaultTermMinLength)
		finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "phrase", cfg)
		reason := BuildReasonString(chunk, queryLower, queryTerms, scoreResult)

		results[chunk.ID] = &SearchResult{
			Chunk:  chunk,
			Score:  finalScore,
			Reason: reason,
		}
	}

	return results, nil
}
