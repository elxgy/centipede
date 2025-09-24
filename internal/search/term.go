package search

import (
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
	"github.com/Cabritto-Corps/centipede/pkg/types"
	"github.com/sirupsen/logrus"
)

func PerformTermSearch(idx indexer.Indexer, store storage.Storage, queryLower string, queryTerms []string, cfg ScoringConfig, maxResults int, termMinLength int) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	for _, term := range queryTerms {
		if len(term) < termMinLength {
			continue
		}

		const termSearchResultDivisor = 2
		termMaxResults := maxResults / termSearchResultDivisor
		ids, err := idx.SearchWithLimit(term, termMaxResults, cfg.GetTermSearchThreshold())
		if err != nil {
			logrus.Debugf("Search failed for term '%s': %v", term, err)
			continue
		}

		chunks, err := store.GetChunksByIDs(ids)
		if err != nil {
			continue
		}

		for _, chunk := range chunks {
			if codeChunk, ok := chunk.(*types.CodeChunk); ok {
				if _, exists := results[codeChunk.ID]; !exists {
					scoreResult := CalculateScore(codeChunk, "", queryLower, queryTerms, cfg, false, termMinLength)
					finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "term", "function", cfg)
					reason := BuildReasonString(codeChunk, queryLower, queryTerms, scoreResult)

					results[codeChunk.ID] = &SearchResult{
						Chunk:  codeChunk,
						Score:  finalScore,
						Reason: reason,
					}
				}
			} else if contextChunk, ok := chunk.(*types.ContextChunk); ok {
				if _, exists := results[contextChunk.ID]; !exists {
					scoreResult := CalculateContextScore(contextChunk, "", queryLower, queryTerms, cfg, false, termMinLength)
					finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "term", "context", cfg)
					reason := BuildContextReasonString(scoreResult)

					results[contextChunk.ID] = &SearchResult{
						Chunk:  contextChunk,
						Score:  finalScore,
						Reason: reason,
					}
				}
			}
		}
	}

	return results, nil
}
