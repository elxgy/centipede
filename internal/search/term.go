package search

import (
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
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
			if _, exists := results[chunk.ID]; !exists {
				scoreResult := CalculateScore(chunk, "", queryLower, queryTerms, cfg, false, termMinLength)
				finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "term", cfg)
				reason := BuildReasonString(chunk, queryLower, queryTerms, scoreResult)

				results[chunk.ID] = &SearchResult{
					Chunk:  chunk,
					Score:  finalScore,
					Reason: reason,
				}
			}
		}
	}

	return results, nil
}
