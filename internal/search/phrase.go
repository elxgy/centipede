package search

import (
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
	"github.com/Cabritto-Corps/centipede/pkg/types"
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
		codeChunk, ok := chunk.(*types.CodeChunk)
		if !ok {
			continue
		}

		const defaultTermMinLength = 3
		scoreResult := CalculateScore(codeChunk, query, queryLower, queryTerms, cfg, true, defaultTermMinLength)
		finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "phrase", cfg)
		reason := BuildReasonString(codeChunk, queryLower, queryTerms, scoreResult)

		results[codeChunk.ID] = &SearchResult{
			Chunk:  codeChunk,
			Score:  finalScore,
			Reason: reason,
		}
	}

	return results, nil
}
